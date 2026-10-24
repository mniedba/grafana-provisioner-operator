package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func creationFixture(t *testing.T, endpoint string, memberships []api.UserOrgMembership) (client.Client, *api.GrafanaUser, *GrafanaUserReconciler) {
	t.Helper()
	u := &api.GrafanaUser{ObjectMeta: metav1.ObjectMeta{Name: "user", Namespace: "default", UID: "user-cr"}, Spec: api.GrafanaUserSpec{Email: "created@example.invalid", Orgs: memberships}}
	orgA := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7, Phase: PhaseSynced}}
	orgB := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "b", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 8, Phase: PhaseSynced}}
	c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(u, orgA, orgB).WithStatusSubresource(u).Build()
	return c, u, &GrafanaUserReconciler{Client: c, GrafanaClient: grafana.NewClient(endpoint, "admin", "test")}
}

func TestCreatedUserExactMembershipsIncludingEmptyPreservesAdopted(t *testing.T) {
	for _, mode := range []string{"created", "adopted", "empty"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			exists := mode == "adopted"
			creates, removes := 0, 0
			members := map[int64]string{99: "Viewer"}
			if mode == "empty" {
				members[99] = "None"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/api/users/lookup":
					if !exists {
						w.WriteHeader(404)
						return
					}
					_, _ = w.Write([]byte(`{"id":9,"email":"created@example.invalid"}`))
				case r.Method == http.MethodGet && r.URL.Path == "/api/users/9":
					_, _ = w.Write([]byte(`{"id":9,"email":"created@example.invalid"}`))
				case r.Method == http.MethodGet && r.URL.Path == "/api/admin/settings":
					if mode == "empty" {
						_, _ = w.Write([]byte(`{"users":{"auto_assign_org":"true","auto_assign_org_role":"None"}}`))
					} else {
						_, _ = w.Write([]byte(`{"users":{"auto_assign_org":"true","auto_assign_org_role":"Viewer"}}`))
					}
				case r.Method == http.MethodPost && r.URL.Path == "/api/admin/users":
					creates++
					exists = true
					var req grafana.CreateUserRequest
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
						t.Error(err)
					}
					if mode == "created" && req.OrgID != 7 {
						t.Errorf("wrong bootstrap org: %d", req.OrgID)
					}
					if mode == "empty" && req.OrgID != 0 {
						t.Errorf("empty-list behavior changed: %d", req.OrgID)
					}
					if req.OrgID > 0 {
						members[req.OrgID] = "Viewer"
					}
					_, _ = w.Write([]byte(`{"id":9}`))
				case r.Method == http.MethodPut && r.URL.Path == "/api/admin/users/9/permissions":
				case r.Method == http.MethodGet && r.URL.Path == "/api/users/9/orgs":
					items := []grafana.UserOrganization{}
					for id, role := range members {
						items = append(items, grafana.UserOrganization{OrgID: id, Role: role})
					}
					_ = json.NewEncoder(w).Encode(items)
				case r.URL.Path == "/api/orgs/7/users" || r.URL.Path == "/api/orgs/8/users":
					id := int64(7)
					if strings.Contains(r.URL.Path, "/8/") {
						id = 8
					}
					if r.Method == http.MethodGet {
						if role, ok := members[id]; ok {
							_ = json.NewEncoder(w).Encode([]grafana.OrgUser{{UserID: 9, Email: "created@example.invalid", Role: role}})
						} else {
							_, _ = w.Write([]byte(`[]`))
						}
					} else {
						var body grafana.AddOrgUserRequest
						_ = json.NewDecoder(r.Body).Decode(&body)
						members[id] = body.Role
					}
				case r.Method == http.MethodDelete && r.URL.Path == "/api/orgs/99/users/9":
					if mode != "empty" && (members[7] != "Viewer" || members[8] != "Editor") {
						t.Error("removed outside membership before all desired memberships established")
					}
					removes++
					delete(members, 99)
				case r.Method == http.MethodDelete && (r.URL.Path == "/api/orgs/7/users/9" || r.URL.Path == "/api/orgs/8/users/9"):
					id := int64(7)
					if strings.Contains(r.URL.Path, "/8/") {
						id = 8
					}
					delete(members, id)
					removes++
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(500)
				}
			}))
			defer server.Close()
			orgs := []api.UserOrgMembership{{OrganizationRef: "a", Role: "Viewer"}, {OrganizationRef: "b", Role: "Editor"}}
			if mode == "empty" {
				orgs = nil
			}
			c, u, r := creationFixture(t, server.URL, orgs)
			req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(u)}
			if _, err := r.Reconcile(ctx, req); err != nil {
				t.Fatal(err)
			}
			if err := c.Get(ctx, req.NamespacedName, u); err != nil {
				t.Fatal(err)
			}
			if mode == "created" {
				if len(members) != 2 || removes != 1 || !u.Status.CreatedByOperator {
					t.Fatalf("exact membership/provenance not enforced: %+v", members)
				}
				members[99] = "Viewer"
				u.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-10 * time.Minute).Format(time.RFC3339Nano)
				if err := c.Update(ctx, u); err != nil {
					t.Fatal(err)
				}
				if _, err := r.Reconcile(ctx, req); err != nil {
					t.Fatal(err)
				}
				if removes != 2 {
					t.Fatal("periodic cleanup did not remove external membership")
				}
				if err := c.Get(ctx, req.NamespacedName, u); err != nil {
					t.Fatal(err)
				}
				u.Spec.Orgs = nil
				if err := c.Update(ctx, u); err != nil {
					t.Fatal(err)
				}
				if _, err := r.Reconcile(ctx, req); err != nil {
					t.Fatal(err)
				}
				if len(members) != 0 || !exists {
					t.Fatal("explicit-to-empty did not preserve account with zero memberships")
				}
				if err := c.Get(ctx, req.NamespacedName, u); err != nil {
					t.Fatal(err)
				}
				u.Spec.Orgs = orgs
				if err := c.Update(ctx, u); err != nil {
					t.Fatal(err)
				}
				if _, err := r.Reconcile(ctx, req); err != nil {
					t.Fatal(err)
				}
				if len(members) != 2 || members[7] != "Viewer" || members[8] != "Editor" {
					t.Fatal("empty-to-explicit did not restore declared memberships")
				}
			} else if mode == "empty" {
				if removes != 1 || len(members) != 0 || !exists {
					t.Fatal("initial empty user retained bootstrap membership or lost account")
				}
			} else if removes != 0 {
				t.Fatal("adopted membership changed")
			}
			if (mode == "adopted" && creates != 0) || (mode != "adopted" && creates != 1) {
				t.Fatalf("unexpected creates: %d", creates)
			}
		})
	}
}

