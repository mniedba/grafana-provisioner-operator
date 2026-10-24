package controller

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func managementFixture(t *testing.T) (context.Context, client.Client, *api.GrafanaOrganization, *grafana.Client) {
	t.Helper()
	ctx := context.Background()
	o := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default", UID: "org-uid", Generation: 1}, Spec: api.GrafanaOrganizationSpec{Name: "Organization"}}
	c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(o).WithStatusSubresource(o).Build()
	return ctx, c, o, grafana.NewClient("http://grafana:3000", "admin", "secret")
}
func TestRetainAcknowledgementSurvivesDeletionAndRestart(t *testing.T) {
	ctx, c, o, g := managementFixture(t)
	o.Spec.DeletionPolicy = "Retain"
	if err := c.Update(ctx, o); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	if o.Annotations[policyAnnotation] != "Retain" || o.Annotations[policyGenerationAnnotation] != "1" {
		t.Fatal("policy not acknowledged")
	}
	if err := c.Delete(ctx, o); err != nil {
		t.Fatal(err)
	}
	var fresh api.GrafanaOrganization
	if err := c.Get(ctx, client.ObjectKeyFromObject(o), &fresh); err != nil {
		t.Fatal(err)
	}
	state, err := prepareManagement(ctx, c, g, &fresh, "GrafanaOrganization")
	if err != nil || !state.done {
		t.Fatalf("detach: %v", err)
	}
	var claims corev1.ConfigMapList
	if err := c.List(ctx, &claims); err != nil || len(claims.Items) != 0 {
		t.Fatalf("claims not released: %v", err)
	}
}
func TestUnacknowledgedRetainNeverDeletes(t *testing.T) {
	ctx, c, o, g := managementFixture(t)
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	o.Spec.DeletionPolicy = "Retain"
	if err := c.Update(ctx, o); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(ctx, o); err != nil {
		t.Fatal(err)
	}
	_ = c.Get(ctx, client.ObjectKeyFromObject(o), o)
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err == nil {
		t.Fatal("must block unacknowledged retention")
	}
}
func TestClaimsRejectAnotherCRAndRetarget(t *testing.T) {
	ctx, c, o, g := managementFixture(t)
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	other := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "alias", Namespace: "default", UID: "other-uid"}, Spec: o.Spec}
	if err := c.Create(ctx, other); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareManagement(ctx, c, g, other, "GrafanaOrganization"); err == nil {
		t.Fatal("duplicate owner accepted")
	}
	o.Spec.Name = "Different"
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err == nil {
		t.Fatal("retarget accepted")
	}
}

type failingStatusClient struct{ client.Client }
type failingStatusWriter struct{ client.SubResourceWriter }

func (f failingStatusClient) Status() client.SubResourceWriter {
	return failingStatusWriter{f.Client.Status()}
}
func (f failingStatusWriter) Update(context.Context, client.Object, ...client.SubResourceUpdateOption) error {
	return fmt.Errorf("status unavailable")
}
func TestIdentityCheckpointSurvivesStatusFailure(t *testing.T) {
	ctx, c, o, g := managementFixture(t)
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	o.Status.GrafanaID = 37
	if err := updateManagedStatus(ctx, failingStatusClient{c}, o); err == nil {
		t.Fatal("expected status failure")
	}
	var fresh api.GrafanaOrganization
	_ = c.Get(ctx, client.ObjectKeyFromObject(o), &fresh)
	if fresh.Status.GrafanaID != 0 {
		t.Fatal("test status unexpectedly persisted")
	}
	if _, err := prepareManagement(ctx, c, g, &fresh, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	if fresh.Status.GrafanaID != 37 {
		t.Fatal("checkpoint not restored")
	}
}
func TestRevocationFailureIsRetriedUsingOriginalOrgID(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (r.URL.Path == "/api/users/lookup" || r.URL.Path == "/api/users/9") {
			_, _ = w.Write([]byte(`{"id":9,"email":"u@example.invalid"}`))
			return
		}
		if r.Method == http.MethodPut && r.URL.Path == "/api/admin/users/9/permissions" {
			return
		}
		if r.Method == http.MethodDelete && r.URL.Path == "/api/orgs/7/users/9" {
			attempts++
			if attempts == 1 {
				w.WriteHeader(500)
			}
			return
		}
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(500)
	}))
	defer server.Close()
	u := &api.GrafanaUser{ObjectMeta: metav1.ObjectMeta{Name: "user", Namespace: "default", UID: "u"}, Spec: api.GrafanaUserSpec{Email: "u@example.invalid"}, Status: api.GrafanaUserStatus{GrafanaID: 9, ManagedOrgRefs: []string{"removed-org"}, ManagedOrgIDs: map[string]int64{"removed-org": 7}}}
	c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(u).WithStatusSubresource(u).Build()
	r := &GrafanaUserReconciler{Client: c, GrafanaClient: grafana.NewClient(server.URL, "admin", "secret")}
	req := ctrl.Request{NamespacedName: types.NamespacedName{Name: u.Name, Namespace: u.Namespace}}
	if _, err := r.Reconcile(context.Background(), req); err == nil {
		t.Fatal("expected first removal to fail")
	}
	var fresh api.GrafanaUser
	_ = c.Get(context.Background(), req.NamespacedName, &fresh)
	if len(fresh.Status.ManagedOrgRefs) != 1 {
		t.Fatal("forgot pending removal")
	}
	if _, err := r.Reconcile(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 {
		t.Fatal("removal was not retried")
	}
	_ = c.Get(context.Background(), req.NamespacedName, &fresh)
	if len(fresh.Status.ManagedOrgRefs) != 0 {
		t.Fatal("completed removal still pending")
	}
}
func TestFinalizerDoesNotSwallowOrganizationReadFailure(t *testing.T) {
	ctx, c, _, g := managementFixture(t)
	team := &api.GrafanaTeam{ObjectMeta: metav1.ObjectMeta{Name: "team", Namespace: "default", UID: "team", Finalizers: []string{FinalizerName}}, Spec: api.GrafanaTeamSpec{Name: "Team", OrganizationRef: "missing"}, Status: api.GrafanaTeamStatus{GrafanaID: 8}}
	_ = c.Create(ctx, team)
	_ = c.Delete(ctx, team)
	_ = c.Get(ctx, client.ObjectKeyFromObject(team), team)
	if _, err := prepareManagement(ctx, c, g, team, "GrafanaTeam"); err == nil || !strings.Contains(err.Error(), "organization") {
		t.Fatalf("expected dependency failure: %v", err)
	}
	if !ContainsFinalizer(team.Finalizers, FinalizerName) {
		t.Fatal("finalizer removed on failure")
	}
}

