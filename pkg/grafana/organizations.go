package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Organization represents a Grafana organization
type Organization struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CreateOrganizationRequest represents a request to create an organization
type CreateOrganizationRequest struct {
	Name string `json:"name"`
}

// CreateOrganizationResponse represents the response from creating an organization
type CreateOrganizationResponse struct {
	OrgID   int64  `json:"orgId"`
	Message string `json:"message"`
}

// CreateOrganization creates a new organization in Grafana
func (c *Client) CreateOrganization(ctx context.Context, name string) (int64, error) {
	body, statusCode, err := c.doRequest(ctx, http.MethodPost, "/api/orgs", CreateOrganizationRequest{Name: name})
	if err != nil {
		return 0, err
	}
	if statusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to create organization (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp CreateOrganizationResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}
	return resp.OrgID, nil
}

// GetOrganizationByName retrieves an organization by name
func (c *Client) GetOrganizationByName(ctx context.Context, name string) (*Organization, error) {
	body, statusCode, err := c.doRequest(ctx, http.MethodGet, "/api/orgs/name/"+url.PathEscape(name), nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get organization (status %d): %s", statusCode, "Grafana request rejected")
	}

	var org Organization
	if err := json.Unmarshal(body, &org); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &org, nil
}

// GetOrganizationByID retrieves an organization by ID
func (c *Client) GetOrganizationByID(ctx context.Context, id int64) (*Organization, error) {
	body, statusCode, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/api/orgs/%d", id), nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get organization (status %d): %s", statusCode, "Grafana request rejected")
	}

	var org Organization
	if err := json.Unmarshal(body, &org); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &org, nil
}

// UpdateOrganization updates an existing organization
func (c *Client) UpdateOrganization(ctx context.Context, id int64, name string) error {
	_, statusCode, err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/api/orgs/%d", id), map[string]string{"name": name})
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to update organization (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteOrganization deletes an organization by ID
func (c *Client) DeleteOrganization(ctx context.Context, id int64) error {
	_, statusCode, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/api/orgs/%d", id), nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete organization (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}
