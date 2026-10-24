package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestPhysicalClaimRejectsRenamedTargetAlias(t *testing.T) {
	ctx, c, a, g := managementFixture(t)
	if _, err := prepareManagement(ctx, c, g, a, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	a.Status.GrafanaID = 23
	if err := checkpointManagedTarget(ctx, c, a); err != nil {
		t.Fatal(err)
	}
	b := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "alias", Namespace: "default", UID: "alias-uid"}, Spec: api.GrafanaOrganizationSpec{Name: "Renamed organization"}}
	if err := c.Create(ctx, b); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareManagement(ctx, c, g, b, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	b.Status.GrafanaID = 23 // The different logical name resolved to the same remote object.
	if err := checkpointManagedTarget(ctx, c, b); err == nil {
		t.Fatal("another CR adopted a physically claimed object")
	}
}

func TestPhysicalClaimAcquisitionIsAtomic(t *testing.T) {
	ctx, c, a, g := managementFixture(t)
	b := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "alias", Namespace: "default", UID: "alias-uid"}, Spec: api.GrafanaOrganizationSpec{Name: "Different logical name"}}
	if err := c.Create(ctx, b); err != nil {
		t.Fatal(err)
	}
	for _, o := range []*api.GrafanaOrganization{a, b} {
		if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err != nil {
			t.Fatal(err)
		}
		o.Status.GrafanaID = 23
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, o := range []*api.GrafanaOrganization{a, b} {
		wg.Add(1)
		go func(obj *api.GrafanaOrganization) {
			defer wg.Done()
			<-start
			results <- checkpointManagedTarget(ctx, c, obj)
		}(o)
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("want exactly one owner, got %d", successes)
	}
	var cms corev1.ConfigMapList
	if err := c.List(ctx, &cms); err != nil {
		t.Fatal(err)
	}
	physical := 0
	for _, cm := range cms.Items {
		if len(cm.Name) > 15 && cm.Name[:15] == "grafana-target-" {
			physical++
		}
	}
	if physical != 1 {
		t.Fatalf("want one physical claim, got %d", physical)
	}
}

func TestLegacyIdentityMigrationAndRetainEscape(t *testing.T) {
	for _, tc := range []struct {
		name, policy string
		remoteID     int64
		ok           bool
	}{{"matching", "Delete", 7, true}, {"mismatch", "Delete", 9, false}, {"retain mismatch", "Retain", 9, false}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/orgs/name/Original" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(500)
					return
				}
				_ = json.NewEncoder(w).Encode(grafana.Organization{ID: tc.remoteID, Name: "Original"})
			}))
			defer server.Close()
			o := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "legacy", Namespace: "default", UID: "legacy-uid", Finalizers: []string{FinalizerName}}, Spec: api.GrafanaOrganizationSpec{Name: "Original", DeletionPolicy: tc.policy}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7}}
			c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithStatusSubresource(o).WithObjects(o).Build()
			g := grafana.NewClient(server.URL, "admin", "secret")
			_, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization")
			if (err == nil) != tc.ok {
				t.Fatalf("success=%v error=%v", tc.ok, err)
			}
			if tc.ok {
				var b managementBinding
				_ = json.Unmarshal([]byte(o.Annotations[managementAnnotation]), &b)
				if b.ResourceID != 7 || b.ResourceClaimName == "" {
					t.Fatal("verified ID not durably claimed")
				}
			}
			if tc.policy == "Retain" {
				if o.Annotations[policyAnnotation] != "Retain" {
					t.Fatal("safe detach policy not acknowledged")
				}
				if err := c.Delete(ctx, o); err != nil {
					t.Fatal(err)
				}
				if err := c.Get(ctx, client.ObjectKeyFromObject(o), o); err != nil {
					t.Fatal(err)
				}
				state, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization")
				if err != nil || !state.done {
					t.Fatalf("retain detach: %v", err)
				}
			}
		})
	}
}

func TestUIDReservationDoesNotRecordCreation(t *testing.T) {
	ctx := context.Background()
	org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7, Phase: PhaseSynced}}
	f := &api.GrafanaDashboardFolder{ObjectMeta: metav1.ObjectMeta{Name: "folder", Namespace: "default", UID: "folder-uid"}, Spec: api.GrafanaDashboardFolderSpec{Title: "Folder", OrganizationRef: "org"}}
	c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithStatusSubresource(f).WithObjects(org, f).Build()
	g := grafana.NewClient("http://grafana:3000", "admin", "secret")
	if _, err := prepareManagement(ctx, c, g, f, "GrafanaDashboardFolder"); err != nil {
		t.Fatal(err)
	}
	if err := reserveManagedUID(ctx, c, f, "reserved-uid"); err != nil {
		t.Fatal(err)
	}
	var b managementBinding
	_ = json.Unmarshal([]byte(f.Annotations[managementAnnotation]), &b)
	if b.ResourceClaimName == "" || b.ResourceUID != "" || f.Status.GrafanaUID != "" {
		t.Fatal("reservation falsely recorded creation")
	}
	f.Status.GrafanaUID = "reserved-uid"
	if err := checkpointManagedTarget(ctx, c, f); err != nil {
		t.Fatal(err)
	}
	var saved api.GrafanaDashboardFolder
	if err := c.Get(ctx, client.ObjectKeyFromObject(f), &saved); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal([]byte(saved.Annotations[managementAnnotation]), &b)
	if b.ResourceUID != "reserved-uid" {
		t.Fatal("successful target not checkpointed")
	}
}

