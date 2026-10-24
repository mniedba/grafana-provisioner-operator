package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

type folderUIDFixture struct {
	r                 *GrafanaDashboardFolderReconciler
	cr                *api.GrafanaDashboardFolder
	remote            *grafana.Folder
	writes, rootLists int
	ambiguous         bool
}

func newFolderUIDFixture(t *testing.T) *folderUIDFixture {
	t.Helper()
	f := &folderUIDFixture{remote: &grafana.Folder{ID: 8, UID: "nested-existing", Title: "Services", ParentUID: "parent-existing"}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			switch r.URL.Path {
			case "/api/search":
				hits := []grafana.SearchHit{}
				if f.remote != nil {
					hits = append(hits, grafana.SearchHit{UID: f.remote.UID, Title: f.remote.Title, FolderUID: f.remote.ParentUID, Type: "dash-folder"})
				}
				if f.ambiguous {
					hits = append(hits, grafana.SearchHit{UID: "root-other", Title: "Services", Type: "dash-folder"})
				}
				_ = json.NewEncoder(w).Encode(hits)
				return
			case "/api/orgs/2":
				_, _ = w.Write([]byte(`{"id":2,"name":"Parent"}`))
				return
			case "/api/folders/nested-existing":
				if f.remote == nil {
					w.WriteHeader(404)
					return
				}
				_ = json.NewEncoder(w).Encode(f.remote)
				return
			case "/api/folders/nested-existing/counts":
				_, _ = w.Write([]byte(`{"folder":0,"dashboard":0,"alert_rule":0,"library_panel":0}`))
				return
			case "/api/folders/root-other":
				_ = json.NewEncoder(w).Encode(grafana.Folder{ID: 99, UID: "root-other", Title: "Services"})
				return
			case "/api/folders":
				f.rootLists++
				_, _ = w.Write([]byte(`[{"id":99,"uid":"root-other","title":"Services"}]`))
				return
			}
		}
		f.writes++
		if r.Method == http.MethodDelete {
			f.remote = nil
		}
		_, _ = w.Write([]byte(`{"message":"ok"}`))
	}))
	t.Cleanup(server.Close)
	f.cr = folderFixture(nil)
	f.cr.Spec.UID = "nested-existing"
	scheme := newFolderTestScheme(t)
	org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "myorg", Namespace: "default", UID: "org-uid"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 2, Phase: PhaseSynced}}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(org, f.cr).WithStatusSubresource(f.cr).Build()
	f.r = &GrafanaDashboardFolderReconciler{Client: c, Scheme: scheme, GrafanaClient: grafana.NewClient(server.URL, "admin", "synthetic")}
	return f
}
func (f *folderUIDFixture) reconcile(t *testing.T) error {
	t.Helper()
	_, err := f.r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(f.cr)})
	return err
}
func (f *folderUIDFixture) reload(t *testing.T) {
	t.Helper()
	if err := f.r.Get(context.Background(), client.ObjectKeyFromObject(f.cr), f.cr); err != nil {
		t.Fatal(err)
	}
}
func TestExplicitNestedFolderAdoptionAndDeletion(t *testing.T) {
	f := newFolderUIDFixture(t)
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	f.reload(t)
	if f.cr.Status.GrafanaUID != "nested-existing" || f.rootLists != 0 {
		t.Fatal("explicit UID did not select the nested folder")
	}
	var binding managementBinding
	if err := json.Unmarshal([]byte(f.cr.Annotations[managementAnnotation]), &binding); err != nil {
		t.Fatal(err)
	}
	if !binding.ParentRecorded || binding.ResourceParentUID != "parent-existing" {
		t.Fatal("nested parent not checkpointed")
	}
	if err := f.r.Delete(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	if f.remote != nil {
		t.Fatal("adopted nested folder not deleted")
	}
}
func TestExplicitFolderSelectionNeverCreatesOrAdoptsWrongTitle(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(map[bool]string{false: "wrong-title", true: "missing"}[missing], func(t *testing.T) {
			f := newFolderUIDFixture(t)
			if missing {
				f.remote = nil
			} else {
				f.remote.Title = "Different"
			}
			err := f.reconcile(t)
			if !missing && err == nil {
				t.Fatal("mismatched title accepted")
			}
			if missing && err != nil {
				t.Fatal(err)
			}
			if f.writes != 0 || f.rootLists != 0 {
				t.Fatal("explicit UID fell back to creation/name matching")
			}
			if missing {
				f.reload(t)
				if f.cr.Status.Phase != PhaseFailed {
					t.Fatal("missing target was not reported")
				}
			}
		})
	}
}
func TestMovedNestedFolderBlocksWritesAndDeletionButAllowsRetain(t *testing.T) {
	f := newFolderUIDFixture(t)
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	f.reload(t)
	f.remote.ParentUID = "different-parent"
	writes := f.writes
	if err := f.reconcile(t); err == nil {
		t.Fatal("moved parent accepted")
	}
	f.reload(t)
	f.cr.Spec.DeletionPolicy = "Retain"
	if err := f.r.Update(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	// Policy acknowledgement can persist even while other desired state is blocked.
	_ = f.reconcile(t)
	f.reload(t)
	if f.cr.Annotations[policyAnnotation] != "Retain" {
		t.Fatal("Retain not acknowledged")
	}
	if err := f.r.Delete(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	if f.writes != writes || f.remote == nil {
		t.Fatal("Retain mutated the moved folder")
	}
	if err := f.r.Get(context.Background(), client.ObjectKeyFromObject(f.cr), &api.GrafanaDashboardFolder{}); !apierrors.IsNotFound(err) {
		t.Fatalf("Retain did not finalize: %v", err)
	}
}
func TestMovedNestedFolderBlocksDeletion(t *testing.T) {
	f := newFolderUIDFixture(t)
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	f.reload(t)
	f.remote.ParentUID = "different-parent"
	if err := f.r.Delete(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	if err := f.reconcile(t); err == nil {
		t.Fatal("moved folder was deleted")
	}
	f.reload(t)
	if !ContainsFinalizer(f.cr.Finalizers, FinalizerName) || f.remote == nil {
		t.Fatal("deletion protection failed")
	}
}

func TestMissingBoundNestedFolderNeverRecreatesAtRoot(t *testing.T) {
	f := newFolderUIDFixture(t)
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	f.reload(t)
	f.remote = nil
	writes := f.writes
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	f.reload(t)
	if f.writes != writes || f.cr.Status.Phase != PhaseFailed {
		t.Fatal("missing nested folder was recreated or not reported")
	}
}
func TestExplicitFolderUIDCannotRetarget(t *testing.T) {
	f := newFolderUIDFixture(t)
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	f.reload(t)
	f.cr.Spec.UID = "different-folder"
	if err := f.r.Update(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	writes := f.writes
	if err := f.reconcile(t); err == nil {
		t.Fatal("UID change accepted")
	}
	if f.writes != writes {
		t.Fatal("UID change mutated a remote resource")
	}
}

func TestDirectCRFolderPermissionRejectsAmbiguousPrincipals(t *testing.T) {
	r := &GrafanaDashboardFolderReconciler{}
	folder := folderFixture([]api.FolderPermission{{TeamRef: "team", UserEmail: "person@example.invalid", Level: "Admin"}})
	if _, _, err := r.resolveFolderPermissions(context.Background(), folder); err == nil {
		t.Fatal("ambiguous permission principals accepted")
	}
}

func TestNameAdoptedNestedFolderBindsParentAndBlocksPhysicalAlias(t *testing.T) {
	f := newFolderUIDFixture(t)
	f.cr.Spec.UID = ""
	if err := f.r.Update(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	f.reload(t)
	if f.cr.Status.GrafanaUID != "nested-existing" {
		t.Fatal("name discovery did not adopt unique nested folder")
	}
	writes := f.writes
	// An alternate selector must not capture a folder already owned by another CR.
	alias := &api.GrafanaDashboardFolder{ObjectMeta: metav1.ObjectMeta{Name: "alias", Namespace: "default", UID: "alias-uid"}, Spec: f.cr.Spec}
	alias.Spec.UID = "nested-existing"
	if err := f.r.Create(context.Background(), alias); err != nil {
		t.Fatal(err)
	}
	if _, err := f.r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(alias)}); err == nil {
		t.Fatal("physical folder was claimed through competing selector")
	}
	if f.writes != writes {
		t.Fatal("competing owner mutated existing folder")
	}
	// Bound identity wins over later discovery; moving it never authorizes writes.
	f.remote.ParentUID = "moved-parent"
	if err := f.reconcile(t); err == nil {
		t.Fatal("name-adopted folder parent move accepted")
	}
	if f.writes != writes {
		t.Fatal("moved name-adopted folder mutated")
	}
	if err := f.r.Delete(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	if err := f.reconcile(t); err == nil {
		t.Fatal("moved name-adopted folder deleted")
	}
	if f.remote == nil || f.writes != writes {
		t.Fatal("moved name-adopted folder deletion guard failed")
	}
}

func TestAmbiguousFolderNameBlocksAllRemoteMutation(t *testing.T) {
	f := newFolderUIDFixture(t)
	f.cr.Spec.UID = ""
	f.ambiguous = true
	if err := f.r.Update(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	if err := f.reconcile(t); err == nil {
		t.Fatal("duplicate title accepted")
	}
	if f.writes != 0 {
		t.Fatal("ambiguous title caused remote mutation")
	}
	f.reload(t)
	f.cr.Spec.DeletionPolicy = "Retain"
	if err := f.r.Update(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	_ = f.reconcile(t)
	f.reload(t)
	if err := f.r.Delete(context.Background(), f.cr); err != nil {
		t.Fatal(err)
	}
	if err := f.reconcile(t); err != nil {
		t.Fatal(err)
	}
	if f.writes != 0 || f.remote == nil {
		t.Fatal("detaching unresolved ambiguity mutated remote folders")
	}
}
