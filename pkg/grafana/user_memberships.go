package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// ValidateUserCreationSettings checks the documented bootstrap assumptions
// without exposing the admin settings response (which may contain secrets).
func (c *Client) ValidateUserCreationSettings(ctx context.Context, desiredRole string) error {
	body, code, err := c.doRequest(ctx, http.MethodGet, "/api/admin/settings", nil)
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("cannot verify user creation settings (status %d)", code)
	}
	var settings struct {
		Users struct {
			AutoAssign json.RawMessage `json:"auto_assign_org"`
			Role       string          `json:"auto_assign_org_role"`
		} `json:"users"`
	}
	if err := json.Unmarshal(body, &settings); err != nil {
		return fmt.Errorf("cannot decode user creation settings")
	}
	var enabled bool
	var text string
	if err := json.Unmarshal(settings.Users.AutoAssign, &text); err == nil {
		enabled = text == "true"
	} else {
		_ = json.Unmarshal(settings.Users.AutoAssign, &enabled)
	}
	if !enabled {
		return fmt.Errorf("user creation requires Grafana users.auto_assign_org=true for predictable organization bootstrap")
	}
	ranks := map[string]int{"None": 0, "Viewer": 1, "Editor": 2, "Admin": 3}
	configured, known := ranks[settings.Users.Role]
	desired, valid := ranks[desiredRole]
	if !known || !valid || configured > desired {
		return fmt.Errorf("Grafana bootstrap organization role is unknown or exceeds the declared role; refusing user creation")
	}
	return nil
}

type UserOrganization struct {
	OrgID int64  `json:"orgId"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

func (c *Client) GetUserOrganizations(ctx context.Context, userID int64) ([]UserOrganization, error) {
	body, code, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/api/users/%d/orgs", userID), nil)
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("list user organizations failed (status %d)", code)
	}
	var result []UserOrganization
	if err = json.Unmarshal(body, &result); err != nil || result == nil {
		return nil, fmt.Errorf("invalid user organization list")
	}
	seen := map[int64]bool{}
	for _, org := range result {
		if org.OrgID <= 0 || seen[org.OrgID] {
			return nil, fmt.Errorf("ambiguous user organization list")
		}
		seen[org.OrgID] = true
	}
	return result, nil
}