func TestCreationPreflightBlocksUnsafeOrUnverifiableSettings(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int
		body string
	}{
		{"unauthorized", 403, `secret-settings-value`},
		{"missing", 200, `{}`},
		{"unknown role", 200, `{"users":{"auto_assign_org":"true","auto_assign_org_role":"Unknown"}}`},
		{"disabled", 200, `{"users":{"auto_assign_org":"false","auto_assign_org_role":"Viewer"}}`},
		{"excessive role", 200, `{"users":{"auto_assign_org":"true","auto_assign_org_role":"Admin"}}`},
		{"decode", 200, `secret-settings-value`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posts := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					posts++
					w.WriteHeader(500)
					return
				}
				if r.URL.Path == "/api/users/lookup" {
					w.WriteHeader(404)
					return
				}
				if r.URL.Path != "/api/admin/settings" {
					t.Errorf("unexpected lookup %s", r.URL.Path)
				}
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			_, u, r := creationFixture(t, server.URL, []api.UserOrgMembership{{OrganizationRef: "a", Role: "Viewer"}})
			_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(u)})
			if err == nil || posts != 0 {
				t.Fatalf("unsafe creation allowed: posts=%d err=%v", posts, err)
			}
			if strings.Contains(err.Error(), "secret-settings-value") {
				t.Fatal("settings leaked")
			}
		})
	}
}

