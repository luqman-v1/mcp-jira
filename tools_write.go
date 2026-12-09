package main

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/luqman-v1/mcp-jira/pkg/jira"
)

const wikiMarkupNote = "Jira wiki markup, not Markdown (e.g. 'h2. Title', '*bold*', '{code}...{code}', '* bullet')."

type clientHandler func(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error)

// withClient builds the Jira client once per call so a missing config surfaces as a tool error, not a crash.
func withClient(h clientHandler) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		client, err := getJiraClient()
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		return h(ctx, client, req)
	}
}

const customFieldsNote = "Extra fields keyed by Jira field ID, sent as is. Select fields take {\"id\": \"<option id>\"} or {\"value\": \"<label>\"}, " +
	"e.g. {\"customfield_10001\": {\"id\": \"10100\"}}. Find IDs and options with get_jira_create_fields."

func registerWriteTools(s *server.MCPServer) {
	s.AddTool(mcp.NewTool(
		"create_jira_issue",
		mcp.WithDescription("Create a Jira issue. Returns the new issue key and URL. Description is "+wikiMarkupNote),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithString("project", mcp.Required(), mcp.Description("Project key, e.g. 'PROJ'.")),
		mcp.WithString("issue_type", mcp.Required(), mcp.Description("Issue type name, e.g. 'Task', 'Bug', 'Story', 'Sub-task'.")),
		mcp.WithString("summary", mcp.Required(), mcp.Description("One-line title.")),
		mcp.WithString("description", mcp.Description("Body text in "+wikiMarkupNote)),
		mcp.WithString("priority", mcp.Description("Priority name, e.g. 'High'. Omit for the project default.")),
		mcp.WithArray("labels", mcp.WithStringItems(), mcp.Description("Labels to set.")),
		mcp.WithString("assignee_account_id", mcp.Description("Jira Cloud account ID of the assignee. Find it with search_jira_users.")),
		mcp.WithString("parent", mcp.Description("Parent issue key or URL. Required for sub-tasks, also links a story to an epic.")),
		mcp.WithObject("custom_fields", mcp.Description(customFieldsNote)),
	), withClient(handleCreateIssue))

	s.AddTool(mcp.NewTool(
		"update_jira_issue",
		mcp.WithDescription("Change fields of an existing issue. Only the arguments you pass are changed. 'labels' replaces the "+
			"whole label set. Description is "+wikiMarkupNote+" Use transition_jira_issue to change the status."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithString("issue", mcp.Required(), mcp.Description("Issue key or full browser URL.")),
		mcp.WithString("summary", mcp.Description("New title.")),
		mcp.WithString("description", mcp.Description("New body, replaces the current one.")),
		mcp.WithString("priority", mcp.Description("New priority name.")),
		mcp.WithArray("labels", mcp.WithStringItems(), mcp.Description("Full label set. An empty array removes all labels.")),
		mcp.WithString("assignee_account_id", mcp.Description("Jira Cloud account ID of the new assignee. Find it with search_jira_users.")),
		mcp.WithObject("custom_fields", mcp.Description(customFieldsNote)),
	), withClient(handleUpdateIssue))

	s.AddTool(mcp.NewTool(
		"add_jira_comment",
		mcp.WithDescription("Add a comment to an issue. Body is "+wikiMarkupNote),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithString("issue", mcp.Required(), mcp.Description("Issue key or full browser URL.")),
		mcp.WithString("body", mcp.Required(), mcp.Description("Comment text.")),
	), withClient(handleAddComment))

	s.AddTool(mcp.NewTool(
		"get_jira_transitions",
		mcp.WithDescription("List the status changes available for an issue right now. Call it before transition_jira_issue when the workflow is unknown."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithString("issue", mcp.Required(), mcp.Description("Issue key or full browser URL.")),
	), withClient(handleGetTransitions))

	s.AddTool(mcp.NewTool(
		"transition_jira_issue",
		mcp.WithDescription("Move an issue to another status, e.g. to 'In Progress' or 'Done'. Fails with the list of valid "+
			"transitions when the name does not match exactly one."),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
		mcp.WithString("issue", mcp.Required(), mcp.Description("Issue key or full browser URL.")),
		mcp.WithString("transition", mcp.Required(), mcp.Description("Transition ID, transition name or target status name (case-insensitive).")),
		mcp.WithString("comment", mcp.Description("Optional comment added together with the transition.")),
	), withClient(handleTransitionIssue))

	s.AddTool(mcp.NewTool(
		"search_jira_users",
		mcp.WithDescription("Find Jira users by name or email fragment. Returns the account IDs that assignee_account_id expects."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithString("query", mcp.Required(), mcp.Description("Name or email fragment.")),
		mcp.WithNumber("limit", mcp.Description("Maximum users to return (default: 10, max: 50).")),
	), withClient(handleSearchUsers))

	s.AddTool(mcp.NewTool(
		"get_jira_create_fields",
		mcp.WithDescription("List the fields of the create form for a project and issue type, with required ones flagged and the allowed values "+
			"of select fields. Use it when create_jira_issue fails on a required custom field, then pass the value in custom_fields."),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithString("project", mcp.Required(), mcp.Description("Project key, e.g. 'PROJ'.")),
		mcp.WithString("issue_type", mcp.Required(), mcp.Description("Issue type name, e.g. 'Task'.")),
		mcp.WithString("field", mcp.Description("Optional field ID, e.g. 'customfield_10001'. Lists every allowed value of that field instead of the first 15.")),
	), withClient(handleGetCreateFields))
}

func handleCreateIssue(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	project, issueType, summary := req.GetString("project", ""), req.GetString("issue_type", ""), req.GetString("summary", "")
	if project == "" || issueType == "" || strings.TrimSpace(summary) == "" {
		return mcp.NewToolResultError("Arguments 'project', 'issue_type' and 'summary' are required"), nil
	}

	created, err := client.CreateIssue(ctx, jira.CreateIssueInput{
		Project:           project,
		IssueType:         issueType,
		Summary:           summary,
		Description:       req.GetString("description", ""),
		Priority:          req.GetString("priority", ""),
		Labels:            req.GetStringSlice("labels", nil),
		AssigneeAccountID: req.GetString("assignee_account_id", ""),
		ParentKey:         req.GetString("parent", ""),
		CustomFields:      customFieldsFromArgs(req.GetArguments()),
	})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Created [%s](%s)", created.Key, created.URL)), nil
}

func handleUpdateIssue(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	issue := req.GetString("issue", "")
	if issue == "" {
		return mcp.NewToolResultError("Argument 'issue' is required"), nil
	}

	input := updateInputFromArgs(req.GetArguments(), req)
	if input.IsEmpty() {
		return mcp.NewToolResultError("Pass at least one of 'summary', 'description', 'priority', 'labels', 'assignee_account_id', 'custom_fields'"), nil
	}
	if err := client.UpdateIssue(ctx, issue, input); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Updated %s", issue)), nil
}

// updateInputFromArgs treats an argument as set only when the caller sent it, so an empty description or an empty
// label list can still be written deliberately.
func updateInputFromArgs(args map[string]any, req mcp.CallToolRequest) jira.UpdateIssueInput {
	var input jira.UpdateIssueInput
	if _, ok := args["summary"]; ok {
		input.Summary = new(req.GetString("summary", ""))
	}
	if _, ok := args["description"]; ok {
		input.Description = new(req.GetString("description", ""))
	}
	if _, ok := args["priority"]; ok {
		input.Priority = new(req.GetString("priority", ""))
	}
	if _, ok := args["labels"]; ok {
		labels := req.GetStringSlice("labels", nil)
		if labels == nil {
			labels = []string{}
		}
		input.Labels = &labels
	}
	if _, ok := args["assignee_account_id"]; ok {
		input.AssigneeAccountID = new(req.GetString("assignee_account_id", ""))
	}
	input.CustomFields = customFieldsFromArgs(args)

	return input
}

func handleAddComment(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	issue, body := req.GetString("issue", ""), req.GetString("body", "")
	if issue == "" || strings.TrimSpace(body) == "" {
		return mcp.NewToolResultError("Arguments 'issue' and 'body' are required"), nil
	}

	id, err := client.AddComment(ctx, issue, body)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Comment %s added to %s", id, issue)), nil
}

func handleGetTransitions(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	issue := req.GetString("issue", "")
	if issue == "" {
		return mcp.NewToolResultError("Argument 'issue' is required"), nil
	}

	transitions, err := client.GetTransitions(ctx, issue)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if len(transitions) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No transitions available for %s", issue)), nil
	}

	var sb strings.Builder
	sb.WriteString("| ID | Transition | Target status |\n|---|---|---|\n")
	for _, t := range transitions {
		sb.WriteString(fmt.Sprintf("| %s | %s | %s |\n", t.ID, sanitizeSummary(t.Name), sanitizeSummary(t.ToStatus)))
	}

	return mcp.NewToolResultText(sb.String()), nil
}

func handleTransitionIssue(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	issue, transition := req.GetString("issue", ""), req.GetString("transition", "")
	if issue == "" || strings.TrimSpace(transition) == "" {
		return mcp.NewToolResultError("Arguments 'issue' and 'transition' are required"), nil
	}

	moved, err := client.TransitionIssue(ctx, issue, transition, req.GetString("comment", ""))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("%s: %q -> %q", issue, moved.Name, moved.ToStatus)), nil
}

func handleSearchUsers(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query := req.GetString("query", "")
	if strings.TrimSpace(query) == "" {
		return mcp.NewToolResultError("Argument 'query' is required"), nil
	}

	users, err := client.SearchUsers(ctx, query, req.GetInt("limit", 10))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if len(users) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No users found for %q", query)), nil
	}

	var sb strings.Builder
	sb.WriteString("| Account ID | Name | Email | Active |\n|---|---|---|---|\n")
	for _, u := range users {
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %t |\n", u.AccountID, sanitizeSummary(u.DisplayName), defaultVal(u.Email, "-"), u.Active))
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// customFieldsFromArgs returns the raw 'custom_fields' object, keyed by Jira field ID (e.g. customfield_10001).
func customFieldsFromArgs(args map[string]any) map[string]any {
	fields, _ := args["custom_fields"].(map[string]any)

	return fields
}

func handleGetCreateFields(ctx context.Context, client *jira.Client, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	project, issueType := req.GetString("project", ""), req.GetString("issue_type", "")
	if project == "" || issueType == "" {
		return mcp.NewToolResultError("Arguments 'project' and 'issue_type' are required"), nil
	}

	fields, err := client.GetCreateFields(ctx, project, issueType)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// A single field is listed with all its options, the overview truncates long option lists.
	limit := maxAllowedValuesShown
	if only := req.GetString("field", ""); only != "" {
		fields = slices.DeleteFunc(fields, func(f jira.FieldMeta) bool { return !strings.EqualFold(f.ID, only) })
		limit = 0
		if len(fields) == 0 {
			return mcp.NewToolResultError(fmt.Sprintf("No field %q on the create form", only)), nil
		}
	}

	var sb strings.Builder
	sb.WriteString("| Field ID | Name | Required | Type | Allowed values (id = label) |\n|---|---|---|---|---|\n")
	for _, f := range fields {
		sb.WriteString(fmt.Sprintf("| %s | %s | %t | %s | %s |\n",
			f.ID, sanitizeSummary(f.Name), f.Required, defaultVal(f.Type, "-"), formatAllowedValues(f.AllowedValues, limit)))
	}

	return mcp.NewToolResultText(sb.String()), nil
}

const maxAllowedValuesShown = 15

// formatAllowedValues lists the first limit options. A limit of 0 lists all of them.
func formatAllowedValues(values []jira.AllowedValue, limit int) string {
	if len(values) == 0 {
		return "-"
	}

	shown := values
	if limit > 0 {
		shown = values[:min(len(values), limit)]
	}
	parts := make([]string, 0, len(shown)+1)
	for _, v := range shown {
		parts = append(parts, fmt.Sprintf("%s = %s", v.ID, sanitizeSummary(v.Label)))
	}
	if len(values) > len(shown) {
		parts = append(parts, fmt.Sprintf("... %d more, pass 'field' to list all", len(values)-len(shown)))
	}

	return strings.Join(parts, "; ")
}
