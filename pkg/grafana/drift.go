package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) GetGlobalUserByID(ctx context.Context, id int64) (*User, error) {
	body, code, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/api/users/%d", id), nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(code) {
		return nil, nil
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("get user failed (status %d)", code)
	}
	var value User
	if err := json.Unmarshal(body, &value); err != nil {
		return nil, fmt.Errorf("invalid user response")
	}
	return &value, nil
}

func (c *Client) GetTeamByID(ctx context.Context, orgID, id int64) (*Team, error) {
	body, code, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, fmt.Sprintf("/api/teams/%d", id), orgID, nil)
	if err != nil {
		return nil, err
	}
	if IsNotFound(code) {
		return nil, nil
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("get team failed (status %d)", code)
	}
	var value Team
	if err := json.Unmarshal(body, &value); err != nil {
		return nil, fmt.Errorf("invalid team response")
	}
	return &value, nil
}
