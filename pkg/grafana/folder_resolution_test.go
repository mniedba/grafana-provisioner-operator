package grafana

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestResolveFolderNameAndParentPath(t *testing.T) {
	folders := map[int64][]Folder{
		2: {{ID: 1, UID: "platform", Title: "Platform"}, {ID: 2, UID: "other", Title: "Other"}, {ID: 3, UID: "service-a", Title: "Services", ParentUID: "platform"}, {ID: 4, UID: "service-b", Title: "Services", ParentUID: "other"}, {ID: 5, UID: "unique", Title: "Unique nested", ParentUID: "platform"}, {ID: 6, UID: "root", Title: "Root"}, {ID: 7, UID: "leaf", Title: "Leaf", ParentUID: "service-a"}, {ID: 9, UID: "root-services", Title: "Services"}},
		3: {{ID: 8, UID: "foreign", Title: "Services"}},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("discovery mutated Grafana: %s %s", r.Method, r.URL)
			w.WriteHeader(500)
			return
		}
		orgID, _ := strconv.ParseInt(r.Header.Get("X-Grafana-Org-Id"), 10, 64)
		candidates := folders[orgID]
		if r.URL.Path == "/api/search" {
			if r.URL.Query().Get("type") != "dash-folder" {
				t.Errorf("incorrect search kind: %s", r.URL)
			}
			hits := []SearchHit{}
			for _, f := range candidates {
				hits = append(hits, SearchHit{UID: f.UID, Title: f.Title, FolderUID: f.ParentUID, Type: "dash-folder"})
			}
			_ = json.NewEncoder(w).Encode(hits)
			return
		}
		for _, f := range candidates {
			if r.URL.Path == "/api/folders/"+f.UID {
				_ = json.NewEncoder(w).Encode(f)
				return
			}
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	c := NewClient(server.URL, "admin", "synthetic")
	for _, tc := range []struct {
		name, title string
		orgID       int64
		path        []string
		uid, want   string
		wantErr     bool
	}{
		{name: "unique root by name", title: "Root", orgID: 2, want: "root"},
		{name: "unique nested by name", title: "Unique nested", orgID: 2, want: "unique"},
		{name: "duplicate name refuses guess", title: "Services", orgID: 2, wantErr: true},
		{name: "explicit empty path selects root", title: "Services", orgID: 2, path: []string{}, want: "root-services"},
		{name: "parent display name selects child", title: "Services", orgID: 2, path: []string{"Platform"}, want: "service-a"},
		{name: "full parent ancestry selects child", title: "Leaf", orgID: 2, path: []string{"Platform", "Services"}, want: "leaf"},
		{name: "other organization isolated", title: "Services", orgID: 3, want: "foreign"},
		{name: "optional UID selects duplicate", title: "Services", orgID: 2, uid: "service-b", want: "service-b"},
		{name: "UID nested conflicts explicit root", title: "Services", orgID: 2, uid: "service-b", path: []string{}, wantErr: true},
		{name: "UID title mismatch", title: "Root", orgID: 2, uid: "service-b", wantErr: true},
		{name: "UID path mismatch", title: "Services", orgID: 2, uid: "service-b", path: []string{"Platform"}, wantErr: true},
		{name: "missing root name", title: "Absent", orgID: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := c.ResolveFolder(context.Background(), tc.orgID, tc.title, tc.path, tc.uid)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ambiguous/mismatched lookup accepted: %+v", f)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if f != nil {
					t.Fatalf("absent target resolved: %+v", f)
				}
				return
			}
			if f == nil || f.UID != tc.want {
				t.Fatalf("resolved %+v, want %q", f, tc.want)
			}
		})
	}
}

func TestResolveFolderRejectsChangedSearchIdentity(t *testing.T) {
	for _, change := range []string{"uid", "title"} {
		t.Run(change, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Fatalf("unexpected mutation: %s", r.Method)
				}
				if r.URL.Path == "/api/search" {
					_, _ = w.Write([]byte(`[{"uid":"candidate","title":"Services","type":"dash-folder"}]`))
					return
				}
				if strings.HasPrefix(r.URL.Path, "/api/folders/") {
					f := Folder{ID: 1, UID: "candidate", Title: "Services"}
					if change == "uid" {
						f.UID = "replacement"
					} else {
						f.Title = "Renamed"
					}
					_ = json.NewEncoder(w).Encode(f)
					return
				}
				http.NotFound(w, r)
			}))
			defer server.Close()
			f, err := NewClient(server.URL, "admin", "synthetic").ResolveFolder(context.Background(), 2, "Services", nil, "")
			if err == nil {
				t.Fatalf("changed %s between discovery and GET accepted: %+v", change, f)
			}
		})
	}
}
