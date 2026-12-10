package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	ext "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestDatasourceSecretReconcile(t *testing.T) {
	ctx := context.Background()
	org := &api.GrafanaOrganization{ObjectMeta: metav1.ObjectMeta{Name: "org", Namespace: "default"}, Status: api.GrafanaOrganizationStatus{GrafanaID: 7, Phase: PhaseSynced}}
	ds := &api.GrafanaDatasource{
		ObjectMeta: metav1.ObjectMeta{Name: "prometheus", Namespace: "default", UID: "test-datasource"},
		Spec: api.GrafanaDatasourceSpec{
			Name: "Prometheus", Type: "prometheus", Access: "proxy", OrganizationRef: org.Name,
			BasicAuth: true, BasicAuthUser: "inline-fallback",
			BasicAuthUserFrom: &api.DatasourceBasicAuthUserSource{SecretKeyRef: api.SecretKeyRef{Name: "auth", Key: "username"}},
			SecureJSONData:    &ext.JSON{Raw: []byte(`{"basicAuthPassword":"inline-fallback","other":"inline-preserved"}`)},
			SecureJSONDataFrom: []api.DatasourceSecureFieldSource{
				{TargetField: "basicAuthPassword", SecretKeyRef: api.SecretKeyRef{Name: "auth", Key: "password"}},
				{TargetField: "httpHeaderValue1", SecretKeyRef: api.SecretKeyRef{Name: "auth", Key: "token"}},
			},
		},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "auth", Namespace: ds.Namespace, UID: "first-secret"},
		Data:       map[string][]byte{"username": []byte("synthetic-user"), "password": []byte("synthetic-old"), "token": []byte("synthetic-token")},
	}
	outsideSecret := secret.DeepCopy()
	outsideSecret.Namespace = "other"
	outsideDatasource := ds.DeepCopy()
	outsideDatasource.Namespace = "other"
	unrelated := ds.DeepCopy()
	unrelated.Name = "unrelated"
	unrelated.Spec.BasicAuthUserFrom = nil
	unrelated.Spec.SecureJSONDataFrom = nil

	c := fake.NewClientBuilder().WithScheme(newContactPointTestScheme(t)).WithStatusSubresource(ds).
		WithIndex(ds, datasourceSecretIndex, datasourceSecretNames).
		WithObjects(ds, org, outsideSecret, outsideDatasource, unrelated).Build()
	type mutation struct {
		method string
		body   grafana.CreateDatasourceRequest
	}
	var reads atomic.Int32
	writes := make(chan mutation, 8)
	var reject atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/orgs/7" {
			_, _ = w.Write([]byte(`{"id":7,"name":"Test Org"}`))
			return
		}
		if r.Header.Get("X-Grafana-Org-Id") != "7" {
			t.Error("Grafana request omitted organization context")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/datasources/name/Prometheus":
			reads.Add(1)
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodGet && r.URL.Path == "/api/datasources/uid/test-uid":
			reads.Add(1)
			_, _ = w.Write([]byte(`{"id":11,"uid":"test-uid"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/datasources/uid/test-uid":
			w.WriteHeader(http.StatusOK)
		case (r.Method == http.MethodPost && r.URL.Path == "/api/datasources") ||
			(r.Method == http.MethodPut && r.URL.Path == "/api/datasources/uid/test-uid"):
			var body grafana.CreateDatasourceRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error("invalid datasource request JSON")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			writes <- mutation{r.Method, body}
			if reject.Load() {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"message":"echoed synthetic-rotated"}`))
				return
			}
			_, _ = w.Write([]byte(`{"datasource":{"id":11,"uid":"test-uid"}}`))
		default:
			t.Errorf("unexpected Grafana request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	r := &GrafanaDatasourceReconciler{Client: c, GrafanaClient: grafana.NewClient(server.URL, "test-admin", "test-admin-password")}
	key := client.ObjectKeyFromObject(ds)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	refresh := func() {
		t.Helper()
		must(c.Get(ctx, key, ds))
		status, err := json.Marshal(ds.Status)
		must(err)
		if strings.Contains(string(status), "synthetic-") {
			t.Fatal("value found in datasource status")
		}
	}
	reconcile := func() {
		t.Helper()
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
		must(err)
		refresh()
	}
	expectWrite := func(method, username, password string) {
		t.Helper()
		select {
		case m := <-writes:
			if m.method != method || !m.body.BasicAuth || m.body.BasicAuthUser != username ||
				m.body.SecureJSONData["basicAuthPassword"] != password || m.body.SecureJSONData["httpHeaderValue1"] != "synthetic-token" ||
				m.body.SecureJSONData["other"] != "inline-preserved" || m.body.JSONData["basicAuthPassword"] != nil ||
				m.body.JSONData["managed-by"] != "grafana-provisioner" {
				t.Fatalf("unexpected %s datasource payload", m.method)
			}
		default:
			t.Fatal("expected Grafana write")
		}
	}
	expectNoWrite := func() {
		t.Helper()
		if len(writes) != 0 {
			t.Fatal("unexpected Grafana write")
		}
	}

	secretNotReady := func() bool {
		condition := meta.FindStatusCondition(ds.Status.Conditions, "Ready")
		return condition != nil && condition.Reason == "SecretNotReady"
	}

	reconcile()
	if ds.Status.Phase != PhaseFailed || !secretNotReady() || reads.Load() != 0 {
		t.Fatal("missing same-namespace Secret should block Grafana calls")
	}
	expectNoWrite()
	must(c.Create(ctx, secret))
	requests := datasourcesReferencingSecret(ctx, c, secret)
	if len(requests) != 1 || requests[0].NamespacedName != key {
		t.Fatal("Secret event did not map to exactly its same-namespace datasource")
	}
	reconcile()
	expectWrite(http.MethodPost, "synthetic-user", "synthetic-old")
	if ds.Status.Phase != PhaseSynced || ds.Status.LastSyncedHash == "" || ds.Status.GrafanaUID != "test-uid" {
		t.Fatal("creation did not sync")
	}
	oldHash := ds.Status.LastSyncedHash
	previousReads := reads.Load()
	reconcile()
	expectNoWrite()
	if reads.Load() != previousReads {
		t.Fatal("unchanged Secret triggered a Grafana request")
	}

	secret.Data["username"] = []byte("synthetic-new-user")
	secret.Data["password"] = []byte("synthetic-rotated")
	must(c.Update(ctx, secret))
	reject.Store(true)
	_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
	if err == nil || strings.Contains(err.Error(), "synthetic-") {
		t.Fatal("Grafana error was absent or exposed credentials")
	}
	refresh()
	expectWrite(http.MethodPut, "synthetic-new-user", "synthetic-rotated")
	if ds.Status.LastSyncedHash != oldHash {
		t.Fatal("failed update advanced the sync hash")
	}
	reject.Store(false)
	reconcile()
	expectWrite(http.MethodPut, "synthetic-new-user", "synthetic-rotated")
	if ds.Status.Phase != PhaseSynced || ds.Status.LastSyncedHash == oldHash {
		t.Fatal("rotation did not update the sync hash")
	}

	delete(secret.Data, "token")
	must(c.Update(ctx, secret))
	reconcile()
	expectNoWrite()
	if ds.Status.Phase != PhaseFailed || !secretNotReady() {
		t.Fatal("missing key should block a partial update")
	}
	secret.Data["token"] = []byte("synthetic-token")
	must(c.Update(ctx, secret))
	reconcile()
	expectWrite(http.MethodPut, "synthetic-new-user", "synthetic-rotated")

	must(c.Delete(ctx, secret))
	reconcile()
	expectNoWrite()
	must(c.Delete(ctx, ds))
	_, err = r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
	must(err)
	if err := c.Get(ctx, key, ds); !apierrors.IsNotFound(err) {
		t.Fatal("missing Secret blocked datasource finalization")
	}
}
