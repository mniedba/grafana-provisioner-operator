package grafana

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateOrganization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/orgs" {
			t.Errorf("expected /api/orgs, got %s", r.URL.Path)
		}

		// Verify basic auth
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "admin" {
			t.Errorf("expected basic auth admin:admin, got %s:%s", user, pass)
		}

		var req CreateOrganizationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.Name != "TestOrg" {
			t.Errorf("expected org name TestOrg, got %s", req.Name)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(CreateOrganizationResponse{OrgID: 42, Message: "Organization created"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	id, err := client.CreateOrganization(context.Background(), "TestOrg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 42 {
		t.Errorf("expected org ID 42, got %d", id)
	}
}

func TestGetOrganizationByName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/orgs/name/TestOrg" {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(Organization{ID: 1, Name: "TestOrg"})
			return
		}
		if r.URL.Path == "/api/orgs/name/Missing" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		t.Errorf("unexpected path: %s", r.URL.Path)
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")

	// Found
	org, err := client.GetOrganizationByName(context.Background(), "TestOrg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if org == nil || org.ID != 1 {
		t.Errorf("expected org with ID 1, got %v", org)
	}

	// Not found
	org, err = client.GetOrganizationByName(context.Background(), "Missing")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if org != nil {
		t.Errorf("expected nil org, got %v", org)
	}
}

func TestDeleteOrganization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/api/orgs/5" {
			t.Errorf("expected /api/orgs/5, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Organization deleted"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	err := client.DeleteOrganization(context.Background(), 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateDatasource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/datasources" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		// Verify org header
		orgHeader := r.Header.Get("X-Grafana-Org-Id")
		if orgHeader != "2" {
			t.Errorf("expected X-Grafana-Org-Id 2, got %s", orgHeader)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(CreateDatasourceResponse{
			Datasource: Datasource{ID: 10, UID: "ds-uid-1", Name: "Prometheus"},
			ID:         10,
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	ds, err := client.CreateDatasource(context.Background(), 2, CreateDatasourceRequest{
		Name:   "Prometheus",
		Type:   "prometheus",
		URL:    "http://prometheus:9090",
		Access: "proxy",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ds.ID != 10 || ds.UID != "ds-uid-1" {
		t.Errorf("unexpected datasource: %+v", ds)
	}
}

func TestOrgScopedRequestRejectsInvalidOrgID(t *testing.T) {
	// The server must never be reached: an invalid orgID has to fail before any
	// request goes out, so Grafana can't silently act on the admin's default org.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("server should not be called for an invalid orgID; got %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	for _, orgID := range []int64{0, -1} {
		if _, err := client.GetContactPoints(context.Background(), orgID); err == nil {
			t.Errorf("expected error for orgID %d, got nil", orgID)
		}
	}
}

func TestSetUserGrafanaAdmin(t *testing.T) {
	var gotPath, gotMethod string
	var gotBody map[string]bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	if err := client.SetUserGrafanaAdmin(context.Background(), 7, true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("expected PUT, got %s", gotMethod)
	}
	if gotPath != "/api/admin/users/7/permissions" {
		t.Errorf("unexpected path: %s", gotPath)
	}
	if !gotBody["isGrafanaAdmin"] {
		t.Errorf("expected isGrafanaAdmin true in body, got %+v", gotBody)
	}
}

func TestCreateFolder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Folder{ID: 3, UID: "folder-uid", Title: "Services"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	folder, err := client.CreateFolder(context.Background(), 1, "Services", "gp-test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if folder.UID != "folder-uid" || folder.Title != "Services" {
		t.Errorf("unexpected folder: %+v", folder)
	}
}

func TestCreateContactPoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(ContactPoint{UID: "cp-uid", Name: "slack", Type: "slack"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "admin", "admin")
	uid, err := client.CreateContactPoint(context.Background(), 1, ContactPoint{
		Name: "slack",
		Type: "slack",
		Settings: map[string]interface{}{
			"url": "https://hooks.slack.com/test",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if uid != "cp-uid" {
		t.Errorf("expected uid cp-uid, got %s", uid)
	}
}

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(404) {
		t.Error("expected 404 to be not found")
	}
	if IsNotFound(200) {
		t.Error("expected 200 to not be not found")
	}
}

func TestIsTransientError(t *testing.T) {
	if !IsTransientError(500) {
		t.Error("expected 500 to be transient")
	}
	if !IsTransientError(503) {
		t.Error("expected 503 to be transient")
	}
	if IsTransientError(400) {
		t.Error("expected 400 to not be transient")
	}
}
