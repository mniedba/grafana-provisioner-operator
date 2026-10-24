package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Team represents a Grafana team
type Team struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	OrgID int64  `json:"orgId"`
}

// CreateTeamRequest represents a request to create a team
type CreateTeamRequest struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

// CreateTeamResponse represents the response from creating a team
type CreateTeamResponse struct {
	TeamID  int64  `json:"teamId"`
	Message string `json:"message"`
}

// TeamSearchResult represents the team search API response
type TeamSearchResult struct {
	TotalCount int64  `json:"totalCount"`
	Teams      []Team `json:"teams"`
}

// TeamMember represents a member of a team
type TeamMember struct {
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
	Login  string `json:"login"`
}

// CreateTeam creates a new team in an organization
func (c *Client) CreateTeam(ctx context.Context, orgID int64, name, email string) (int64, error) {
	req := CreateTeamRequest{Name: name, Email: email}
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPost, "/api/teams", orgID, req)
	if err != nil {
		return 0, err
	}
	if statusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to create team (status %d): %s", statusCode, "Grafana request rejected")
	}

	var resp CreateTeamResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}
	return resp.TeamID, nil
}

// GetTeamByName searches for a team by name within an organization
func (c *Client) GetTeamByName(ctx context.Context, orgID int64, name string) (*Team, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, "/api/teams/search?name="+url.QueryEscape(name), orgID, nil)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to search teams (status %d): %s", statusCode, "Grafana request rejected")
	}

	var result TeamSearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	for _, team := range result.Teams {
		if team.Name == name {
			return &team, nil
		}
	}
	return nil, nil
}

// UpdateTeam updates an existing team
func (c *Client) UpdateTeam(ctx context.Context, orgID, teamID int64, name, email string) error {
	req := CreateTeamRequest{Name: name, Email: email}
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPut, fmt.Sprintf("/api/teams/%d", teamID), orgID, req)
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to update team (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// DeleteTeam deletes a team by ID
func (c *Client) DeleteTeam(ctx context.Context, orgID, teamID int64) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, fmt.Sprintf("/api/teams/%d", teamID), orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to delete team (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// GetTeamMembers returns all members of a team
func (c *Client) GetTeamMembers(ctx context.Context, orgID, teamID int64) ([]TeamMember, error) {
	body, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodGet, fmt.Sprintf("/api/teams/%d/members", teamID), orgID, nil)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get team members (status %d): %s", statusCode, "Grafana request rejected")
	}

	var members []TeamMember
	if err := json.Unmarshal(body, &members); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return members, nil
}

// AddTeamMember adds a user to a team
func (c *Client) AddTeamMember(ctx context.Context, orgID, teamID, userID int64) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodPost, fmt.Sprintf("/api/teams/%d/members", teamID), orgID, map[string]int64{"userId": userID})
	if err != nil {
		return err
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to add team member (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}

// RemoveTeamMember removes a user from a team
func (c *Client) RemoveTeamMember(ctx context.Context, orgID, teamID, userID int64) error {
	_, statusCode, err := c.doRequestWithOrgHeader(ctx, http.MethodDelete, fmt.Sprintf("/api/teams/%d/members/%d", teamID, userID), orgID, nil)
	if err != nil {
		return err
	}
	if IsNotFound(statusCode) {
		return nil
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("failed to remove team member (status %d): %s", statusCode, "Grafana request rejected")
	}
	return nil
}
