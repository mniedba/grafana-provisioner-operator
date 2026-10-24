package grafana

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetDatasourceByUID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/datasources/uid/ds-uid-1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Grafana-Org-Id"); got != "2" {
			t.Errorf("expected X-Grafana-Org-Id 2, got %s", got)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Datasource{ID: 10, UID: "ds-uid-1", Name: "Prometheus"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	ds, err := client.GetDatasourceByUID(context.Background(), 2, "ds-uid-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ds == nil || ds.UID != "ds-uid-1" {
		t.Errorf("unexpected datasource: %+v", ds)
	}
}

func TestUpdateDatasourceByUID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/datasources/uid/ds-uid-1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	if err := client.UpdateDatasourceByUID(context.Background(), 2, "ds-uid-1", CreateDatasourceRequest{Name: "Prometheus", Type: "prometheus", Access: "proxy"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteDatasourceByUID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/datasources/uid/ds-uid-1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	if err := client.DeleteDatasourceByUID(context.Background(), 2, "ds-uid-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestCreateAlertRuleDisablesProvenance verifies the operator sends the
// X-Disable-Provenance header so provisioned alert rules stay editable.
func TestCreateAlertRuleDisablesProvenance(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/provisioning/alert-rules" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Disable-Provenance"); got != "true" {
			t.Errorf("expected X-Disable-Provenance true, got %q", got)
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(AlertRule{UID: "rule-uid-1", Title: "HighCPU"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	uid, err := client.CreateAlertRule(context.Background(), 1, AlertRule{Title: "HighCPU", RuleGroup: "g", FolderUID: "f", Condition: "A"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if uid != "rule-uid-1" {
		t.Errorf("expected uid rule-uid-1, got %s", uid)
	}
}
