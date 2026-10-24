package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// AlertRule represents a Grafana alert rule
type AlertRule struct {
	UID          string            `json:"uid,omitempty"`
	Title        string            `json:"title"`
	RuleGroup    string            `json:"ruleGroup"`
	FolderUID    string            `json:"folderUID"`
	Condition    string            `json:"condition"`
	Data         []AlertRuleQuery  `json:"data"`
	For          string            `json:"for,omitempty"`
	NoDataState  string            `json:"noDataState,omitempty"`
	ExecErrState string            `json:"execErrState,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
	OrgID        int64             `json:"orgID,omitempty"`
}

// AlertRuleQuery represents a query within an alert rule
type AlertRuleQuery struct {
	RefID             string                 `json:"refId"`
	DatasourceUID     string                 `json:"datasourceUid,omitempty"`
	QueryType         string                 `json:"queryType,omitempty"`
	RelativeTimeRange *RelativeTimeRange     `json:"relativeTimeRange,omitempty"`
	Model             map[string]interface{} `json:"model,omitempty"`
}

// RelativeTimeRange defines a relative time range
type RelativeTimeRange struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
}

// AlertRuleGroup represents a group of alert rules
type AlertRuleGroup struct {
	Title     string      `json:"title"`
	FolderUID string      `json:"folderUid"`
	Rules     []AlertRule `json:"rules"`
	Interval  int64       `json:"interval,omitempty"`
}

// ContactPoint represents a Grafana contact point
type ContactPoint struct {
	UID                   string                 `json:"uid,omitempty"`
	Name                  string                 `json:"name"`
	Type                  string                 `json:"type"`
	Settings              map[string]interface{} `json:"settings"`
	DisableResolveMessage bool                   `json:"disableResolveMessage,omitempty"`
}

// NotificationPolicy represents the Grafana notification policy tree
type NotificationPolicy struct {
	Receiver       string              `json:"receiver"`
	GroupBy        []string            `json:"group_by,omitempty"`
	GroupWait      string              `json:"group_wait,omitempty"`
	GroupInterval  string              `json:"group_interval,omitempty"`
	RepeatInterval string              `json:"repeat_interval,omitempty"`
	Routes         []NotificationRoute `json:"routes,omitempty"`
}

// NotificationRoute represents a route in the notification policy
type NotificationRoute struct {
	Receiver       string                     `json:"receiver,omitempty"`
	Matchers       []NotificationRouteMatcher `json:"object_matchers,omitempty"`
	Continue       bool                       `json:"continue,omitempty"`
	GroupBy        []string                   `json:"group_by,omitempty"`
	GroupWait      string                     `json:"group_wait,omitempty"`
	GroupInterval  string                     `json:"group_interval,omitempty"`
	RepeatInterval string                     `json:"repeat_interval,omitempty"`
}

// NotificationRouteMatcher represents a matcher in a notification route
type NotificationRouteMatcher []string

// --- Alert Rules ---

// CreateAlertRule creates a new alert rule
func (c *Client) CreateAlertRule(ctx context.Context, orgID int64, rule AlertRule) (string, error) {
	body, statusCode, err := c.doRequestWithOrgHeaderExtra(ctx, http.MethodPost, "/api/v1/provisioning/alert-rules", orgID, rule, disableProvenanceHeader)
	if err != nil {
		return "", err
	}
	if statusCode != http.StatusCreated && statusCode != http.StatusOK {
		return "", fmt.Errorf("failed to create alert rule (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp AlertRule
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}
	return resp.UID, nil
}

// GetAlertRuleByUID retrieves an alert rule by UID
func (c *Client) GetAlertRuleByUID(ctx context.Context, orgID int64, uid string) (*AlertRule, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/v1/provisioning/alert-rules/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(statusCode) {
		return nil, nil
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get alert rule (status %d): %s", statusCode, "Grafana request rejected")
	}

	var rule AlertRule
	if err := json.Unmarshal(body, &rule); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &rule, nil
}

// UpdateAlertRule updates an existing alert rule
func (c *Client) UpdateAlertRule(ctx context.Context, orgID int64, uid string, rule AlertRule) error {
	_, statusCode, err := c.doRequestWithOrgHeaderExtra(ctx, http.MethodPut, "/api/v1/provisioning/alert-rules/"+url.PathEscape(uid), orgID, rule, disableProvenanceHeader)
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to update alert rule (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteAlertRule deletes an alert rule by UID
func (c *Client) DeleteAlertRule(ctx context.Context, orgID int64, uid string) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, "/api/v1/provisioning/alert-rules/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusNoContent && statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete alert rule (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// --- Contact Points ---

// GetContactPoints returns all contact points for an organization
func (c *Client) GetContactPoints(ctx context.Context, orgID int64) ([]ContactPoint, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/v1/provisioning/contact-points", orgID, nil)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get contact points (status %d): %s", statusCode, "Grafana request rejected")
	}

	var cps []ContactPoint
	if err := json.Unmarshal(body, &cps); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return cps, nil
}

// CreateContactPoint creates a new contact point
func (c *Client) CreateContactPoint(ctx context.Context, orgID int64, cp ContactPoint) (string, error) {
	body, statusCode, err := c.doRequestWithOrgHeaderExtra(ctx, http.MethodPost, "/api/v1/provisioning/contact-points", orgID, cp, disableProvenanceHeader)
	if err != nil {
		return "", err
	}
	if statusCode != http.StatusAccepted && statusCode != http.StatusOK {
		return "", fmt.Errorf("failed to create contact point (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp ContactPoint
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}
	return resp.UID, nil
}

// UpdateContactPoint updates an existing contact point
func (c *Client) UpdateContactPoint(ctx context.Context, orgID int64, uid string, cp ContactPoint) error {
	_, statusCode, err := c.doRequestWithOrgHeaderExtra(ctx, http.MethodPut, "/api/v1/provisioning/contact-points/"+url.PathEscape(uid), orgID, cp, disableProvenanceHeader)
	if err != nil {
		return err
	}
	if statusCode != http.StatusAccepted && statusCode != http.StatusOK {
		return fmt.Errorf("failed to update contact point (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteContactPoint deletes a contact point by UID
func (c *Client) DeleteContactPoint(ctx context.Context, orgID int64, uid string) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, "/api/v1/provisioning/contact-points/"+url.PathEscape(uid), orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusAccepted && statusCode != http.StatusNoContent && statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete contact point (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// --- Notification Policies ---

// GetNotificationPolicy returns the notification policy tree
func (c *Client) GetNotificationPolicy(ctx context.Context, orgID int64) (*NotificationPolicy, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/v1/provisioning/policies", orgID, nil)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get notification policy (status %d): %s", statusCode, "Grafana request rejected")
	}

	var policy NotificationPolicy
	if err := json.Unmarshal(body, &policy); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &policy, nil
}

// UpdateNotificationPolicy replaces the entire notification policy tree
func (c *Client) UpdateNotificationPolicy(ctx context.Context, orgID int64, policy NotificationPolicy) error {
	_, statusCode, err := c.doRequestWithOrgHeaderExtra(ctx, http.MethodPut, "/api/v1/provisioning/policies", orgID, policy, disableProvenanceHeader)
	if err != nil {
		return err
	}
	if statusCode != http.StatusAccepted && statusCode != http.StatusOK {
		return fmt.Errorf("failed to update notification policy (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// ResetNotificationPolicy resets the notification policy to default
func (c *Client) ResetNotificationPolicy(ctx context.Context, orgID int64) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, "/api/v1/provisioning/policies", orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusAccepted && statusCode != http.StatusOK {
		return fmt.Errorf("failed to reset notification policy (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}
