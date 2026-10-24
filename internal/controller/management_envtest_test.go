//go:build envtest

package controller

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

// Starts only standalone disposable local processes. It never reads kubeconfig.
func TestRealAPILifecycleAndRBAC(t *testing.T) {
	assets := os.Getenv("KUBEBUILDER_ASSETS")
	if assets == "" {
		t.Skip("set KUBEBUILDER_ASSETS to preinstalled envtest binaries")
	}
	for _, name := range []string{"etcd", "kube-apiserver"} {
		if _, err := os.Stat(filepath.Join(assets, name)); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, rbacv1.AddToScheme, api.AddToScheme} {
		if err := add(scheme); err != nil {
			t.Fatal(err)
		}
	}
	useExisting := false
	env := &envtest.Environment{BinaryAssetsDirectory: assets, UseExistingCluster: &useExisting,
		CRDDirectoryPaths: []string{filepath.Join("..", "..", "config", "crd", "bases")}, ErrorIfCRDPathMissing: true}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := env.Stop(); err != nil {
			t.Error(err)
		}
	})
	admin, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, ns := range []string{"system", "outside"} {
		must(admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}}))
	}
	// Install the actual standalone RBAC manifests, not a permissive test-only role.
	files, err := filepath.Glob(filepath.Join("..", "..", "config", "rbac", "*.yaml"))
	must(err)
	for _, name := range files {
		f, err := os.Open(name)
		must(err)
		dec := yaml.NewYAMLOrJSONDecoder(f, 4096)
		for {
			obj := &unstructured.Unstructured{}
			err := dec.Decode(obj)
			if err == io.EOF {
				break
			}
			must(err)
			if obj.GetKind() != "" {
				must(admin.Create(ctx, obj))
			}
		}
		must(f.Close())
	}
	user, err := env.AddUser(envtest.User{Name: "system:serviceaccount:system:grafana-provisioner", Groups: []string{"system:authenticated", "system:serviceaccounts", "system:serviceaccounts:system"}}, cfg)
	must(err)
	c, err := client.New(user.Config(), client.Options{Scheme: scheme})
	must(err)
	t.Setenv("POD_NAMESPACE", "system")
	g := grafana.NewClient("http://127.0.0.1:1", "synthetic", "synthetic")

	t.Run("admission", func(t *testing.T) {
		invalid := &api.GrafanaDatasource{ObjectMeta: metav1.ObjectMeta{Name: "bad", Namespace: "system"}, Spec: api.GrafanaDatasourceSpec{Name: "Bad", Type: "prometheus", OrganizationRef: "org", Access: "invalid"}}
		if err := c.Create(ctx, invalid); !apierrors.IsInvalid(err) {
			t.Fatalf("expected admission rejection, got %v", err)
		}
		invalidPolicy := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "bad-policy", Namespace: "system"}, Spec: api.GrafanaOrganizationSpec{Name: "Bad", DeletionPolicy: "unknown"}}
		if err := c.Create(ctx, invalidPolicy); !apierrors.IsInvalid(err) {
			t.Fatalf("expected policy rejection, got %v", err)
		}
		folder := &api.GrafanaDashboardFolder{ObjectMeta: metav1.ObjectMeta{Name: "path-folder", Namespace: "system"}, Spec: api.GrafanaDashboardFolderSpec{Title: "Logs", OrganizationRef: "org", ParentPath: []string{"Services", "Production"}}}
		must(c.Create(ctx, folder))
		stored := &api.GrafanaDashboardFolder{}
		must(c.Get(ctx, client.ObjectKeyFromObject(folder), stored))
		if len(stored.Spec.ParentPath) != 2 || stored.Spec.ParentPath[1] != "Production" {
			t.Fatal("parent path was pruned by admission")
		}
		stored.Spec.ParentPath = []string{}
		must(c.Update(ctx, stored))
		must(c.Get(ctx, client.ObjectKeyFromObject(folder), stored))
		if stored.Spec.ParentPath == nil || len(stored.Spec.ParentPath) != 0 {
			t.Fatal("explicit root selector lost its empty-array identity")
		}
		stored.Spec.ParentPath = nil
		must(c.Update(ctx, stored))
		must(c.Get(ctx, client.ObjectKeyFromObject(folder), stored))
		if stored.Spec.ParentPath != nil {
			t.Fatal("null path should retain unscoped selection")
		}
		stored.Spec.ParentPath = []string{""}
		if err := c.Update(ctx, stored); !apierrors.IsInvalid(err) {
			t.Fatalf("empty path component should fail admission: %v", err)
		}

	})

	t.Run("rbac", func(t *testing.T) {
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "claim-permission", Namespace: "system"}}
		must(c.Create(ctx, cm))
		must(c.Delete(ctx, cm))
		outside := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "outside", Namespace: "outside"}}
		if err := c.Create(ctx, outside); !apierrors.IsForbidden(err) {
			t.Fatalf("cross-namespace ConfigMap creation should be forbidden: %v", err)
		}
		must(admin.Create(ctx, outside))
		if err := c.Delete(ctx, outside); !apierrors.IsForbidden(err) {
			t.Fatalf("cross-namespace ConfigMap deletion should be forbidden: %v", err)
		}
		secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "credentials", Namespace: "system"}}
		must(admin.Create(ctx, secret))
		must(c.Get(ctx, client.ObjectKeyFromObject(secret), &corev1.Secret{}))
		must(c.List(ctx, &corev1.SecretList{}, client.InNamespace("system")))
	})

	t.Run("unacknowledged-retain-keeps-finalizer", func(t *testing.T) {
		org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "pending-retain", Namespace: "system"}, Spec: api.GrafanaOrganizationSpec{Name: "Pending retain"}}
		must(c.Create(ctx, org))
		_, err := prepareManagement(ctx, c, g, org, "GrafanaOrganization")
		must(err)
		org.Spec.DeletionPolicy = "Retain"
		must(c.Update(ctx, org))
		must(c.Delete(ctx, org))
		must(c.Get(ctx, client.ObjectKeyFromObject(org), org))
		if _, err := prepareManagement(ctx, c, g, org, "GrafanaOrganization"); err == nil {
			t.Fatal("unacknowledged Retain should block cleanup")
		}
		must(c.Get(ctx, client.ObjectKeyFromObject(org), org))
		if org.DeletionTimestamp.IsZero() || !ContainsFinalizer(org.Finalizers, FinalizerName) {
			t.Fatal("pending Retain lost its finalizer")
		}
	})

	t.Run("durable-retain-and-status", func(t *testing.T) {
		org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "retained", Namespace: "system"}, Spec: api.GrafanaOrganizationSpec{Name: "Retained"}}
		must(c.Create(ctx, org))
		if org.Spec.DeletionPolicy != "Delete" {
			t.Fatal("CRD default missing")
		}
		org.Spec.DeletionPolicy = "Retain"
		must(c.Update(ctx, org))
		state, err := prepareManagement(ctx, c, g, org, "GrafanaOrganization")
		must(err)
		if state.done || !ContainsFinalizer(org.Finalizers, FinalizerName) {
			t.Fatal("management finalizer missing")
		}
		generation := org.Generation
		org.Status.GrafanaID = 42
		// A failed status write must leave the metadata checkpoint durable on the real API.
		if err := updateManagedStatus(ctx, failingStatusClient{Client: c}, org); err == nil {
			t.Fatal("injected status failure did not occur")
		}
		reloaded := &api.GrafanaOrganization{}
		must(c.Get(ctx, client.ObjectKeyFromObject(org), reloaded))
		if reloaded.Status.GrafanaID != 0 {
			t.Fatal("ordinary metadata Update incorrectly persisted status")
		}
		if reloaded.Generation != generation {
			t.Fatal("metadata acknowledgement changed generation")
		}
		_, err = prepareManagement(ctx, c, g, reloaded, "GrafanaOrganization")
		must(err)
		if reloaded.Status.GrafanaID != 42 {
			t.Fatal("checkpoint did not restore ID")
		}
		must(updateManagedStatus(ctx, c, reloaded))
		must(c.Delete(ctx, reloaded))
		must(c.Get(ctx, client.ObjectKeyFromObject(org), reloaded))
		if reloaded.DeletionTimestamp.IsZero() {
			t.Fatal("finalizer did not retain deleted CR")
		}
		done, err := prepareManagement(ctx, c, g, reloaded, "GrafanaOrganization")
		must(err)
		if !done.done {
			t.Fatal("Retain did not finish")
		}
		if err := c.Get(ctx, client.ObjectKeyFromObject(org), &api.GrafanaOrganization{}); !apierrors.IsNotFound(err) {
			t.Fatalf("finalized CR remains: %v", err)
		}
		claims := &corev1.ConfigMapList{}
		must(c.List(ctx, claims, client.InNamespace("system")))
		for _, claim := range claims.Items {
			if claim.Data["owner"] == string(org.UID) {
				t.Fatal("Retain left management claim")
			}
		}
	})
}
