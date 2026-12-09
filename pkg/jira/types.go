package jira

import "time"

// Issue represents a parsed Jira issue.
type Issue struct {
	Key         string      `json:"key"`
	URL         string      `json:"url"`
	Summary     string      `json:"summary"`
	Description string      `json:"description"`
	Status      string      `json:"status"`
	IssueType   string      `json:"issue_type"`
	Priority    string      `json:"priority"`
	Assignee    string      `json:"assignee"`
	Reporter    string      `json:"reporter"`
	Labels      []string    `json:"labels"`
	Parent      *IssueRef   `json:"parent,omitempty"`
	Subtasks    []IssueRef  `json:"subtasks"`
	Links       []IssueLink `json:"links"`
	Created     time.Time   `json:"created"`
	Updated     time.Time   `json:"updated"`
	Comments    []Comment   `json:"comments"`
}

// IssueRef is a short reference to another issue (parent, subtask).
type IssueRef struct {
	Key     string `json:"key"`
	Summary string `json:"summary"`
	Status  string `json:"status"`
}

// IssueLink is a link from an issue to another one, phrased from the viewpoint of the fetched issue
// (e.g. Relationship "blocks" or "is blocked by").
type IssueLink struct {
	Relationship string   `json:"relationship"`
	Issue        IssueRef `json:"issue"`
}

// Comment represents a single Jira comment.
type Comment struct {
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// SearchResultItem represents a summary item in a search result.
type SearchResultItem struct {
	Key       string `json:"key"`
	URL       string `json:"url"`
	Summary   string `json:"summary"`
	Status    string `json:"status"`
	IssueType string `json:"issue_type"`
	Assignee  string `json:"assignee"`
	Priority  string `json:"priority"`
	Updated   string `json:"updated"`
}

// CreateIssueInput holds the fields for a new issue. Empty optional fields are omitted from the request.
type CreateIssueInput struct {
	Project           string
	IssueType         string
	Summary           string
	Description       string
	Priority          string
	Labels            []string
	AssigneeAccountID string
	ParentKey         string
	CustomFields      map[string]any
}

// CreatedIssue is the identity of a newly created issue.
type CreatedIssue struct {
	Key string `json:"key"`
	URL string `json:"url"`
}

// UpdateIssueInput holds the fields to change. A nil field is left untouched.
// A non-nil Labels replaces the whole label set.
type UpdateIssueInput struct {
	Summary           *string
	Description       *string
	Priority          *string
	Labels            *[]string
	AssigneeAccountID *string
	CustomFields      map[string]any
}

// IsEmpty reports whether the input changes nothing.
func (u UpdateIssueInput) IsEmpty() bool {
	return u.Summary == nil && u.Description == nil && u.Priority == nil && u.Labels == nil &&
		u.AssigneeAccountID == nil && len(u.CustomFields) == 0
}

// Transition is a workflow move available for an issue in its current status.
type Transition struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ToStatus string `json:"to_status"`
}

// User is a Jira user as returned by user search.
type User struct {
	AccountID   string `json:"account_id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Active      bool   `json:"active"`
}

// rawIssueResponse is the Jira REST API response structure.
type rawIssueResponse struct {
	Key    string `json:"key"`
	Fields struct {
		Summary     string      `json:"summary"`
		Description interface{} `json:"description"`
		Status      struct {
			Name string `json:"name"`
		} `json:"status"`
		IssueType struct {
			Name string `json:"name"`
		} `json:"issuetype"`
		Priority struct {
			Name string `json:"name"`
		} `json:"priority"`
		Assignee *struct {
			DisplayName string `json:"displayName"`
		} `json:"assignee"`
		Reporter *struct {
			DisplayName string `json:"displayName"`
		} `json:"reporter"`
		Labels     []string       `json:"labels"`
		Parent     *rawIssueLite  `json:"parent"`
		Subtasks   []rawIssueLite `json:"subtasks"`
		IssueLinks []rawIssueLink `json:"issuelinks"`
		Created    string         `json:"created"`
		Updated    string         `json:"updated"`
		Comment    struct {
			Comments []struct {
				Author struct {
					DisplayName string `json:"displayName"`
				} `json:"author"`
				Body    interface{} `json:"body"`
				Created string      `json:"created"`
			} `json:"comments"`
		} `json:"comment"`
	} `json:"fields"`
}

// rawIssueLite is the shortened issue shape Jira embeds in parent, subtasks and issue links.
type rawIssueLite struct {
	Key    string `json:"key"`
	Fields struct {
		Summary string `json:"summary"`
		Status  struct {
			Name string `json:"name"`
		} `json:"status"`
	} `json:"fields"`
}

// rawSearchResponse is the Jira search API response structure.
type rawSearchResponse struct {
	Issues []rawIssueResponse `json:"issues"`
	Total  int                `json:"total"`
}

// rawIssueLink is one entry of an issue's links. Exactly one of InwardIssue and OutwardIssue is set.
type rawIssueLink struct {
	Type struct {
		Inward  string `json:"inward"`
		Outward string `json:"outward"`
	} `json:"type"`
	InwardIssue  *rawIssueLite `json:"inwardIssue"`
	OutwardIssue *rawIssueLite `json:"outwardIssue"`
}

// FieldMeta describes one field of the issue create form.
type FieldMeta struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Required      bool           `json:"required"`
	Type          string         `json:"type"`
	AllowedValues []AllowedValue `json:"allowed_values"`
}

// AllowedValue is one option of a select-style field.
type AllowedValue struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}
