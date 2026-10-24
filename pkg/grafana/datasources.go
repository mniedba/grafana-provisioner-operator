package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Datasource represents a Grafana datasource
type Datasource struct {
	ID        int64                  `json:"id"`
	UID       string                 `json:"uid"`
	OrgID     int64                  `json:"orgId"`
	Name      string                 `json:"name"`
	Type      string                 `json:"type"`
	URL       string                 `json:"url"`
	Access    string                 `json:"access"`
	IsDefault bool                   `json:"isDefault"`
	BasicAuth bool                   `json:"basicAuth"`
	Database  string                 `json:"database,omitempty"`
	JSONData  map[string]interface{} `json:"jsonData,omitempty"`
}

// CreateDatasourceRequest represents a request to create a datasource
type CreateDatasourceRequest struct {
	UID            string                 `json:"uid,omitempty"`
	Name           string                 `json:"name"`
	Type           string                 `json:"type"`
	URL            string                 `json:"url,omitempty"`
	Access         string                 `json:"access"`
	IsDefault      bool                   `json:"isDefault"`
	BasicAuth      bool                   `json:"basicAuth"`
	BasicAuthUser  string                 `json:"basicAuthUser,omitempty"`
	Database       string                 `json:"database,omitempty"`
	JSONData       map[string]interface{} `json:"jsonData,omitempty"`
	SecureJSONData map[string]interface{} `json:"secureJsonData,omitempty"`
}

// CreateDatasourceResponse represents the response from creating a datasource
type CreateDatasourceResponse struct {
	Datasource Datasource `json:"datasource"`
	ID         int64      `json:"id"`
	Message    string     `json:"message"`
	Name       string     `json:"name"`
}

// CreateDatasource creates a new datasource in an organization
func (c *Client) CreateDatasource(ctx context.Context, orgID int64, req CreateDatasourceRequest) (*Datasource, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPost, "/api/datasources", orgID, req)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to create datasource (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp CreateDatasourceResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &resp.Datasource, nil
}

// GetDatasourceByName retrieves a datasource by name within an organization
func (c *Client) GetDatasourceByName(ctx context.Context, orgID int64, name string) (*Datasource, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/datasources/name/"+url.PathEscape(name), orgID, nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get datasource (status %d): %s", statusCode, "Grafana request rejected")
	}

	var ds Datasource
	if err := json.Unmarshal(body, &ds); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &ds, nil
}

// GetDatasourceByUID retrieves a datasource by UID.
//
// Prefer this over GetDatasourceByID: the numeric-ID datasource endpoints were
// deprecated in Grafana v9 and are disabled by default starting in Grafana v13.
func (c *Client) GetDatasourceByUID(ctx context.Context, orgID int64, uid string) (*Datasource, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/datasources/uid/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get datasource (status %d): %s", statusCode, "Grafana request rejected")
	}

	var ds Datasource
	if err := json.Unmarshal(body, &ds); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &ds, nil
}

// UpdateDatasourceByUID updates an existing datasource addressed by UID.
//
// Prefer this over UpdateDatasource (numeric ID), which uses an endpoint that is
// disabled by default in Grafana v13+.
func (c *Client) UpdateDatasourceByUID(ctx context.Context, orgID int64, uid string, req CreateDatasourceRequest) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPut, "/api/datasources/uid/"+url.PathEscape(uid), orgID, req)
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to update datasource (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteDatasourceByUID deletes a datasource addressed by UID.
//
// Prefer this over DeleteDatasource (numeric ID), which uses an endpoint that is
// disabled by default in Grafana v13+.
func (c *Client) DeleteDatasourceByUID(ctx context.Context, orgID int64, uid string) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, "/api/datasources/uid/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete datasource (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// GetDatasourceByID retrieves a datasource by ID.
//
// Deprecated: the numeric-ID datasource endpoints are deprecated in Grafana and
// disabled by default in v13+. Use GetDatasourceByUID instead.
func (c *Client) GetDatasourceByID(ctx context.Context, orgID, id int64) (*Datasource, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, fmt.Sprintf("/api/datasources/%d", id), orgID, nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get datasource (status %d): %s", statusCode, "Grafana request rejected")
	}

	var ds Datasource
	if err := json.Unmarshal(body, &ds); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &ds, nil
}

// UpdateDatasource updates an existing datasource by numeric ID.
//
// Deprecated: use UpdateDatasourceByUID; the numeric-ID endpoint is disabled by
// default in Grafana v13+.
func (c *Client) UpdateDatasource(ctx context.Context, orgID, id int64, req CreateDatasourceRequest) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPut, fmt.Sprintf("/api/datasources/%d", id), orgID, req)
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to update datasource (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteDatasource deletes a datasource by numeric ID.
//
// Deprecated: use DeleteDatasourceByUID; the numeric-ID endpoint is disabled by
// default in Grafana v13+.
func (c *Client) DeleteDatasource(ctx context.Context, orgID, id int64) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, fmt.Sprintf("/api/datasources/%d", id), orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete datasource (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}
