package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestFinalizationRequiresConfirmedOriginalParentAbsence(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      int
		parentID  int64
		finalized bool
	}{
		{"absent", 404, 0, true}, {"forbidden", 403, 0, false}, {"transient", 503, 0, false},
		{"still-present", 200, 2, false}, {"mismatched-parent", 200, 99, false}, {"invalid-parent", 200, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			parentCalls, scopedCalls := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.URL.Path == "/api/orgs/2" {
					parentCalls++
					if r.Header.Get("X-Grafana-Org-Id") != "" {
						t.Error("parent absence lookup must be global")
					}
					w.WriteHeader(tc.code)
					if tc.code == 200 {
						_ = json.NewEncoder(w).Encode(grafana.Organization{ID: tc.parentID, Name: "Parent"})
					}
					return
				}
				scopedCalls++
				w.WriteHeader(http.StatusForbidden)
			}))
			defer server.Close()
			org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "parent", Namespace: "default", UID: "parent-uid"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 2, Phase: PhaseSynced}}
			team := &api.GrafanaTeam{ObjectMeta: metav1.ObjectMeta{Name: "child", Namespace: "default", UID: "child-uid"}, Spec: api.GrafanaTeamSpec{Name: "Child", OrganizationRef: "parent"}}
			c := fake.NewClientBuilder().WithScheme(newFolderTestScheme(t)).WithObjects(org, team).WithStatusSubresource(team).Build()
			g := grafana.NewClient(server.URL, "admin", "synthetic")
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err := prepareManagement(ctx, c, g, team, "GrafanaTeam")
			must(err)
			team.Status.GrafanaID = 42
			must(checkpointManagedTarget(ctx, c, team))
			must(updateManagedStatus(ctx, c, team))
			must(c.Delete(ctx, team))
			r := &GrafanaTeamReconciler{Client: c, GrafanaClient: g}
			_, err = r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(team)})
			if (err == nil) != tc.finalized {
				t.Fatalf("unexpected finalization result: %v", err)
			}
			current := &api.GrafanaTeam{}
			getErr := c.Get(ctx, client.ObjectKeyFromObject(team), current)
			claims := &corev1.ConfigMapList{}
			must(c.List(ctx, claims))
			if tc.finalized {
				if !apierrors.IsNotFound(getErr) || len(claims.Items) != 0 || scopedCalls != 0 {
					t.Fatalf("absent parent cleanup incomplete: get=%v claims=%d scoped=%d", getErr, len(claims.Items), scopedCalls)
				}
			} else {
				must(getErr)
				if !ContainsFinalizer(current.Finalizers, FinalizerName) || len(claims.Items) == 0 {
					t.Fatal("unconfirmed absence lost finalizer or claim")
				}
			}
			if parentCalls != 1 {
				t.Fatalf("expected one global parent check, got %d", parentCalls)
			}
			if tc.parentID != 2 && scopedCalls != 0 {
				t.Fatal("unconfirmed/absent parent should not issue child requests")
			}
		})
	}
}
