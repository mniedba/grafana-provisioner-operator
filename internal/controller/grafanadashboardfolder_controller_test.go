package controller

import (
	"context"
	"encoding/json"
	corev1 "k8s.io/api/core/v1"
	"net/http"
	"net/http/httptest"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

func newFolderTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add client-go scheme: %v", err)
	}
	if err := grafanav1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add grafana scheme: %v", err)
	}
	return scheme
}

// fakeGrafana serves the handful of folder endpoints a folder reconcile touches
// and records every permission list posted to it, so a test can assert not just
// what was written but whether anything was written at all.
type fakeGrafana struct {
	server           *httptest.Server
	permissionWrites [][]grafana.FolderPermissionItem
}

func newFakeGrafana(t *testing.T) *fakeGrafana {
	t.Helper()
	f := &fakeGrafana{}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/folders":
			var req grafana.CreateFolderRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("failed to decode create folder request: %v", err)
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(grafana.Folder{ID: 7, UID: req.UID, Title: req.Title})
		case r.Method == http.MethodGet && r.URL.Path == "/api/search":
			if r.URL.Query().Get("type") != "dash-folder" {
				t.Errorf("unexpected search type: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodGet:
			// Folder lookup by UID: nothing pre-exists in Grafana.
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPut:
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(grafana.Folder{ID: 7, Title: "updated"})
		case r.Method == http.MethodPost:
			// Folder permissions.
			var payload struct {
				Items []grafana.FolderPermissionItem `json:"items"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("failed to decode permissions request: %v", err)
			}
			f.permissionWrites = append(f.permissionWrites, payload.Items)
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(f.server.Close)
	return f
}

// newFolderReconcileFixture wires a synced organization, an optional synced team,
// and the folder under test into a fake client backed by a fake Grafana.
func newFolderReconcileFixture(t *testing.T, folder *grafanav1alpha1.GrafanaDashboardFolder) (*GrafanaDashboardFolderReconciler, *fakeGrafana) {
	t.Helper()
	scheme := newFolderTestScheme(t)
	org := &grafanav1alpha1.GrafanaOrganization{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "myorg", Namespace: "default"},
		Spec:       grafanav1alpha1.GrafanaOrganizationSpec{Name: "MyOrg"},
		Status:     grafanav1alpha1.GrafanaOrganizationStatus{GrafanaID: 2, Phase: PhaseSynced},
	}
	team := &grafanav1alpha1.GrafanaTeam{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "backend-myorg", Namespace: "default"},
		Spec:       grafanav1alpha1.GrafanaTeamSpec{Name: "Backend", OrganizationRef: "myorg"},
		Status:     grafanav1alpha1.GrafanaTeamStatus{GrafanaID: 11, Phase: PhaseSynced},
	}
	fakeAPI := newFakeGrafana(t)
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(org, team, folder).
		WithStatusSubresource(folder).
		Build()
	return &GrafanaDashboardFolderReconciler{
		Client:        c,
		Scheme:        scheme,
		GrafanaClient: grafana.NewClient(fakeAPI.server.URL, "admin", "admin"),
	}, fakeAPI
}

func reconcileFolder(t *testing.T, r *GrafanaDashboardFolderReconciler, folder *grafanav1alpha1.GrafanaDashboardFolder) grafanav1alpha1.GrafanaDashboardFolder {
	t.Helper()
	key := types.NamespacedName{Name: folder.Name, Namespace: folder.Namespace}
	// The first pass adds the finalizer and returns; reconcile until the spec is
	// actually applied, mirroring controller-runtime's re-queue on update.
	for i := 0; i < 3; i++ {
		if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key}); err != nil {
			t.Fatalf("reconcile failed: %v", err)
		}
	}
	var out grafanav1alpha1.GrafanaDashboardFolder
	if err := r.Get(context.Background(), key, &out); err != nil {
		t.Fatalf("failed to read back folder: %v", err)
	}
	return out
}

func folderFixture(permissions []grafanav1alpha1.FolderPermission) *grafanav1alpha1.GrafanaDashboardFolder {
	return &grafanav1alpha1.GrafanaDashboardFolder{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "services-myorg", Namespace: "default"},
		Spec: grafanav1alpha1.GrafanaDashboardFolderSpec{
			Title:           "Services",
			OrganizationRef: "myorg",
			Permissions:     permissions,
		},
	}
}

// A folder that declares no permissions must not have its permission list
// touched: posting an empty list would strip Grafana's default Viewer/Editor
// entries and leave the folder visible to organization admins only.
func TestReconcileWithoutPermissionsLeavesGrafanaDefaults(t *testing.T) {
	folder := folderFixture(nil)
	r, fakeAPI := newFolderReconcileFixture(t, folder)

	out := reconcileFolder(t, r, folder)

	if len(fakeAPI.permissionWrites) != 0 {
		t.Errorf("expected no permission writes, got %v", fakeAPI.permissionWrites)
	}
	if out.Status.Phase != PhaseSynced {
		t.Errorf("expected phase %q, got %q", PhaseSynced, out.Status.Phase)
	}
	if out.Status.PermissionsManaged {
		t.Error("expected permissionsManaged to stay false when no permissions are declared")
	}
}

// An explicitly empty list is the opt-in way to clear a folder's permissions.
func TestReconcileWithEmptyPermissionsClearsThem(t *testing.T) {
	folder := folderFixture([]grafanav1alpha1.FolderPermission{})
	r, fakeAPI := newFolderReconcileFixture(t, folder)

	out := reconcileFolder(t, r, folder)

	if len(fakeAPI.permissionWrites) != 1 {
		t.Fatalf("expected exactly one permission write, got %d", len(fakeAPI.permissionWrites))
	}
	if len(fakeAPI.permissionWrites[0]) != 0 {
		t.Errorf("expected an empty permission list, got %v", fakeAPI.permissionWrites[0])
	}
	if !out.Status.PermissionsManaged {
		t.Error("expected permissionsManaged to be true after writing an explicit list")
	}
}

func TestReconcileWithTeamPermissionWritesResolvedTeamID(t *testing.T) {
	folder := folderFixture([]grafanav1alpha1.FolderPermission{
		{TeamRef: "backend-myorg", Level: "Edit"},
	})
	r, fakeAPI := newFolderReconcileFixture(t, folder)

	out := reconcileFolder(t, r, folder)

	if len(fakeAPI.permissionWrites) != 1 {
		t.Fatalf("expected exactly one permission write, got %d", len(fakeAPI.permissionWrites))
	}
	items := fakeAPI.permissionWrites[0]
	if len(items) != 1 {
		t.Fatalf("expected one permission entry, got %v", items)
	}
	if items[0].TeamID != 11 {
		t.Errorf("expected resolved team ID 11, got %d", items[0].TeamID)
	}
	if items[0].Permission != grafana.FolderPermissionEdit {
		t.Errorf("expected Edit (%d), got %d", grafana.FolderPermissionEdit, items[0].Permission)
	}
	if out.Status.Phase != PhaseSynced {
		t.Errorf("expected phase %q, got %q", PhaseSynced, out.Status.Phase)
	}
}

// Removing the permissions block from a folder the operator previously managed
// puts Grafana's default folder permissions back, rather than leaving the
// restricted list in place or clearing the folder entirely.
func TestReconcileRestoresDefaultsWhenPermissionsRemoved(t *testing.T) {
	folder := folderFixture([]grafanav1alpha1.FolderPermission{
		{TeamRef: "backend-myorg", Level: "Edit"},
	})
	r, fakeAPI := newFolderReconcileFixture(t, folder)
	reconcileFolder(t, r, folder)

	key := types.NamespacedName{Name: folder.Name, Namespace: folder.Namespace}
	var current grafanav1alpha1.GrafanaDashboardFolder
	if err := r.Get(context.Background(), key, &current); err != nil {
		t.Fatalf("failed to read folder: %v", err)
	}
	current.Spec.Permissions = nil
	if err := r.Update(context.Background(), &current); err != nil {
		t.Fatalf("failed to drop permissions: %v", err)
	}

	out := reconcileFolder(t, r, &current)

	if len(fakeAPI.permissionWrites) != 2 {
		t.Fatalf("expected a second permission write restoring defaults, got %d writes", len(fakeAPI.permissionWrites))
	}
	restored := fakeAPI.permissionWrites[1]
	want := grafana.DefaultFolderPermissions()
	if len(restored) != len(want) {
		t.Fatalf("expected %d default entries, got %v", len(want), restored)
	}
	for i, item := range want {
		if restored[i].Role != item.Role || restored[i].Permission != item.Permission {
			t.Errorf("entry %d: expected %+v, got %+v", i, item, restored[i])
		}
	}
	if out.Status.PermissionsManaged {
		t.Error("expected permissionsManaged to be cleared after restoring defaults")
	}
}

// A permission entry naming a team that is not synced yet must requeue without
// writing anything, so a half-resolved list never lands in Grafana.
func TestReconcilePendingGranteeWritesNothing(t *testing.T) {
	folder := folderFixture([]grafanav1alpha1.FolderPermission{
		{TeamRef: "frontend-myorg", Level: "Edit"},
	})
	r, fakeAPI := newFolderReconcileFixture(t, folder)

	out := reconcileFolder(t, r, folder)

	if len(fakeAPI.permissionWrites) != 0 {
		t.Errorf("expected no permission writes while a grantee is pending, got %v", fakeAPI.permissionWrites)
	}
	if out.Status.Phase == PhaseSynced {
		t.Error("expected the folder not to be marked synced while a grantee is pending")
	}
}

func TestResolveFolderPermissionsRejectsInvalidLevel(t *testing.T) {
	scheme := newFolderTestScheme(t)
	folder := folderFixture([]grafanav1alpha1.FolderPermission{{Role: "Viewer", Level: "Bogus"}})
	r := &GrafanaDashboardFolderReconciler{
		Client: fake.NewClientBuilder().WithScheme(scheme).Build(),
		Scheme: scheme,
	}

	if _, _, err := r.resolveFolderPermissions(context.Background(), folder); err == nil {
		t.Error("expected an error for an unknown permission level")
	}
}
