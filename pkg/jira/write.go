package jira

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
)

// CreateIssue creates an issue. Description is Jira wiki markup (plain text is fine).
func (c *Client) CreateIssue(ctx context.Context, in CreateIssueInput) (*CreatedIssue, error) {
	fields := map[string]any{
		"project":   map[string]string{"key": strings.ToUpper(strings.TrimSpace(in.Project))},
		"issuetype": map[string]string{"name": in.IssueType},
		"summary":   in.Summary,
	}
	if in.Description != "" {
		fields["description"] = in.Description
	}
	if in.Priority != "" {
		fields["priority"] = map[string]string{"name": in.Priority}
	}
	if len(in.Labels) > 0 {
		fields["labels"] = in.Labels
	}
	if in.AssigneeAccountID != "" {
		fields["assignee"] = map[string]string{"accountId": in.AssigneeAccountID}
	}
	if in.ParentKey != "" {
		parent, err := ExtractIssueKey(in.ParentKey)
		if err != nil {
			return nil, fmt.Errorf("extract parent key: %w", err)
		}
		fields["parent"] = map[string]string{"key": parent}
	}
	maps.Copy(fields, in.CustomFields)

	var created struct {
		Key string `json:"key"`
	}
	if err := c.do(ctx, http.MethodPost, "/rest/api/2/issue", map[string]any{"fields": fields}, &created); err != nil {
		return nil, fmt.Errorf("create issue: %w", err)
	}

	return &CreatedIssue{Key: created.Key, URL: c.browseURL(created.Key)}, nil
}

// UpdateIssue changes the fields set in the input and leaves the others as they are.
func (c *Client) UpdateIssue(ctx context.Context, issueKeyOrURL string, in UpdateIssueInput) error {
	key, err := ExtractIssueKey(issueKeyOrURL)
	if err != nil {
		return fmt.Errorf("extract issue key: %w", err)
	}

	fields := make(map[string]any)
	if in.Summary != nil {
		fields["summary"] = *in.Summary
	}
	if in.Description != nil {
		fields["description"] = *in.Description
	}
	if in.Priority != nil {
		fields["priority"] = map[string]string{"name": *in.Priority}
	}
	if in.Labels != nil {
		fields["labels"] = *in.Labels
	}
	if in.AssigneeAccountID != nil {
		fields["assignee"] = map[string]string{"accountId": *in.AssigneeAccountID}
	}
	maps.Copy(fields, in.CustomFields)
	if len(fields) == 0 {
		return fmt.Errorf("no fields to update")
	}

	if err := c.do(ctx, http.MethodPut, "/rest/api/2/issue/"+url.PathEscape(key), map[string]any{"fields": fields}, nil); err != nil {
		return fmt.Errorf("update issue %s: %w", key, err)
	}

	return nil
}

// AddComment posts a comment to an issue and returns the comment ID.
func (c *Client) AddComment(ctx context.Context, issueKeyOrURL, body string) (string, error) {
	key, err := ExtractIssueKey(issueKeyOrURL)
	if err != nil {
		return "", fmt.Errorf("extract issue key: %w", err)
	}

	var added struct {
		ID string `json:"id"`
	}
	path := "/rest/api/2/issue/" + url.PathEscape(key) + "/comment"
	if err := c.do(ctx, http.MethodPost, path, map[string]string{"body": body}, &added); err != nil {
		return "", fmt.Errorf("add comment to %s: %w", key, err)
	}

	return added.ID, nil
}

// GetTransitions lists the workflow moves available for the issue in its current status.
func (c *Client) GetTransitions(ctx context.Context, issueKeyOrURL string) ([]Transition, error) {
	key, err := ExtractIssueKey(issueKeyOrURL)
	if err != nil {
		return nil, fmt.Errorf("extract issue key: %w", err)
	}

	var raw struct {
		Transitions []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			To   struct {
				Name string `json:"name"`
			} `json:"to"`
		} `json:"transitions"`
	}
	if err := c.do(ctx, http.MethodGet, "/rest/api/2/issue/"+url.PathEscape(key)+"/transitions", nil, &raw); err != nil {
		return nil, fmt.Errorf("get transitions of %s: %w", key, err)
	}

	transitions := make([]Transition, 0, len(raw.Transitions))
	for _, t := range raw.Transitions {
		transitions = append(transitions, Transition{ID: t.ID, Name: t.Name, ToStatus: t.To.Name})
	}

	return transitions, nil
}

// TransitionIssue moves the issue through the workflow. transition is a transition ID, a transition name or the
// name of the target status, matched case-insensitively. A non-empty comment is added in the same request.
func (c *Client) TransitionIssue(ctx context.Context, issueKeyOrURL, transition, comment string) (*Transition, error) {
	key, err := ExtractIssueKey(issueKeyOrURL)
	if err != nil {
		return nil, fmt.Errorf("extract issue key: %w", err)
	}

	available, err := c.GetTransitions(ctx, key)
	if err != nil {
		return nil, err
	}
	chosen, err := resolveTransition(available, transition)
	if err != nil {
		return nil, fmt.Errorf("transition %s: %w", key, err)
	}

	payload := map[string]any{"transition": map[string]string{"id": chosen.ID}}
	if comment != "" {
		payload["update"] = map[string]any{
			"comment": []map[string]any{{"add": map[string]string{"body": comment}}},
		}
	}
	if err := c.do(ctx, http.MethodPost, "/rest/api/2/issue/"+url.PathEscape(key)+"/transitions", payload, nil); err != nil {
		return nil, fmt.Errorf("transition %s: %w", key, err)
	}

	return &chosen, nil
}

func resolveTransition(available []Transition, want string) (Transition, error) {
	want = strings.TrimSpace(want)
	var matches []Transition
	for _, t := range available {
		if t.ID == want {
			return t, nil
		}
		if strings.EqualFold(t.Name, want) || strings.EqualFold(t.ToStatus, want) {
			matches = append(matches, t)
		}
	}

	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return Transition{}, fmt.Errorf("no transition matches %q, available: %s", want, describeTransitions(available))
	default:
		return Transition{}, fmt.Errorf("%q is ambiguous, use a transition ID: %s", want, describeTransitions(matches))
	}
}

func describeTransitions(transitions []Transition) string {
	parts := make([]string, 0, len(transitions))
	for _, t := range transitions {
		parts = append(parts, fmt.Sprintf("%s %q -> %q", t.ID, t.Name, t.ToStatus))
	}

	return strings.Join(parts, ", ")
}

// SearchUsers finds users by name or email fragment. The account ID is what assignee fields expect on Jira Cloud.
func (c *Client) SearchUsers(ctx context.Context, query string, limit int) ([]User, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	var raw []struct {
		AccountID    string `json:"accountId"`
		DisplayName  string `json:"displayName"`
		EmailAddress string `json:"emailAddress"`
		Active       bool   `json:"active"`
	}
	path := fmt.Sprintf("/rest/api/2/user/search?query=%s&maxResults=%d", url.QueryEscape(query), limit)
	if err := c.do(ctx, http.MethodGet, path, nil, &raw); err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}

	users := make([]User, 0, len(raw))
	for _, u := range raw {
		users = append(users, User{
			AccountID:   u.AccountID,
			DisplayName: u.DisplayName,
			Email:       u.EmailAddress,
			Active:      u.Active,
		})
	}

	return users, nil
}

func (c *Client) browseURL(key string) string {
	return fmt.Sprintf("%s/browse/%s", c.baseURL, key)
}