func TestCreationProvenanceSurvivesStatusFailure(t *testing.T) {
	ctx := context.Background()
	c, u, r := creationFixture(t, "http://grafana:3000", nil)
	if _, err := prepareManagement(ctx, c, r.GrafanaClient, u, "GrafanaUser"); err != nil {
		t.Fatal(err)
	}
	if err := persistUserOrigin(ctx, c, u, userOriginPending); err != nil {
		t.Fatal(err)
	}
	u.Status.GrafanaID = 9
	if err := persistUserOrigin(ctx, c, u, userOriginCreated); err != nil {
		t.Fatal(err)
	}
	if err := updateManagedStatus(ctx, failingStatusClient{c}, u); err == nil {
		t.Fatal("expected status failure")
	}
	fresh := &api.GrafanaUser{}
	if err := c.Get(ctx, client.ObjectKeyFromObject(u), fresh); err != nil {
		t.Fatal(err)
	}
	if fresh.Status.GrafanaID != 0 {
		t.Fatal("status unexpectedly persisted")
	}
	if _, err := prepareManagement(ctx, c, r.GrafanaClient, fresh, "GrafanaUser"); err != nil {
		t.Fatal(err)
	}
	if fresh.Status.GrafanaID != 9 || !fresh.Status.CreatedByOperator {
		t.Fatal("durable created provenance not restored")
	}
}

func TestAmbiguousUserCreationStopsRetriesAndDeletionButAllowsRetain(t *testing.T) {
	ctx := context.Background()
	posts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/admin/settings" && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"users":{"auto_assign_org":"true","auto_assign_org_role":"None"}}`))
			return
		}
		if r.Method == http.MethodPost {
			posts++
			w.WriteHeader(500)
			return
		}
		if r.URL.Path == "/api/users/lookup" {
			w.WriteHeader(404)
			return
		}
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(500)
	}))
	defer server.Close()
	c, u, r := creationFixture(t, server.URL, nil)
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(u)}
	if _, err := r.Reconcile(ctx, req); err == nil {
		t.Fatal("expected failed create")
	}
	if _, err := r.Reconcile(ctx, req); err == nil {
		t.Fatal("ambiguous create was retried")
	}
	if posts != 1 {
		t.Fatal("duplicate create")
	}
	if err := c.Get(ctx, req.NamespacedName, u); err != nil {
		t.Fatal(err)
	}
	// Retain must be acknowledged while the CR exists, even though pending creation blocks other work.
	u.Spec.DeletionPolicy = "Retain"
	if err := c.Update(ctx, u); err != nil {
		t.Fatal(err)
	}
	_, _ = r.Reconcile(ctx, req)
	if err := c.Get(ctx, req.NamespacedName, u); err != nil {
		t.Fatal(err)
	}
	if u.Annotations[policyAnnotation] != "Retain" {
		t.Fatal("Retain not acknowledged")
	}
	if err := c.Delete(ctx, u); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Reconcile(ctx, req); err != nil {
		t.Fatal(err)
	}
	if posts != 1 {
		t.Fatal("Retain issued remote mutation")
	}
}

func TestPendingUserCreationDeletionNeverDiscoversByEmail(t *testing.T) {
	ctx := context.Background()
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		t.Errorf("pending deletion called Grafana: %s", r.URL.Path)
		w.WriteHeader(500)
	}))
	defer server.Close()
	c, u, r := creationFixture(t, server.URL, nil)
	if _, err := prepareManagement(ctx, c, r.GrafanaClient, u, "GrafanaUser"); err != nil {
		t.Fatal(err)
	}
	if err := persistUserOrigin(ctx, c, u, userOriginPending); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(ctx, u); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(u)}); err == nil {
		t.Fatal("pending deletion was allowed")
	}
	if err := c.Get(ctx, client.ObjectKeyFromObject(u), u); err != nil {
		t.Fatal(err)
	}
	if !ContainsFinalizer(u.Finalizers, FinalizerName) || calls != 0 {
		t.Fatal("pending deletion lost protection")
	}
}

type failingUserCreationCheckpoint struct{ client.Client }

