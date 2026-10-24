package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestMissingNumericRecoveryReleasesClaimsForExplicitRedeclaration(t *testing.T) {
	for _, kind := range []string{"GrafanaOrganization", "GrafanaUser", "GrafanaTeam"} {
		for _, retain := range []bool{false, true} {
			for _, created := range []bool{false, true} {
				// Teams have no separate creation-provenance status field.
				if kind == "GrafanaTeam" && created {
					continue
				}
				policy := "Delete"
				if retain {
					policy = "Retain"
				}
				provenance := "adopted"
				if created {
					provenance = "created"
				}
				t.Run(kind+"/"+policy+"/"+provenance, func(t *testing.T) {
					ctx := context.Background()
					response := http.StatusNotFound
					remoteMutations := 0
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Method == http.MethodGet && r.URL.Path == "/api/orgs/2" {
							_, _ = w.Write([]byte(`{"id":2,"name":"Parent"}`))
							return
						}
						if r.Method != http.MethodGet {
							remoteMutations++
							if r.Method != http.MethodDelete {
								t.Errorf("unexpected creation/update request: %s %s", r.Method, r.URL.Path)
							}
						}
						w.WriteHeader(response)
					}))
					defer server.Close()
					scheme := newFolderTestScheme(t)
					makeObject := func(uid types.UID) client.Object {
						meta := metav1.ObjectMeta{Name: "missing-resource", Namespace: "default", UID: uid, Generation: 1}
						switch kind {
						case "GrafanaOrganization":
							return &api.GrafanaOrganization{ObjectMeta: meta, Spec: api.GrafanaOrganizationSpec{Name: "Missing resource"}}
						case "GrafanaUser":
							return &api.GrafanaUser{ObjectMeta: meta, Spec: api.GrafanaUserSpec{Email: "missing@example.invalid"}}
						default:
							return &api.GrafanaTeam{ObjectMeta: meta, Spec: api.GrafanaTeamSpec{Name: "Missing resource", OrganizationRef: "parent"}}
						}
					}
					obj := makeObject("original-cr-uid")
					parent := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "parent", Namespace: "default", UID: "parent-uid"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 2, Phase: PhaseSynced}}
					c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(obj, parent).WithStatusSubresource(&api.GrafanaOrganization{}, &api.GrafanaUser{}, &api.GrafanaTeam{}).Build()
					g := grafana.NewClient(server.URL, "admin", "synthetic")
					must := func(err error) {
						t.Helper()
						if err != nil {
							t.Fatal(err)
						}
					}
					_, err := prepareManagement(ctx, c, g, obj, kind)
					must(err)
					switch x := obj.(type) {
					case *api.GrafanaOrganization:
						x.Status.GrafanaID = 42
						x.Status.CreatedByOperator = created
					case *api.GrafanaUser:
						if created {
							must(persistUserOrigin(ctx, c, x, userOriginPending))
						}
						x.Status.GrafanaID = 42
						if created {
							must(persistUserOrigin(ctx, c, x, userOriginCreated))
						} else {
							must(persistUserOrigin(ctx, c, x, userOriginAdopted))
						}
					case *api.GrafanaTeam:
						x.Status.GrafanaID = 42
					}
					must(checkpointManagedTarget(ctx, c, obj))
					must(updateManagedStatus(ctx, c, obj))
					var reconcile func(context.Context, ctrl.Request) (ctrl.Result, error)
					switch kind {
					case "GrafanaOrganization":
						reconcile = (&GrafanaOrganizationReconciler{Client: c, GrafanaClient: g}).Reconcile
					case "GrafanaUser":
						reconcile = (&GrafanaUserReconciler{Client: c, GrafanaClient: g}).Reconcile
					default:
						reconcile = (&GrafanaTeamReconciler{Client: c, GrafanaClient: g}).Reconcile
					}
					run := func() error {
						_, err := reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(obj)})
						return err
					}
					must(run())
					must(c.Get(ctx, client.ObjectKeyFromObject(obj), obj))
					var phase string
					switch x := obj.(type) {
					case *api.GrafanaOrganization:
						phase = x.Status.Phase
					case *api.GrafanaUser:
						phase = x.Status.Phase
					case *api.GrafanaTeam:
						phase = x.Status.Phase
					}
					if phase != PhaseFailed || remoteMutations != 0 {
						t.Fatal("missing numeric target was not stopped without mutation")
					}
					if retain {
						switch x := obj.(type) {
						case *api.GrafanaOrganization:
							x.Spec.DeletionPolicy = "Retain"
						case *api.GrafanaUser:
							x.Spec.DeletionPolicy = "Retain"
						case *api.GrafanaTeam:
							x.Spec.DeletionPolicy = "Retain"
						}
						must(c.Update(ctx, obj))
						must(run())
						must(c.Get(ctx, client.ObjectKeyFromObject(obj), obj))
						if obj.GetAnnotations()[policyAnnotation] != "Retain" {
							t.Fatal("Retain was not acknowledged on missing target")
						}
					}
					must(c.Delete(ctx, obj))
					if !retain {
						response = http.StatusServiceUnavailable
						if err := run(); err == nil {
							t.Fatal("transient API failure incorrectly finalized deletion")
						}
						must(c.Get(ctx, client.ObjectKeyFromObject(obj), obj))
						if !ContainsFinalizer(obj.GetFinalizers(), FinalizerName) {
							t.Fatal("transient error lost finalizer")
						}
						response = http.StatusNotFound
					}
					beforeCleanup := remoteMutations
					must(run())
					if err := c.Get(ctx, client.ObjectKeyFromObject(obj), obj); !apierrors.IsNotFound(err) {
						t.Fatalf("CR not finalized: %v", err)
					}
					if retain && remoteMutations != beforeCleanup {
						t.Fatal("Retain issued a remote mutation")
					}
					claims := &corev1.ConfigMapList{}
					must(c.List(ctx, claims))
					for _, cm := range claims.Items {
						if cm.Data["owner"] == "original-cr-uid" {
							t.Fatal("normal cleanup left original claim")
						}
					}
					// A later declaration has a new Kubernetes UID and may bind a new remote ID;
					// the former live CR could never have silently switched its numeric target.
					next := makeObject("replacement-cr-uid")
					must(c.Create(ctx, next))
					_, err = prepareManagement(ctx, c, g, next, kind)
					must(err)
					switch x := next.(type) {
					case *api.GrafanaOrganization:
						x.Status.GrafanaID = 99
					case *api.GrafanaUser:
						x.Status.GrafanaID = 99
					case *api.GrafanaTeam:
						x.Status.GrafanaID = 99
					}
					must(checkpointManagedTarget(ctx, c, next))
				})
			}
		}
	}
}