func TestRetainAcknowledgedWithoutFormerTarget(t *testing.T) {
	for _, targetChanged := range []bool{false, true} {
		name := "missing dependency"
		if targetChanged {
			name = "changed server"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(500) }))
			defer server.Close()
			org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7, Phase: PhaseSynced}}
			f := &api.GrafanaDashboardFolder{ObjectMeta: metav1.ObjectMeta{Name: "folder", Namespace: "default", UID: "folder-uid", Generation: 1}, Spec: api.GrafanaDashboardFolderSpec{Title: "Folder", OrganizationRef: "org"}}
			c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithStatusSubresource(f).WithObjects(org, f).Build()
			g := grafana.NewClient(server.URL, "admin", "secret")
			if _, err := prepareManagement(ctx, c, g, f, "GrafanaDashboardFolder"); err != nil {
				t.Fatal(err)
			}
			f.Status.GrafanaUID = "bound-uid"
			if err := checkpointManagedTarget(ctx, c, f); err != nil {
				t.Fatal(err)
			}
			if targetChanged {
				g = grafana.NewClient(server.URL+"/changed", "admin", "secret")
			} else if err := c.Delete(ctx, org); err != nil {
				t.Fatal(err)
			}
			f.Spec.DeletionPolicy = "Retain"
			f.Generation = 2
			if err := c.Update(ctx, f); err != nil {
				t.Fatal(err)
			}
			if _, err := prepareManagement(ctx, c, g, f, "GrafanaDashboardFolder"); err == nil {
				t.Fatal("unsafe continued reconciliation should fail")
			}
			if f.Annotations[policyAnnotation] != "Retain" || f.Annotations[policyGenerationAnnotation] != "2" {
				t.Fatal("Retain not acknowledged before dependency/target error")
			}
			if err := c.Delete(ctx, f); err != nil {
				t.Fatal(err)
			}
			if err := c.Get(ctx, client.ObjectKeyFromObject(f), f); err != nil {
				t.Fatal(err)
			}
			state, err := prepareManagement(ctx, c, g, f, "GrafanaDashboardFolder")
			if err != nil || !state.done {
				t.Fatalf("retention cleanup failed: %v", err)
			}
			if calls != 0 {
				t.Fatalf("Retain made %d remote requests", calls)
			}
			var cms corev1.ConfigMapList
			if err := c.List(ctx, &cms); err != nil || len(cms.Items) != 0 {
				t.Fatalf("claims left after retain: %v, %d", err, len(cms.Items))
			}
		})
	}
}

func TestRetainDetachIgnoresStaleStatusIdentity(t *testing.T) {
	ctx, c, o, g := managementFixture(t)
	if _, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization"); err != nil {
		t.Fatal(err)
	}
	o.Status.GrafanaID = 7
	if err := checkpointManagedTarget(ctx, c, o); err != nil {
		t.Fatal(err)
	}
	o.Status.GrafanaID = 9
	if err := c.Status().Update(ctx, o); err != nil {
		t.Fatal(err)
	}
	o.Spec.DeletionPolicy = "Retain"
	o.Generation++
	if err := c.Update(ctx, o); err != nil {
		t.Fatal(err)
	}
	_, _ = prepareManagement(ctx, c, g, o, "GrafanaOrganization")
	if err := c.Get(ctx, client.ObjectKeyFromObject(o), o); err != nil {
		t.Fatal(err)
	}
	if o.Annotations[policyAnnotation] != "Retain" {
		t.Fatal("stale status prevented safe policy acknowledgement")
	}
	if err := c.Delete(ctx, o); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, client.ObjectKeyFromObject(o), o); err != nil {
		t.Fatal(err)
	}
	state, err := prepareManagement(ctx, c, g, o, "GrafanaOrganization")
	if err != nil || !state.done {
		t.Fatalf("safe detach blocked: %v", err)
	}
}

func TestMissingUIDResetSurvivesStatusFailure(t *testing.T) {
	ctx := context.Background()
	org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7, Phase: PhaseSynced}}
	ds := &api.GrafanaDatasource{ObjectMeta: metav1.ObjectMeta{Name: "ds", Namespace: "default", UID: "ds-uid"}, Spec: api.GrafanaDatasourceSpec{Name: "Data", OrganizationRef: "org"}}
	base := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithStatusSubresource(ds).WithObjects(org, ds).Build()
	c := metadataResponseClient{base}
	g := grafana.NewClient("http://grafana:3000", "admin", "secret")
	if _, err := prepareManagement(ctx, c, g, ds, "GrafanaDatasource"); err != nil {
		t.Fatal(err)
	}
	ds.Status.GrafanaID = 10
	ds.Status.GrafanaUID = "stable-uid"
	if err := updateManagedStatus(ctx, c, ds); err != nil {
		t.Fatal(err)
	}
	if err := resetMissingManagedTarget(ctx, c, ds); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, client.ObjectKeyFromObject(ds), ds); err != nil {
		t.Fatal(err)
	}
	if ds.Status.GrafanaID != 10 {
		t.Fatal("fixture did not retain stale status")
	}
	if _, err := prepareManagement(ctx, c, g, ds, "GrafanaDatasource"); err != nil {
		t.Fatal(err)
	}
	if ds.Status.GrafanaID != 0 || ds.Status.GrafanaUID != "stable-uid" {
		t.Fatal("missing-target checkpoint was lost")
	}
	ds.Status.GrafanaID = 11
	if err := updateManagedStatus(ctx, c, ds); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, client.ObjectKeyFromObject(ds), ds); err != nil {
		t.Fatal(err)
	}
	var b managementBinding
	if err := json.Unmarshal([]byte(ds.Annotations[managementAnnotation]), &b); err != nil {
		t.Fatal(err)
	}
	if b.ResourceID != 11 || b.RecreatePending {
		t.Fatal("recreated target was not checkpointed")
	}
}
