package grafana

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRedirectNeverForwardsAuthenticatedRequest(t *testing.T) {
	reached := false
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	defer dest.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, dest.URL, http.StatusFound) }))
	defer source.Close()
	_, code, err := NewClient(source.URL, "admin", "secret").doRequest(context.Background(), http.MethodGet, "/", nil)
	if err != nil || code != 302 || reached {
		t.Fatalf("redirect followed or wrong result: %d %v", code, err)
	}
}
func TestResponseLimitAndErrorRedaction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/large" {
			_, _ = io.CopyN(w, strings.NewReader(strings.Repeat("x", maxResponseBytes+1)), maxResponseBytes+1)
			return
		}
		w.WriteHeader(500)
		_, _ = w.Write([]byte("secret-returned-by-upstream"))
	}))
	defer server.Close()
	c := NewClient(server.URL, "admin", "password")
	if _, _, err := c.doRequest(context.Background(), http.MethodGet, "/large", nil); err == nil {
		t.Fatal("oversized response accepted")
	}
	if err := c.DeleteGlobalUser(context.Background(), 1); err == nil || strings.Contains(err.Error(), "secret-returned") {
		t.Fatalf("error leaked body: %v", err)
	}
}
func TestLookupEncodesEmailAndDeletionIsIdempotent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(404)
			return
		}
		if got := r.URL.Query().Get("loginOrEmail"); got != "a+b&c@example.invalid" {
			t.Errorf("email changed: %q", got)
		}
		_, _ = w.Write([]byte(`{"id":9,"email":"a+b&c@example.invalid"}`))
	}))
	defer server.Close()
	c := NewClient(server.URL, "admin", "secret")
	if _, err := c.GetUserByEmail(context.Background(), "a+b&c@example.invalid"); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteGlobalUser(context.Background(), 9); err != nil {
		t.Fatal(err)
	}
}
func TestTLSVerificationAndURLValidation(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	if _, _, err := NewClient(server.URL, "admin", "secret").doRequest(context.Background(), http.MethodGet, "/", nil); err == nil {
		t.Fatal("untrusted certificate accepted")
	}
	for _, raw := range []string{"file:///etc/passwd", "http://user:pass@host", "http://host?secret=x", "http://host#fragment"} {
		if ValidateURL(raw) == nil {
			t.Fatalf("invalid URL accepted: %s", raw)
		}
	}
	for _, raw := range []string{"http://grafana:3000", "https://grafana.example/grafana"} {
		if err := ValidateURL(raw); err != nil {
			t.Fatal(err)
		}
	}
}
func TestFolderCascadeGuard(t *testing.T) {
	deletes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deletes++
			return
		}
		if r.URL.Path == "/api/folders/folder" {
			_, _ = w.Write([]byte(`{"uid":"folder","title":"Folder"}`))
			return
		}
		if r.URL.Path == "/api/folders/folder/counts" {
			_, _ = w.Write([]byte(`{"folder":1,"dashboard":0,"alert_rule":0,"library_panel":0}`))
			return
		}
		if r.URL.Path == "/api/search" {
			_, _ = w.Write([]byte(`[{"uid":"unmanaged","title":"Unmanaged","folderUid":"folder"}]`))
			return
		}
		w.WriteHeader(500)
	}))
	defer server.Close()
	c := NewClient(server.URL, "admin", "secret")
	if err := c.RequireEmptyFolder(context.Background(), 1, "folder"); err == nil {
		t.Fatal("nonempty folder accepted")
	}
	if deletes != 0 {
		t.Fatal("guard deleted a resource")
	}
}

func TestFolderCascadeCountsFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		allowed    bool
	}{
		{"empty", `{"folder":0,"dashboard":0,"alert_rule":0,"library_panel":0}`, true},
		{"library panel", `{"library_panel":1}`, false},
		{"future kind", `{"plugin_resource":1}`, false},
		{"missing counts", `{}`, false},
		{"null", `null`, false},
		{"negative", `{"folder":-1}`, false},
		{"bad type", `{"folder":"0"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/folders/folder" {
					_, _ = w.Write([]byte(`{"uid":"folder"}`))
					return
				}
				if r.URL.Path == "/api/folders/folder/counts" {
					_, _ = w.Write([]byte(tc.body))
					return
				}
				t.Errorf("unexpected request: %s", r.URL.Path)
				w.WriteHeader(500)
			}))
			defer server.Close()
			err := NewClient(server.URL, "admin", "secret").RequireEmptyFolder(context.Background(), 1, "folder")
			if (err == nil) != tc.allowed {
				t.Fatalf("allowed=%v, error=%v", tc.allowed, err)
			}
		})
	}
}