// Return persisted status after metadata writes, as the Kubernetes API does.
type metadataResponseClient struct{ client.Client }

func (c metadataResponseClient) Update(ctx context.Context, obj client.Object, opts ...client.UpdateOption) error {
	if err := c.Client.Update(ctx, obj, opts...); err != nil {
		return err
	}
	return c.Client.Get(ctx, client.ObjectKeyFromObject(obj), obj)
}
func TestMembershipCheckpointSurvivesPolicyGenerationUpdate(t *testing.T) {
	ctx := context.Background()
	u := &api.GrafanaUser{ObjectMeta: metav1.ObjectMeta{Name: "u", Namespace: "default", UID: "u", Generation: 1}, Spec: api.GrafanaUserSpec{Email: "u@example.invalid"}}
	base := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(u).WithStatusSubresource(u).Build()
	c := metadataResponseClient{base}
	g := grafana.NewClient("http://grafana:3000", "admin", "secret")
	if _, err := prepareManagement(ctx, c, g, u, "GrafanaUser"); err != nil {
		t.Fatal(err)
	}
	u.Status.GrafanaID = 9
	u.Status.ManagedOrgRefs = []string{"removed"}
	u.Status.ManagedOrgIDs = map[string]int64{"removed": 7}
	if err := updateManagedStatus(ctx, failingStatusClient{c}, u); err == nil {
		t.Fatal("expected status failure")
	}
	if err := c.Get(ctx, client.ObjectKeyFromObject(u), u); err != nil {
		t.Fatal(err)
	}
	u.Spec.DeletionPolicy = "Retain"
	u.Generation++
	if err := c.Update(ctx, u); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareManagement(ctx, c, g, u, "GrafanaUser"); err != nil {
		t.Fatal(err)
	}
	if u.Status.GrafanaID != 9 || u.Status.ManagedOrgIDs["removed"] != 7 || len(u.Status.ManagedOrgRefs) != 1 {
		t.Fatalf("lost checkpoint: %+v", u.Status)
	}
}

func TestUnchangedFailureDoesNotWriteStatusAgain(t *testing.T) {
	ctx, c, o, g := managementFixture(t)
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	o.Status.Phase = PhaseFailed
	SetCondition(&o.Status.Conditions, "Ready", metav1.ConditionFalse, "Unavailable", "temporarily unavailable")
	if err := updateManagedStatus(ctx, c, o); err != nil {
		t.Fatal(err)
	}
	first := o.Status.Conditions[0].LastTransitionTime
	SetCondition(&o.Status.Conditions, "Ready", metav1.ConditionFalse, "Unavailable", "temporarily unavailable")
	if !o.Status.Conditions[0].LastTransitionTime.Equal(&first) {
		t.Fatal("unchanged condition moved transition timestamp")
	}
	// This writer fails if called; an unchanged status must not enqueue another self-event.
	if err := updateManagedStatus(ctx, failingStatusClient{c}, o); err != nil {
		t.Fatal(err)
	}
}