func (c failingUserCreationCheckpoint) Update(ctx context.Context, obj client.Object, opts ...client.UpdateOption) error {
	if _, ok := obj.(*api.GrafanaUser); ok {
		var b managementBinding
		_ = json.Unmarshal([]byte(obj.GetAnnotations()[managementAnnotation]), &b)
		if b.UserOrigin == userOriginCreated {
			return fmt.Errorf("metadata unavailable after creation")
		}
	}
	return c.Client.Update(ctx, obj, opts...)
}

func TestUserCreatedResponseWithoutCheckpointStaysAmbiguous(t *testing.T) {
	ctx := context.Background()
	creates, lookups := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/admin/settings" && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"users":{"auto_assign_org":"true","auto_assign_org_role":"None"}}`))
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/users/lookup" {
			lookups++
			w.WriteHeader(404)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/admin/users" {
			creates++
			_, _ = w.Write([]byte(`{"id":9}`))
			return
		}
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(500)
	}))
	defer server.Close()
	c, u, r := creationFixture(t, server.URL, nil)
	r.Client = failingUserCreationCheckpoint{c}
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(u)}
	if _, err := r.Reconcile(ctx, req); err == nil {
		t.Fatal("expected metadata checkpoint failure")
	}
	r.Client = c
	if _, err := r.Reconcile(ctx, req); err == nil {
		t.Fatal("ambiguous successful response automatically adopted")
	}
	if creates != 1 || lookups != 1 {
		t.Fatalf("retried uncertain operation: creates=%d lookups=%d", creates, lookups)
	}
	if err := c.Get(ctx, req.NamespacedName, u); err != nil {
		t.Fatal(err)
	}
	var b managementBinding
	_ = json.Unmarshal([]byte(u.Annotations[managementAnnotation]), &b)
	if b.UserOrigin != userOriginPending || b.ResourceID != 0 || u.Status.CreatedByOperator {
		t.Fatal("uncertain response granted cleanup authority")
	}
}

func TestExactMembershipRemovalFailureIsReenumerated(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/users/9/orgs" {
			_, _ = w.Write([]byte(`[{"orgId":7},{"orgId":99}]`))
			return
		}
		if r.Method == http.MethodDelete && r.URL.Path == "/api/orgs/99/users/9" {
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
	_, u, r := creationFixture(t, server.URL, []api.UserOrgMembership{{OrganizationRef: "a"}})
	b, _ := json.Marshal(managementBinding{UserOrigin: userOriginCreated})
	u.Annotations = map[string]string{managementAnnotation: string(b)}
	u.Status.GrafanaID = 9
	u.Status.ManagedOrgIDs = map[string]int64{"a": 7}
	if err := r.restrictCreatedUserMemberships(context.Background(), u); err == nil {
		t.Fatal("expected revoke failure")
	}
	if err := r.restrictCreatedUserMemberships(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 {
		t.Fatal("failed extra membership removal was forgotten")
	}
}

func TestNewEmptyUserRejectsViewerBootstrapBeforeCreation(t *testing.T) {
	posts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			posts++
			w.WriteHeader(500)
			return
		}
		if r.URL.Path == "/api/users/lookup" {
			w.WriteHeader(404)
			return
		}
		if r.URL.Path == "/api/admin/settings" {
			_, _ = w.Write([]byte(`{"users":{"auto_assign_org":"true","auto_assign_org_role":"Viewer"}}`))
			return
		}
		t.Errorf("unexpected request %s", r.URL.Path)
		w.WriteHeader(500)
	}))
	defer server.Close()
	_, u, r := creationFixture(t, server.URL, nil)
	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(u)}); err == nil {
		t.Fatal("Viewer bootstrap accepted for zero-organization user")
	}
	if posts != 0 {
		t.Fatal("unsafe empty user was created before preflight rejection")
	}
}

