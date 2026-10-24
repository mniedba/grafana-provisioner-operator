package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

// reconcileOrgDeletion drives a full finalizer cycle for an org CR against a
// mock Grafana server and returns the org IDs that were deleted in Grafana.
func reconcileOrgDeletion(t *testing.T, org *grafanav1alpha1.GrafanaOrganization) []int64 {
	t.Helper()

	var deletedIDs []int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (r.URL.Path == "/api/orgs/name/"+org.Spec.Name || r.URL.Path == "/api/orgs/7") {
			_ = json.NewEncoder(w).Encode(grafana.Organization{ID: 7, Name: org.Spec.Name})
			return
		}
		if r.Method == http.MethodDelete && r.URL.Path == "/api/orgs/7" {
			deletedIDs = append(deletedIDs, 7)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"message":"Organization deleted"}`))
			return
		}
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	scheme := newContactPointTestScheme(t)
	k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(org).Build()
	r := &GrafanaOrganizationReconciler{
		Client:        k8sClient,
		Scheme:        scheme,
		GrafanaClient: grafana.NewClient(server.URL, "admin", "admin"),
	}

	ctx := context.Background()
	// Deleting the CR sets its deletionTimestamp (the finalizer keeps it around).
	if err := k8sClient.Delete(ctx, org); err != nil {
		t.Fatalf("failed to delete CR: %v", err)
	}

	req := ctrl.Request{NamespacedName: types.NamespacedName{Name: org.Name, Namespace: org.Namespace}}
	if _, err := r.Reconcile(ctx, req); err != nil {
		t.Fatalf("reconcile failed: %v", err)
	}

	// With the finalizer removed, the CR must be gone.
	var remaining grafanav1alpha1.GrafanaOrganization
	if err := k8sClient.Get(ctx, req.NamespacedName, &remaining); err == nil {
		t.Errorf("expected CR to be removed after finalizer cleanup, but it still exists")
	}

	return deletedIDs
}

func TestOrgFinalizerDeletesAdoptedOrganization(t *testing.T) {
	org := &grafanav1alpha1.GrafanaOrganization{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid",
			Name:       "existing-org",
			Namespace:  "default",
			Finalizers: []string{FinalizerName},
		},
		Spec: grafanav1alpha1.GrafanaOrganizationSpec{Name: "ExistingOrg", AllowCascadeDelete: true},
		Status: grafanav1alpha1.GrafanaOrganizationStatus{
			GrafanaID:         7,
			CreatedByOperator: false,
		},
	}

	deletedIDs := reconcileOrgDeletion(t, org)
	if len(deletedIDs) != 1 {
		t.Errorf("expected deletion for adopted org, got deletes for %v", deletedIDs)
	}
}

func TestOrgFinalizerDeletesOperatorCreatedOrganization(t *testing.T) {
	org := &grafanav1alpha1.GrafanaOrganization{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid",
			Name:       "managed-org",
			Namespace:  "default",
			Finalizers: []string{FinalizerName},
		},
		Spec: grafanav1alpha1.GrafanaOrganizationSpec{Name: "ManagedOrg", AllowCascadeDelete: true},
		Status: grafanav1alpha1.GrafanaOrganizationStatus{
			GrafanaID:         7,
			CreatedByOperator: true,
		},
	}

	deletedIDs := reconcileOrgDeletion(t, org)
	if len(deletedIDs) != 1 {
		t.Errorf("expected exactly one Grafana-side deletion for operator-created org, got %v", deletedIDs)
	}
}

func TestOrgReconcileAdoptRecordsNotCreatedByOperator(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/orgs/name/ExistingOrg" {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(grafana.Organization{ID: 7, Name: "ExistingOrg"})
			return
		}
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	org := &grafanav1alpha1.GrafanaOrganization{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "existing-org", Namespace: "default"},
		Spec:       grafanav1alpha1.GrafanaOrganizationSpec{Name: "ExistingOrg", AllowCascadeDelete: true},
	}

	scheme := newContactPointTestScheme(t)
	k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(org).
		WithStatusSubresource(&grafanav1alpha1.GrafanaOrganization{}).Build()
	r := &GrafanaOrganizationReconciler{
		Client:        k8sClient,
		Scheme:        scheme,
		GrafanaClient: grafana.NewClient(server.URL, "admin", "admin"),
	}

	ctx := context.Background()
	req := ctrl.Request{NamespacedName: types.NamespacedName{Name: "existing-org", Namespace: "default"}}
	// First pass adds the finalizer; second pass adopts and syncs.
	for i := 0; i < 2; i++ {
		if _, err := r.Reconcile(ctx, req); err != nil {
			t.Fatalf("reconcile %d failed: %v", i, err)
		}
	}

	var synced grafanav1alpha1.GrafanaOrganization
	if err := k8sClient.Get(ctx, req.NamespacedName, &synced); err != nil {
		t.Fatalf("failed to get CR: %v", err)
	}
	if synced.Status.GrafanaID != 7 {
		t.Errorf("expected adopted org ID 7, got %d", synced.Status.GrafanaID)
	}
	if synced.Status.CreatedByOperator {
		t.Error("expected adopted org to record createdByOperator=false")
	}
	if synced.Status.Phase != PhaseSynced {
		t.Errorf("expected phase %q, got %q", PhaseSynced, synced.Status.Phase)
	}
}

func TestOrgReconcileCreateRecordsCreatedByOperator(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/orgs/name/NewOrg":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/api/orgs":
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(grafana.CreateOrganizationResponse{OrgID: 8, Message: "Organization created"})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	org := &grafanav1alpha1.GrafanaOrganization{
		ObjectMeta: metav1.ObjectMeta{UID: "fixture-uid", Name: "new-org", Namespace: "default"},
		Spec:       grafanav1alpha1.GrafanaOrganizationSpec{Name: "NewOrg"},
	}

	scheme := newContactPointTestScheme(t)
	k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(org).
		WithStatusSubresource(&grafanav1alpha1.GrafanaOrganization{}).Build()
	r := &GrafanaOrganizationReconciler{
		Client:        k8sClient,
		Scheme:        scheme,
		GrafanaClient: grafana.NewClient(server.URL, "admin", "admin"),
	}

	ctx := context.Background()
	req := ctrl.Request{NamespacedName: types.NamespacedName{Name: "new-org", Namespace: "default"}}
	for i := 0; i < 2; i++ {
		if _, err := r.Reconcile(ctx, req); err != nil {
			t.Fatalf("reconcile %d failed: %v", i, err)
		}
	}

	var synced grafanav1alpha1.GrafanaOrganization
	if err := k8sClient.Get(ctx, req.NamespacedName, &synced); err != nil {
		t.Fatalf("failed to get CR: %v", err)
	}
	if synced.Status.GrafanaID != 8 {
		t.Errorf("expected created org ID 8, got %d", synced.Status.GrafanaID)
	}
	if !synced.Status.CreatedByOperator {
		t.Error("expected operator-created org to record createdByOperator=true")
	}
}
