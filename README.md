# mcp-jira

[![CI](https://github.com/luqman-v1/mcp-jira/actions/workflows/ci.yml/badge.svg)](https://github.com/luqman-v1/mcp-jira/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/luqman-v1/mcp-jira)](https://github.com/luqman-v1/mcp-jira/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/luqman-v1/mcp-jira)](https://goreportcard.com/report/github.com/luqman-v1/mcp-jira)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight, high-performance [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server written in Go for **Atlassian Jira**, communicating over standard I/O (`stdio`).

Seamlessly connect Claude, Cursor, Antigravity, or any MCP-compatible agent to your Jira Cloud or Jira Data Center / Server instance.

---

## Features

- 🔍 **`get_jira_issue`**: Fetch issue details by issue key (`PROJ-123`) or full browser URL (`https://your-domain.atlassian.net/browse/PROJ-123`).
  - Summarizes issue type, status, priority, reporter, assignee, labels, parent, subtasks, linked issues, timestamps, and comments.
  - Native parser for both plain-text wiki markup and **Atlassian Document Format (ADF)** JSON trees.
- 🔎 **`search_jira_issues`**: Search issues using standard **Jira Query Language (JQL)** with customizable limits (e.g. `project = PROJ AND statusCategory != Done ORDER BY updated DESC`).
- ⚡ **Zero-dependency Runtime**: Statically compiled binary via `CGO_ENABLED=0` with negligible startup overhead.
- ✍️ **Write tools**: `create_jira_issue`, `update_jira_issue`, `add_jira_comment`, `transition_jira_issue`, plus `get_jira_transitions` and `search_jira_users` as helpers.
- 🛡️ **Defensive & Resilient Configuration**: Reads credentials from MCP `env`, system environment variables, or local `.env` files (`~/.config/jira/.env` or `.env`).

---

## Installation

### Option 1: Download Pre-built Binary
Download the pre-compiled binary for your operating system and architecture from the [Releases page](https://github.com/luqman-v1/mcp-jira/releases).

```bash
# Example for macOS Apple Silicon
curl -sSL https://github.com/luqman-v1/mcp-jira/releases/download/v0.0.1/mcp-jira-v0.0.1-darwin-arm64.tar.gz | tar -xz
sudo mv mcp-jira-v0.0.1-darwin-arm64/mcp-jira /usr/local/bin/
```

### Option 2: Install via Go
```bash
go install github.com/luqman-v1/mcp-jira@latest
```
*(Binary will be placed in `$GOPATH/bin` or `~/go/bin`)*

### Option 3: Build from Source
```bash
git clone https://github.com/luqman-v1/mcp-jira.git
cd mcp-jira
make install
```

---

## Configuration

### Environment Variables

| Variable | Description | Required | Example |
|---|---|:---:|---|
| `JIRA_URL` | Base Jira Cloud or Server URL | Yes | `https://your-domain.atlassian.net` |
| `JIRA_EMAIL` | Account email address (Jira Cloud Basic Auth) | Cloud only | `user@example.com` |
| `JIRA_TOKEN` | Jira API Token (Cloud) or Personal Access Token (Server/DC) | Yes | `<YOUR_API_TOKEN>` |

> **Note on Jira Cloud**: API tokens can be generated at [Atlassian Account API Tokens](https://id.atlassian.com/manage-profile/security/api-tokens).

---

## MCP Client Setup

### Claude Desktop (`claude_desktop_config.json`)
```json
{
  "mcpServers": {
    "jira": {
      "command": "/path/to/mcp-jira",
      "env": {
        "JIRA_URL": "https://your-domain.atlassian.net",
        "JIRA_EMAIL": "your-email@example.com",
        "JIRA_TOKEN": "YOUR_API_TOKEN"
      }
    }
  }
}
```

### Cursor (`~/.cursor/mcp.json`)
```json
{
  "mcpServers": {
    "jira": {
      "command": "/path/to/mcp-jira",
      "env": {
        "JIRA_URL": "https://your-domain.atlassian.net",
        "JIRA_EMAIL": "your-email@example.com",
        "JIRA_TOKEN": "YOUR_API_TOKEN"
      }
    }
  }
}
```

### Omp Agent (`~/.omp/agent/mcp.json`)
```json
{
  "mcpServers": {
    "mcp-jira": {
      "type": "stdio",
      "command": "/path/to/mcp-jira",
      "env": {
        "JIRA_URL": "https://your-domain.atlassian.net",
        "JIRA_EMAIL": "your-email@example.com",
        "JIRA_TOKEN": "YOUR_API_TOKEN"
      }
    }
  }
}
```

---

## Available Tools

### 1. `get_jira_issue`
Retrieves issue details and converts rich ADF content to clean Markdown.

* **Arguments:**
  * `issue` *(string, required)*: Issue key (e.g. `PROJ-123`) or full Jira browser URL (`https://your-domain.atlassian.net/browse/PROJ-123`).

### 2. `search_jira_issues`
Runs a JQL search query and returns matching tickets in a formatted Markdown table.

* **Arguments:**
  * `jql` *(string, required)*: Jira Query Language expression (e.g. `project = PROJ AND statusCategory != Done ORDER BY updated DESC`).
  * `limit` *(number, optional)*: Maximum number of tickets to return (default: `10`, max: `50`).

### 3. `create_jira_issue`
Creates an issue and returns its key and URL.

* **Arguments:**
  * `project` *(string, required)*: Project key (e.g. `PROJ`).
  * `issue_type` *(string, required)*: Issue type name (`Task`, `Bug`, `Story`, `Sub-task`).
  * `summary` *(string, required)*: One-line title.
  * `description` *(string, optional)*: Body in Jira wiki markup (`h2. Title`, `*bold*`, `{code}`), not Markdown.
  * `priority` *(string, optional)*: Priority name (`High`).
  * `labels` *(string[], optional)*: Labels to set.
  * `assignee_account_id` *(string, optional)*: Jira Cloud account ID, see `search_jira_users`.
  * `parent` *(string, optional)*: Parent issue key or URL. Required for sub-tasks.
  * `custom_fields` *(object, optional)*: Extra fields keyed by field ID, sent as is, e.g. `{"customfield_10001": [{"id": "10100"}]}`. Select fields take `{"id": ...}` or `{"value": ...}`, multi-selects an array of those.

### 4. `update_jira_issue`
Changes the fields you pass and leaves the rest alone. `labels` replaces the whole set, an empty array clears it.

* **Arguments:** `issue` *(required)*, and any of `summary`, `description`, `priority`, `labels`, `assignee_account_id`, `custom_fields`.

### 5. `add_jira_comment`
* **Arguments:** `issue` *(required)*, `body` *(required, wiki markup)*.

### 6. `get_jira_transitions`
Lists the status changes available for an issue right now (ID, transition name, target status).

* **Arguments:** `issue` *(required)*.

### 7. `transition_jira_issue`
Moves an issue to another status. `transition` is a transition ID, a transition name, or the target status name, matched case-insensitively. When the name matches none or more than one, the call fails and lists the valid transitions.

* **Arguments:** `issue` *(required)*, `transition` *(required)*, `comment` *(optional)*.

### 8. `search_jira_users`
Finds users by name or email fragment and returns their account IDs for `assignee_account_id`.

* **Arguments:** `query` *(required)*, `limit` *(optional, default `10`, max `50`)*.

### 9. `get_jira_create_fields`
Lists the fields of the create form for a project and issue type: field ID, whether it is required, type, and the allowed values of select fields. Use it when `create_jira_issue` fails on a required custom field.

* **Arguments:** `project` *(required)*, `issue_type` *(required)*, `field` *(optional field ID, lists every allowed value of that field)*.

> The write tools (3 to 5, 7) need an API token that is allowed to create and edit issues. They are annotated as non-read-only so MCP clients can ask for approval before each call. Assignee handling uses Jira Cloud account IDs.

---

## Development

```bash
# Run unit tests
make test

# Run race detector and vet
make check

# Cross-compile for Darwin, Linux, and Windows
make cross
```

---

## License

This project is licensed under the [MIT License](LICENSE).
