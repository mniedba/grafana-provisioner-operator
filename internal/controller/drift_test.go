package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestConfigMapOnlyChangeReconcilesDashboardAndAlert(t *testing.T) {
	for _, kind := range []string{"dashboard", "alert"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			writes := 0
			var last map[string]interface{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					if writes > 0 && kind == "dashboard" {
						model := last["dashboard"].(map[string]interface{})
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"dashboard": map[string]interface{}{"id": 1, "uid": model["uid"]}})
						return
					}
					if writes > 0 && kind == "alert" {
						_ = json.NewEncoder(w).Encode(last)
						return
					}
					_, _ = w.Write([]byte(`[]`))
					return
				}
				writes++
				if err := json.NewDecoder(r.Body).Decode(&last); err != nil {
					t.Error(err)
				}
				uid, _ := last["uid"].(string)
				if model, ok := last["dashboard"].(map[string]interface{}); ok {
					uid, _ = model["uid"].(string)
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"uid": uid, "id": 1})
			}))
			defer server.Close()
			org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7, Phase: PhaseSynced}}
			folder := &api.GrafanaDashboardFolder{ObjectMeta: metav1.ObjectMeta{Name: "folder", Namespace: "default"}, Spec: api.GrafanaDashboardFolderSpec{OrganizationRef: "org"}, Status: api.GrafanaDashboardFolderStatus{GrafanaUID: "folder", Phase: PhaseSynced}}
			cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "content", Namespace: "default"}, Data: map[string]string{}}
			var obj client.Object
			if kind == "dashboard" {
				cm.Data["content"] = `{"description":"first"}`
				obj = &api.GrafanaDashboard{ObjectMeta: metav1.ObjectMeta{Name: "dashboard", Namespace: "default", UID: "dashboard-cr"}, Spec: api.GrafanaDashboardSpec{Title: "Dashboard", OrganizationRef: "org", ConfigMapRef: &api.ConfigMapKeyRef{Name: "content", Key: "content"}}}
			} else {
				cm.Data["content"] = `[{"refId":"A","datasourceUid":"__expr__","model":{"expression":"1"}}]`
				obj = &api.GrafanaAlertRule{ObjectMeta: metav1.ObjectMeta{Name: "alert", Namespace: "default", UID: "alert-cr"}, Spec: api.GrafanaAlertRuleSpec{Title: "Alert", OrganizationRef: "org", FolderRef: "folder", RuleGroup: "group", Condition: "A", ConfigMapRef: &api.ConfigMapKeyRef{Name: "content", Key: "content"}}}
			}
			c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(obj, org, folder, cm).WithStatusSubresource(obj).Build()
			g := grafana.NewClient(server.URL, "admin", "test")
			var run func(context.Context, ctrl.Request) (ctrl.Result, error)
			if kind == "dashboard" {
				run = (&GrafanaDashboardReconciler{Client: c, GrafanaClient: g}).Reconcile
			} else {
				run = (&GrafanaAlertRuleReconciler{Client: c, GrafanaClient: g}).Reconcile
			}
			key := client.ObjectKeyFromObject(obj)
			result, err := run(ctx, ctrl.Request{NamespacedName: key})
			if err != nil {
				t.Fatal(err)
			}
			if result.RequeueAfter != driftInterval {
				t.Fatal("successful sync did not schedule drift check")
			}
			if kind == "dashboard" {
				cm.Data["content"] = `{"description":"second"}`
			} else {
				cm.Data["content"] = `[{"refId":"A","datasourceUid":"__expr__","model":{"expression":"2"}}]`
			}
			if err = c.Update(ctx, cm); err != nil {
				t.Fatal(err)
			}
			requests := configMapReferences(ctx, c, cm, kind == "dashboard")
			if len(requests) != 1 || requests[0].NamespacedName != key {
				t.Fatalf("ConfigMap update did not enqueue consumer: %+v", requests)
			}
			if _, err = run(ctx, requests[0]); err != nil {
				t.Fatal(err)
			}
			if writes != 2 {
				t.Fatalf("ConfigMap-only update did not write: %d", writes)
			}
			if kind == "dashboard" {
				if last["dashboard"].(map[string]interface{})["description"] != "second" {
					t.Fatal("stale dashboard content")
				}
			} else {
				if last["data"].([]interface{})[0].(map[string]interface{})["model"].(map[string]interface{})["expression"] != "2" {
					t.Fatal("stale alert content")
				}
			}
			if _, err = run(ctx, ctrl.Request{NamespacedName: key}); err != nil {
				t.Fatal(err)
			}
			if writes != 2 {
				t.Fatal("immediate self event caused redundant write")
			}
		})
	}
}

