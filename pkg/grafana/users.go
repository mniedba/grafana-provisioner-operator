package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// User represents a Grafana user
type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Login string `json:"login"`
}

// CreateUserRequest represents a request to create a global user
type CreateUserRequest struct {
	OrgID    int64  `json:"OrgId,omitempty"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Login    string `json:"login"`
	Password string `json:"password"`
}

// CreateUserResponse represents the response from creating a user
type CreateUserResponse struct {
	ID      int64  `json:"id"`
	Message string `json:"message"`
}

// OrgUser represents a user within an organization
type OrgUser struct {
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
	Login  string `json:"login"`
	Role   string `json:"role"`
}

// AddOrgUserRequest represents a request to add a user to an organization
type AddOrgUserRequest struct {
	LoginOrEmail string `json:"loginOrEmail"`
	Role         string `json:"role"`
}

// CreateGlobalUser creates a new global user in Grafana (admin API)
func (c *Client) CreateGlobalUser(ctx context.Context, req CreateUserRequest) (int64, error) {
	body, statusCode, err := c.doRequest(ctx, http.MethodPost, "/api/admin/users", req)
	if err != nil {
		return 0, err
	}
	if statusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to create user (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp CreateUserResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}
	return resp.ID, nil
}

// GetUserByEmail looks up a user by email
func (c *Client) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	body, statusCode, err := c.doRequest(ctx, http.MethodGet, "/api/users/lookup?loginOrEmail="+url.QueryEscape(email), nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user (status %d): %s", statusCode, "Grafana request rejected")
	}

	var user User
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	if !strings.EqualFold(user.Email, email) {
		return nil, fmt.Errorf("lookup resolved a login instead of the requested email")
	}
	return &user, nil
}

// AddUserToOrg adds a user to an organization with the given role
func (c *Client) AddUserToOrg(ctx context.Context, orgID int64, loginOrEmail, role string) error {
	req := AddOrgUserRequest{
		LoginOrEmail: loginOrEmail,
		Role:         role,
	}
	_, statusCode, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/api/orgs/%d/users", orgID), req)
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to add user to org (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// UpdateOrgUserRole updates a user's role within an organization
func (c *Client) UpdateOrgUserRole(ctx context.Context, orgID, userID int64, role string) error {
	_, statusCode, err := c.doRequest(ctx, http.MethodPatch, fmt.Sprintf("/api/orgs/%d/users/%d", orgID, userID), map[string]string{"role": role})
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to update user role (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// RemoveUserFromOrg removes a user from an organization
func (c *Client) RemoveUserFromOrg(ctx context.Context, orgID, userID int64) error {
	_, statusCode, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/api/orgs/%d/users/%d", orgID, userID), nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to remove user from org (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// GetOrgUsers returns all users in an organization
func (c *Client) GetOrgUsers(ctx context.Context, orgID int64) ([]OrgUser, error) {
	body, statusCode, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/api/orgs/%d/users", orgID), nil)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get org users (status %d): %s", statusCode, "Grafana request rejected")
	}

	var users []OrgUser
	if err := json.Unmarshal(body, &users); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return users, nil
}

// SetUserGrafanaAdmin sets or clears a user's Grafana server administrator
// privilege (admin API). This is a separate call from user creation, which does
// not accept the flag.
func (c *Client) SetUserGrafanaAdmin(ctx context.Context, userID int64, isAdmin bool) error {
	_, statusCode, err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/api/admin/users/%d/permissions", userID), map[string]bool{"isGrafanaAdmin": isAdmin})
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to set grafana admin permission (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteGlobalUser deletes a user globally from Grafana (admin API)
func (c *Client) DeleteGlobalUser(ctx context.Context, userID int64) error {
	_, statusCode, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", userID), nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete user (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}
