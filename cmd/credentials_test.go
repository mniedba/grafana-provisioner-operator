package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestCredentialsReloadAndFailClosed(t *testing.T) {
	var received []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok {
			t.Error("missing authentication")
		}
		received = append(received, user+":"+pass)
		if pass == "rejected" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(`{"id":7,"name":"test"}`))
	}))
	defer server.Close()
	for _, key := range []string{"GRAFANA_ADMIN_USER", "GRAFANA_ADMIN_PASS", "GRAFANA_CREDENTIALS_USERNAME_KEY", "GRAFANA_CREDENTIALS_PASSWORD_KEY"} {
		t.Setenv(key, "")
	}
	t.Setenv("GRAFANA_URL", server.URL)
	t.Setenv("GRAFANA_CREDENTIALS_SECRET", "credentials")
	t.Setenv("GRAFANA_CREDENTIALS_NAMESPACE", "test")
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "credentials", Namespace: "test"}, Data: map[string][]byte{"username": []byte("first"), "password": []byte("old")}}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(secret).Build()
	g, err := buildGrafanaClient(c)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = g.GetOrganizationByID(ctx, 7); err != nil {
		t.Fatal(err)
	}
	secret.Data = map[string][]byte{"username": []byte("second"), "password": []byte("new")}
	if err = c.Update(ctx, secret); err != nil {
		t.Fatal(err)
	}
	if _, err = g.GetOrganizationByID(ctx, 7); err != nil {
		t.Fatal(err)
	}
	secret.Data["password"] = []byte("rejected")
	if err = c.Update(ctx, secret); err != nil {
		t.Fatal(err)
	}
	if _, err = g.GetOrganizationByID(ctx, 7); err == nil {
		t.Fatal("401 was not reported")
	}
	secret.Data["password"] = nil
	if err = c.Update(ctx, secret); err != nil {
		t.Fatal(err)
	}
	if _, err = g.GetOrganizationByID(ctx, 7); err == nil || strings.Contains(err.Error(), "rejected") {
		t.Fatalf("incomplete secret error: %v", err)
	}
	if err = c.Delete(ctx, secret); err != nil {
		t.Fatal(err)
	}
	if _, err = g.GetOrganizationByID(ctx, 7); err == nil {
		t.Fatal("deleted secret reused old credentials")
	}
	if len(received) != 3 || received[0] != "first:old" || received[1] != "second:new" || received[2] != "second:rejected" {
		t.Fatalf("unexpected requests: %d", len(received))
	}
}
