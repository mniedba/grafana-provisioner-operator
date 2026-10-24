package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type SearchHit struct {
	UID       string `json:"uid"`
	Title     string `json:"title"`
	FolderUID string `json:"folderUid"`
	Type      string `json:"type"`
}

// Search requests pages and rejects repeated/truncated responses instead of guessing an adoption target.
func (c *Client) Search(ctx context.Context, orgID int64, kind string) ([]SearchHit, error) {
	var all []SearchHit
	seen := map[string]bool{}
	for page := 1; page <= 100; page++ {
		body, code, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, fmt.Sprintf("/api/search?type=%s&limit=1000&page=%d", url.QueryEscape(kind), page), orgID, nil)
		if err != nil {
			return nil, err
		}
		if code != http.StatusOK {
			return nil, fmt.Errorf("Grafana search failed (status %d)", code)
		}
		var hits []SearchHit
		if err = json.Unmarshal(body, &hits); err != nil {
			return nil, fmt.Errorf("invalid Grafana search response")
		}
		for _, h := range hits {
			if h.UID == "" || seen[h.UID] {
				return nil, fmt.Errorf("ambiguous Grafana search pagination")
			}
			seen[h.UID] = true
			all = append(all, h)
		}
		if len(hits) < 1000 {
			return all, nil
		}
	}
	return nil, fmt.Errorf("Grafana search exceeds discovery limit")
}
func (c *Client) FindDashboard(ctx context.Context, orgID int64, title, folderUID string) (string, error) {
	hits, err := c.Search(ctx, orgID, "dash-db")
	if err != nil {
		return "", err
	}
	uid := ""
	for _, h := range hits {
		if h.Title == title && h.FolderUID == folderUID {
			if uid != "" {
				return "", fmt.Errorf("multiple dashboards match title and folder")
			}
			uid = h.UID
		}
	}
	return uid, nil
}
func (c *Client) GetAlertRules(ctx context.Context, orgID int64) ([]AlertRule, error) {
	body, code, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/v1/provisioning/alert-rules", orgID, nil)
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("list alert rules failed (status %d)", code)
	}
	var out []AlertRule
	if err = json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("invalid alert rule list")
	}
	return out, nil
}
func (c *Client) FindAlertRule(ctx context.Context, orgID int64, title, folderUID, group string) (string, error) {
	rules, err := c.GetAlertRules(ctx, orgID)
	if err != nil {
		return "", err
	}
	uid := ""
	for _, r := range rules {
		if r.Title == title && r.FolderUID == folderUID && r.RuleGroup == group {
			if uid != "" {
				return "", fmt.Errorf("multiple alert rules match identity")
			}
			uid = r.UID
		}
	}
	return uid, nil
}

// RequireEmptyFolder deliberately blocks all remaining descendants, including
// managed children still terminating. A later reconcile proceeds after cleanup.
func (c *Client) RequireEmptyFolder(ctx context.Context, orgID int64, uid string) error {
	folder, err := c.GetFolderByUID(ctx, orgID, uid)
	if err != nil {
		return err
	}
	if folder == nil {
		return nil
	}
	body, code, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/folders/"+url.PathEscape(uid)+"/counts", orgID, nil)
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("cannot count folder descendants (status %d)", code)
	}
	var counts map[string]int64
	if err = json.Unmarshal(body, &counts); err != nil || len(counts) == 0 {
		return fmt.Errorf("invalid folder descendant counts")
	}
	for _, count := range counts {
		if count != 0 {
			return fmt.Errorf("folder has descendants; explicit cascade approval required")
		}
	}
	return nil
}

// RequireEmptyOrganization also counts memberships and built-in contact points.
// Unknown/unsupported discovery responses fail closed rather than authorize a cascade.
func (c *Client) RequireEmptyOrganization(ctx context.Context, orgID int64) error {
	org, err := c.GetOrganizationByID(ctx, orgID)
	if err != nil {
		return err
	}
	if org == nil {
		return nil
	}
	for _, kind := range []string{"dash-db", "dash-folder"} {
		hits, err := c.Search(ctx, orgID, kind)
		if err != nil {
			return err
		}
		if len(hits) > 0 {
			return fmt.Errorf("organization contains dashboards/folders; refusing cascade deletion")
		}
	}
	for _, path := range []string{"/api/datasources", "/api/v1/provisioning/alert-rules", "/api/v1/provisioning/contact-points"} {
		body, code, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, path, orgID, nil)
		if err != nil {
			return err
		}
		if code != http.StatusOK {
			return fmt.Errorf("cannot verify organization is empty (status %d)", code)
		}
		var items []json.RawMessage
		if err = json.Unmarshal(body, &items); err != nil {
			return fmt.Errorf("invalid descendant list")
		}
		if len(items) > 0 {
			return fmt.Errorf("organization contains managed or unmanaged resources; refusing cascade deletion")
		}
	}
	users, err := c.GetOrgUsers(ctx, orgID)
	if err != nil {
		return err
	}
	if len(users) > 0 {
		return fmt.Errorf("organization has memberships (including bootstrap memberships); explicit cascade approval required")
	}
	body, code, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/teams/search?perpage=1&page=1", orgID, nil)
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("cannot enumerate teams (status %d)", code)
	}
	var teams struct {
		TotalCount int               `json:"totalCount"`
		Teams      []json.RawMessage `json:"teams"`
	}
	if err = json.Unmarshal(body, &teams); err != nil {
		return fmt.Errorf("invalid team list")
	}
	if teams.TotalCount > 0 || len(teams.Teams) > 0 {
		return fmt.Errorf("organization contains teams; refusing cascade deletion")
	}
	return fmt.Errorf("organization-wide deletion requires explicit cascade approval; plugin and other organization resources cannot be exhaustively discovered")
}
