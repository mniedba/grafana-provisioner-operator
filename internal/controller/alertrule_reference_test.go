package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestDatasourceReferenceRequiresSameSyncedTarget(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected remote lookup could select an unrelated same-named datasource: %s", r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	for _, tc := range []struct {
		name       string
		orgID      int64
		phase, uid string
		bindingOrg int64
		want       bool
	}{
		{"same organization", 7, PhaseSynced, "shared-uid", 7, true},
		{"other organization same UID", 8, PhaseSynced, "shared-uid", 8, false},
		{"pending must not fall back by name", 7, PhasePending, "", 7, false},
		{"stale original binding", 7, PhaseSynced, "shared-uid", 8, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			binding, _ := json.Marshal(managementBinding{Server: server.URL, OrgID: tc.bindingOrg, ResourceUID: tc.uid})
			ds := &api.GrafanaDatasource{ObjectMeta: metav1.ObjectMeta{Name: "source", Namespace: "default", Annotations: map[string]string{managementAnnotation: string(binding)}}, Spec: api.GrafanaDatasourceSpec{Name: "same-name", OrganizationRef: "source-org"}, Status: api.GrafanaDatasourceStatus{GrafanaUID: tc.uid, Phase: tc.phase}}
			org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "source-org", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: tc.orgID, Phase: PhaseSynced}}
			r := &GrafanaAlertRuleReconciler{Client: fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(ds, org).Build(), GrafanaClient: grafana.NewClient(server.URL, "admin", "test")}
			uid, err := r.resolveDatasourceUID(context.Background(), "default", "source", 7)
			if (err == nil) != tc.want || (tc.want && uid != "shared-uid") {
				t.Fatalf("got UID=%q error=%v; expected allowed=%v", uid, err, tc.want)
			}
		})
	}
}

type changedAlertDependenciesClient struct {
	client.Client
	bound bool
}

func (c *changedAlertDependenciesClient) Update(ctx context.Context, obj client.Object, opts ...client.UpdateOption) error {
	err := c.Client.Update(ctx, obj, opts...)
	if _, ok := obj.(*api.GrafanaAlertRule); ok && err == nil && obj.GetAnnotations()[managementAnnotation] != "" {
		c.bound = true
	}
	return err
}

func (c *changedAlertDependenciesClient) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	if err := c.Client.Get(ctx, key, obj, opts...); err != nil {
		return err
	}
	if c.bound {
		switch value := obj.(type) {
		case *api.GrafanaOrganization:
			value.Status.GrafanaID = 99
		case *api.GrafanaDashboardFolder:
			value.Status.GrafanaUID = "replacement-folder"
		}
	}
	return nil
}

func TestAlertUsesBoundTargetWhenDependenciesChangeDuringReconcile(t *testing.T) {
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Grafana-Org-Id") != "7" {
			t.Errorf("request targeted changed organization: %s", r.Header.Get("X-Grafana-Org-Id"))
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/provisioning/alert-rules" {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/provisioning/alert-rules" {
			writes++
			var body grafana.AlertRule
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.FolderUID != "original-folder" || body.OrgID != 7 {
				t.Errorf("write escaped durable target: %+v", body)
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		t.Errorf("unexpected API request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7, Phase: PhaseSynced}}
	folder := &api.GrafanaDashboardFolder{ObjectMeta: metav1.ObjectMeta{Name: "folder", Namespace: "default"}, Spec: api.GrafanaDashboardFolderSpec{Title: "Folder", OrganizationRef: "org"}, Status: api.GrafanaDashboardFolderStatus{GrafanaUID: "original-folder", Phase: PhaseSynced}}
	rule := &api.GrafanaAlertRule{ObjectMeta: metav1.ObjectMeta{Name: "rule", Namespace: "default", UID: "rule-uid"}, Spec: api.GrafanaAlertRuleSpec{Title: "Rule", RuleGroup: "group", OrganizationRef: "org", FolderRef: "folder", Condition: "A"}}
	c := &changedAlertDependenciesClient{Client: fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(org, folder, rule).WithStatusSubresource(rule).Build()}
	r := &GrafanaAlertRuleReconciler{Client: c, GrafanaClient: grafana.NewClient(server.URL, "admin", "test")}
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(rule)})
	if writes != 1 || err == nil {
		t.Fatalf("expected one failed write to bound target: writes=%d err=%v", writes, err)
	}
}