func TestEmptyMembershipLastAdminRefusalSurvivesRestartAndRetries(t *testing.T) {
	ctx := context.Background()
	allowRemoval := false
	removed := false
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/users/9":
			_, _ = w.Write([]byte(`{"id":9,"email":"created@example.invalid"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/admin/users/9/permissions":
		case r.Method == http.MethodDelete && r.URL.Path == "/api/orgs/7/users/9":
			attempts++
			if !allowRemoval {
				w.WriteHeader(400)
				return
			}
			removed = true
		case r.Method == http.MethodGet && r.URL.Path == "/api/users/9/orgs":
			if !removed {
				_, _ = w.Write([]byte(`[{"orgId":7,"role":"Admin"}]`))
			} else {
				_, _ = w.Write([]byte(`[]`))
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer server.Close()
	c, u, r := creationFixture(t, server.URL, nil)
	if _, err := prepareManagement(ctx, c, r.GrafanaClient, u, "GrafanaUser"); err != nil {
		t.Fatal(err)
	}
	if err := persistUserOrigin(ctx, c, u, userOriginPending); err != nil {
		t.Fatal(err)
	}
	u.Status.GrafanaID = 9
	if err := persistUserOrigin(ctx, c, u, userOriginCreated); err != nil {
		t.Fatal(err)
	}
	u.Status.ManagedOrgRefs = []string{"a"}
	u.Status.ManagedOrgIDs = map[string]int64{"a": 7}
	if err := updateManagedStatus(ctx, c, u); err != nil {
		t.Fatal(err)
	}
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(u)}
	if _, err := r.Reconcile(ctx, req); err == nil {
		t.Fatal("last-admin refusal ignored")
	}
	if err := c.Get(ctx, req.NamespacedName, u); err != nil {
		t.Fatal(err)
	}
	if u.Status.GrafanaID != 9 || u.Status.ManagedOrgIDs["a"] != 7 {
		t.Fatal("refused membership cleanup lost identity or retry bookkeeping")
	}
	allowRemoval = true
	restarted := &GrafanaUserReconciler{Client: c, GrafanaClient: grafana.NewClient(server.URL, "admin", "test")}
	if _, err := restarted.Reconcile(ctx, req); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, req.NamespacedName, u); err != nil {
		t.Fatal(err)
	}
	if !removed || attempts != 2 || u.Status.GrafanaID != 9 || len(u.Status.ManagedOrgIDs) != 0 || u.Status.Phase != PhaseSynced {
		t.Fatalf("empty membership retry failed: %+v", u.Status)
	}
}

func TestUndeclaredJITUserTriggersNoGrafanaRequests(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		t.Errorf("undeclared JIT user triggered %s %s", r.Method, r.URL.Path)
		w.WriteHeader(500)
	}))
	defer server.Close()
	c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).Build()
	r := &GrafanaUserReconciler{Client: c, GrafanaClient: grafana.NewClient(server.URL, "admin", "test")}
	result, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKey{Namespace: "default", Name: "external-sso-user"}})
	if err != nil || result.RequeueAfter != 0 || calls != 0 {
		t.Fatalf("undeclared user was managed: result=%+v error=%v calls=%d", result, err, calls)
	}
}

func TestEmptyBootstrapCleanupRetriesWithoutDeletingOrganization(t *testing.T) {
	present, attempts := true, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/api/users/9/orgs":
			if present {
				_, _ = w.Write([]byte(`[{"orgId":2,"role":"None"}]`))
			} else {
				_, _ = w.Write([]byte(`[]`))
			}
		case req.Method == http.MethodDelete && req.URL.Path == "/api/orgs/2/users/9":
			attempts++
			if attempts == 1 {
				w.WriteHeader(503)
				return
			}
			present = false
		default:
			t.Errorf("cleanup must not delete the organization or global user: %s %s", req.Method, req.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer server.Close()
	_, u, r := creationFixture(t, server.URL, nil)
	binding, _ := json.Marshal(managementBinding{UserOrigin: userOriginCreated, ResourceID: 9})
	u.Annotations = map[string]string{managementAnnotation: string(binding)}
	u.Status.GrafanaID = 9
	if err := r.restrictCreatedUserMemberships(context.Background(), u); err == nil || !present {
		t.Fatal("failed cleanup must leave bootstrap membership pending")
	}
	if err := r.restrictCreatedUserMemberships(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if present || attempts != 2 {
		t.Fatal("bootstrap cleanup did not retry")
	}
}
