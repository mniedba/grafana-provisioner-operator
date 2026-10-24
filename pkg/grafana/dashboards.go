package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Dashboard represents a Grafana dashboard
type Dashboard struct {
	ID    int64                  `json:"id"`
	UID   string                 `json:"uid"`
	Title string                 `json:"title"`
	URL   string                 `json:"url"`
	Model map[string]interface{} `json:"model,omitempty"`
}

// DashboardGetResponse represents the response from getting a dashboard
type DashboardGetResponse struct {
	Dashboard map[string]interface{} `json:"dashboard"`
	Meta      DashboardMeta          `json:"meta"`
}

// DashboardMeta contains dashboard metadata
type DashboardMeta struct {
	FolderID  int64  `json:"folderId"`
	FolderUID string `json:"folderUid"`
	Slug      string `json:"slug"`
	URL       string `json:"url"`
}

// CreateDashboardRequest represents a request to create/update a dashboard
type CreateDashboardRequest struct {
	Dashboard map[string]interface{} `json:"dashboard"`
	FolderUID string                 `json:"folderUid,omitempty"`
	Overwrite bool                   `json:"overwrite"`
	Message   string                 `json:"message,omitempty"`
}

// CreateDashboardResponse represents the response from creating a dashboard
type CreateDashboardResponse struct {
	ID      int64  `json:"id"`
	UID     string `json:"uid"`
	URL     string `json:"url"`
	Status  string `json:"status"`
	Version int    `json:"version"`
	Slug    string `json:"slug"`
}

// CreateDashboard creates or updates a dashboard in an organization
func (c *Client) CreateDashboard(ctx context.Context, orgID int64, req CreateDashboardRequest) (*CreateDashboardResponse, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPost, "/api/dashboards/db", orgID, req)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to create dashboard (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp CreateDashboardResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &resp, nil
}

// GetDashboardByUID retrieves a dashboard by UID
func (c *Client) GetDashboardByUID(ctx context.Context, orgID int64, uid string) (*DashboardGetResponse, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/dashboards/uid/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get dashboard (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp DashboardGetResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &resp, nil
}

// DeleteDashboardByUID deletes a dashboard by UID
func (c *Client) DeleteDashboardByUID(ctx context.Context, orgID int64, uid string) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, "/api/dashboards/uid/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete dashboard (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}
