# Changelog

All notable changes to this project will be documented in this file.

## [0.1.0] - 2026-12-09

### Added
- `create_jira_issue`, `update_jira_issue`, `add_jira_comment`, `transition_jira_issue`, `get_jira_transitions` and `search_jira_users`.
- `get_jira_issue` now shows labels, parent, subtasks and linked issues.
- `custom_fields` argument on `create_jira_issue` and `update_jira_issue` for project-specific required fields.
- `get_jira_create_fields`: lists create-form fields, required flags and allowed values.

### Changed
- Jira error messages (`errorMessages` and per-field `errors`) are included in tool errors.
- `get_jira_issue` and `search_jira_issues` are annotated as read-only.
- Upgrade `mark3labs/mcp-go` from v1.0.0 to v1.8.0. With v1.0.0, clients speaking MCP 2026-07-28 (`server/discover`, `subscriptions/listen`) got no answer to `tools/call`, so every call hung.

## [0.0.1] - 2026-10-02

### Added
- Initial release of `mcp-jira` stdio MCP server.
- `get_jira_issue`: Fetch issue by key or full URL with support for Atlassian Document Format (ADF) and plain text.
- `search_jira_issues`: JQL issue search with configurable result limits.
- Resilient credentials loading from environment variables and `.env` fallback.
