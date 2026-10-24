package grafana

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CredentialProvider resolves one coherent credential pair for each request.
// A failure prevents the request; previously loaded credentials are not reused.
type CredentialProvider func(context.Context) (string, string, error)

// Client is the Grafana HTTP API client
type Client struct {
	baseURL     string
	username    string
	password    string
	httpClient  *http.Client
	credentials CredentialProvider
}

// NewClient creates a new Grafana API client with Basic Auth
func NewClient(baseURL, username, password string) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// NewClientWithCredentialProvider supports rotation without mutable credential state.
func NewClientWithCredentialProvider(baseURL string, provider CredentialProvider) *Client {
	c := NewClient(baseURL, "", "")
	c.credentials = provider
	return c
}
func (c *Client) authenticate(ctx context.Context, req *http.Request) error {
	username, password := c.username, c.password
	if c.credentials != nil {
		credentialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		var err error
		username, password, err = c.credentials(credentialCtx)
		if err != nil {
			return fmt.Errorf("Grafana credentials unavailable")
		}
	}
	if username == "" || password == "" {
		return fmt.Errorf("Grafana credentials incomplete")
	}
	req.SetBasicAuth(username, password)
	return nil
}

// doRequest executes an HTTP request against the Grafana API
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) ([]byte, int, error) {
	if err := ValidateURL(c.baseURL); err != nil {
		return nil, 0, err
	}
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	if err := c.authenticate(ctx, req); err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("Grafana transport request failed")
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response body: %w", err)
	}

	if len(respBody) > maxResponseBytes {
		return nil, resp.StatusCode, fmt.Errorf("Grafana response exceeds size limit")
	}
	return respBody, resp.StatusCode, nil
}

// doRequestWithOrgHeader executes an HTTP request with the X-Grafana-Org-Id header set
func (c *Client) doRequestWithOrgHeader(ctx context.Context, method, path string, orgID int64, body interface{}) ([]byte, int, error) {
	return c.doRequestWithOrgHeaderExtra(ctx, method, path, orgID, body, nil)
}

// doRequestWithOrgHeaderExtra executes an HTTP request with the X-Grafana-Org-Id
// header set, plus any additional headers supplied. This is used by the alerting
// provisioning calls to send the X-Disable-Provenance header so that resources
// the operator creates stay editable in the Grafana UI and can be re-updated by
// the operator without hitting the provisioning provenance lock.
func (c *Client) doRequestWithOrgHeaderExtra(ctx context.Context, method, path string, orgID int64, body interface{}, extraHeaders map[string]string) ([]byte, int, error) {
	if err := ValidateURL(c.baseURL); err != nil {
		return nil, 0, err
	}
	// Fail fast on a missing org context. Without a positive orgID we would send
	// no X-Grafana-Org-Id header, and Grafana would silently fall back to the
	// authenticating admin's default org (usually org 1) — which is exactly how a
	// resource could be created in, or deleted from, the wrong organization. Every
	// caller resolves orgID from a synced GrafanaOrganization, so a non-positive
	// value here indicates a programming error, not a recoverable condition.
	if orgID <= 0 {
		return nil, 0, fmt.Errorf("refusing org-scoped request %s %s: invalid orgID %d (would fall back to the admin default org)", method, path, orgID)
	}

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	if err := c.authenticate(ctx, req); err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Grafana-Org-Id", fmt.Sprintf("%d", orgID))
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("Grafana transport request failed")
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response body: %w", err)
	}

	if len(respBody) > maxResponseBytes {
		return nil, resp.StatusCode, fmt.Errorf("Grafana response exceeds size limit")
	}
	return respBody, resp.StatusCode, nil
}

// disableProvenanceHeader is sent on alerting provisioning writes so provisioned
// resources remain editable in the UI and updatable by the operator.
var disableProvenanceHeader = map[string]string{"X-Disable-Provenance": "true"}

// IsNotFound returns true if the status code indicates a 404
func IsNotFound(statusCode int) bool {
	return statusCode == http.StatusNotFound
}

// IsConflict returns true if the status code indicates a 409
func IsConflict(statusCode int) bool {
	return statusCode == http.StatusConflict
}

// IsTransientError returns true if the error is likely transient (5xx)
func IsTransientError(statusCode int) bool {
	return statusCode >= 500
}

// Target identifies the configured Grafana instance for persistent CR bindings.
func (c *Client) Target() string { return c.baseURL }

const maxResponseBytes = 16 << 20

// ValidateURL accepts cluster HTTP and verified HTTPS, without embedded credentials or query data.
func ValidateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("Grafana URL must be an HTTP(S) origin/path without credentials, query, or fragment")
	}
	return nil
}