func TestDriftDiscoveryDistinguishesDeletionReplacementAndFailure(t *testing.T) {
	for _, tc := range []struct {
		name             string
		code             int
		body             string
		missing, wantErr bool
	}{
		{"deleted", 404, ``, true, false},
		{"transient", 500, ``, false, true},
		{"same UID replacement", 200, `{"id":99,"uid":"original"}`, false, true},
		{"original", 200, `{"id":1,"uid":"original"}`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/datasources/uid/original" || r.Header.Get("X-Grafana-Org-Id") != "7" {
					t.Errorf("unbound lookup %s", r.URL.Path)
				}
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			ds := &api.GrafanaDatasource{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{lastDriftSyncAnnotation: time.Now().Format(time.RFC3339Nano)}}, Status: api.GrafanaDatasourceStatus{GrafanaID: 1, GrafanaUID: "original"}}
			missing, err := checkDriftTarget(context.Background(), grafana.NewClient(server.URL, "admin", "test"), ds, managementBinding{OrgID: 7})
			if missing != tc.missing || (err != nil) != tc.wantErr {
				t.Fatalf("missing=%v err=%v", missing, err)
			}
		})
	}
}

func TestMissingNumericTargetIsBoundedAndDoesNotRecreate(t *testing.T) {
	ctx := context.Background()
	deleted := false
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writes++
			t.Errorf("unexpected mutation: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(500)
			return
		}
		if deleted {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write([]byte(`{"id":7,"name":"Organization"}`))
	}))
	defer server.Close()
	org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default", UID: "org-uid"}, Spec: api.GrafanaOrganizationSpec{Name: "Organization"}}
	c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithObjects(org).WithStatusSubresource(org).Build()
	r := &GrafanaOrganizationReconciler{Client: c, GrafanaClient: grafana.NewClient(server.URL, "admin", "test")}
	req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(org)}
	if _, err := r.Reconcile(ctx, req); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, req.NamespacedName, org); err != nil {
		t.Fatal(err)
	}
	org.Annotations[lastDriftSyncAnnotation] = time.Now().Add(-2 * driftInterval).Format(time.RFC3339Nano)
	if err := c.Update(ctx, org); err != nil {
		t.Fatal(err)
	}
	deleted = true
	result, err := r.Reconcile(ctx, req)
	if err != nil || result.RequeueAfter != driftInterval {
		t.Fatalf("missing target retry result=%+v err=%v", result, err)
	}
	if err = c.Get(ctx, req.NamespacedName, org); err != nil {
		t.Fatal(err)
	}
	if org.Status.Phase != PhaseFailed || org.Status.Conditions[0].Reason != "MissingTarget" {
		t.Fatalf("missing target condition absent: %+v", org.Status)
	}
	rv := org.ResourceVersion
	if _, err = r.Reconcile(ctx, req); err != nil {
		t.Fatal(err)
	}
	if err = c.Get(ctx, req.NamespacedName, org); err != nil {
		t.Fatal(err)
	}
	if org.ResourceVersion != rv {
		t.Fatal("stable missing condition caused another status write/self event")
	}
	if writes != 0 {
		t.Fatalf("recreated or retargeted deleted numeric identity: %d", writes)
	}
}

func TestRecreationRefusesReplacementAlertingName(t *testing.T) {
	for _, kind := range []string{"alert", "contact"} {
		t.Run(kind, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("unexpected mutation: %s", r.Method)
					w.WriteHeader(500)
					return
				}
				if r.URL.Path == "/api/v1/provisioning/alert-rules/original" {
					w.WriteHeader(404)
					return
				}
				if kind == "alert" {
					_, _ = w.Write([]byte(`[{"uid":"replacement","title":"Declared","folderUID":"folder","ruleGroup":"group"}]`))
				} else {
					_, _ = w.Write([]byte(`[{"uid":"replacement","name":"Declared"}]`))
				}
			}))
			defer server.Close()
			var obj client.Object
			if kind == "alert" {
				obj = &api.GrafanaAlertRule{Spec: api.GrafanaAlertRuleSpec{Title: "Declared", RuleGroup: "group"}, Status: api.GrafanaAlertRuleStatus{GrafanaUID: "original"}}
			} else {
				obj = &api.GrafanaContactPoint{Spec: api.GrafanaContactPointSpec{Name: "Declared"}, Status: api.GrafanaContactPointStatus{GrafanaUID: "original"}}
			}
			missing, err := checkDriftTarget(context.Background(), grafana.NewClient(server.URL, "admin", "test"), obj, managementBinding{OrgID: 7, FolderUID: "folder"})
			if missing || err == nil {
				t.Fatalf("replacement name accepted for recreation: missing=%v err=%v", missing, err)
			}
		})
	}
}
