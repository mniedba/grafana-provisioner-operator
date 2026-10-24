package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Folder represents a Grafana folder
type Folder struct {
	ID        int64  `json:"id"`
	UID       string `json:"uid"`
	Title     string `json:"title"`
	ParentUID string `json:"parentUid,omitempty"`
}

// CreateFolderRequest represents a request to create a folder
type CreateFolderRequest struct {
	Title string `json:"title"`
	UID   string `json:"uid,omitempty"`
}

// CreateFolder creates a new folder in an organization. When uid is non-empty,
// Grafana is asked to assign that UID, which the operator uses as an ownership
// marker so it can recognize folders it created.
func (c *Client) CreateFolder(ctx context.Context, orgID int64, title, uid string) (*Folder, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPost, "/api/folders", orgID, CreateFolderRequest{Title: title, UID: uid})
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to create folder (status %d): %s", statusCode, "Grafana request rejected")
	}

	var folder Folder
	if err := json.Unmarshal(body, &folder); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &folder, nil
}

// GetFolderByUID retrieves a folder by UID
func (c *Client) GetFolderByUID(ctx context.Context, orgID int64, uid string) (*Folder, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/folders/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get folder (status %d): %s", statusCode, "Grafana request rejected")
	}

	var folder Folder
	if err := json.Unmarshal(body, &folder); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &folder, nil
}

// GetFolders returns all folders in an organization
func (c *Client) GetFolders(ctx context.Context, orgID int64) ([]Folder, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/folders?limit=1000", orgID, nil)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to list folders (status %d): %s", statusCode, "Grafana request rejected")
	}

	var folders []Folder
	if err := json.Unmarshal(body, &folders); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return folders, nil
}

// GetFolderByTitle finds an organization-wide unique title, including nested folders.
func (c *Client) GetFolderByTitle(ctx context.Context, orgID int64, title string) (*Folder, error) {
	return c.ResolveFolder(ctx, orgID, title, nil, "")
}

// ResolveFolder resolves readable ancestry without moving an existing folder.
// An omitted parent path requires an organization-wide unique title; an explicit
// empty path selects the root.
func (c *Client) ResolveFolder(ctx context.Context, orgID int64, title string, parentPath []string, uid string) (*Folder, error) {
	var parentUID string
	if parentPath != nil || uid == "" {
		hits, err := c.Search(ctx, orgID, "dash-folder")
		if err != nil {
			return nil, err
		}
		find := func(name, parent string, scoped bool) (*Folder, error) {
			var match *Folder
			for _, hit := range hits {
				if hit.Title != name {
					continue
				}
				f, err := c.GetFolderByUID(ctx, orgID, hit.UID)
				if err != nil {
					return nil, err
				}
				if f == nil || f.ID <= 0 || f.UID != hit.UID || f.Title != name {
					return nil, fmt.Errorf("folder discovery changed; retry before adoption")
				}
				if scoped && f.ParentUID != parent {
					continue
				}
				if match != nil {
					return nil, fmt.Errorf("multiple folders match title; specify parentPath with readable ancestor titles")
				}
				match = f
			}
			return match, nil
		}
		seenParents := map[string]bool{}
		for _, name := range parentPath {
			if name == "" {
				return nil, fmt.Errorf("parentPath titles must not be empty")
			}
			parent, err := find(name, parentUID, true)
			if err != nil {
				return nil, err
			}
			if parent == nil {
				return nil, fmt.Errorf("parentPath does not resolve to an existing folder")
			}
			if seenParents[parent.UID] {
				return nil, fmt.Errorf("folder ancestry contains a cycle")
			}
			seenParents[parent.UID] = true
			parentUID = parent.UID
		}
		if uid == "" {
			return find(title, parentUID, parentPath != nil)
		}
	}
	folder, err := c.GetFolderByUID(ctx, orgID, uid)
	if err != nil || folder == nil {
		return folder, err
	}
	if folder.ID <= 0 || folder.UID != uid || folder.Title != title {
		return nil, fmt.Errorf("explicit folder UID does not match declared title")
	}
	if parentPath != nil && folder.ParentUID != parentUID {
		return nil, fmt.Errorf("explicit folder UID does not match parentPath")
	}
	return folder, nil
}

// UpdateFolder updates an existing folder
func (c *Client) UpdateFolder(ctx context.Context, orgID int64, uid, title string) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPut, "/api/folders/"+url.PathEscape(uid), orgID, map[string]string{"title": title})
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to update folder (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// Folder permission levels as defined by the Grafana API.
const (
	FolderPermissionView  = 1
	FolderPermissionEdit  = 2
	FolderPermissionAdmin = 4
)

// FolderPermissionItem is a single entry in a folder's access-control list.
// Exactly one of Role, TeamID, or UserID identifies the grantee; Permission is
// one of the FolderPermission* levels.
type FolderPermissionItem struct {
	Role       string `json:"role,omitempty"`
	TeamID     int64  `json:"teamId,omitempty"`
	UserID     int64  `json:"userId,omitempty"`
	Permission int    `json:"permission"`
}

// DefaultFolderPermissions returns the access-control list Grafana assigns to a
// newly created folder: the Viewer role may view it and the Editor role may edit
// it. Posting an empty list does not bring these back — it clears the folder for
// everyone but organization admins — so restoring the defaults means writing
// these entries explicitly.
func DefaultFolderPermissions() []FolderPermissionItem {
	return []FolderPermissionItem{
		{Role: "Viewer", Permission: FolderPermissionView},
		{Role: "Editor", Permission: FolderPermissionEdit},
	}
}

// SetFolderPermissions replaces a folder's permission list with the given items.
// Passing an explicit list overrides the folder's default inherited role
// permissions. Note that an empty list is destructive rather than a no-op: it
// removes every entry, leaving the folder visible to organization admins only.
// Use DefaultFolderPermissions to put Grafana's defaults back.
func (c *Client) SetFolderPermissions(ctx context.Context, orgID int64, uid string, items []FolderPermissionItem) error {
	if items == nil {
		items = []FolderPermissionItem{}
	}
	payload := map[string][]FolderPermissionItem{"items": items}
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPost, "/api/folders/"+url.PathEscape(uid)+"/permissions", orgID, payload)
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to set folder permissions (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteFolder deletes a folder by UID
func (c *Client) DeleteFolder(ctx context.Context, orgID int64, uid string, allowCascade bool) error {
	path := "/api/folders/" + url.PathEscape(uid)
	if allowCascade {
		path += "?forceDeleteRules=true"
	}
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, path, orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete folder (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}
