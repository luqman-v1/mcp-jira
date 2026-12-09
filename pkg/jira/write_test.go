package jira_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luqman-v1/mcp-jira/pkg/jira"
)

type recordedRequest struct {
	Method string
	Path   string
	Query  string
	Body   map[string]any
}

// newRecordingServer answers every request with status and body, and appends what it received to the returned slice.
func newRecordingServer(t *testing.T, status int, body string) (*jira.Client, *[]recordedRequest) {
	t.Helper()

	var got []recordedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := recordedRequest{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery}
		raw, _ := io.ReadAll(r.Body)
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &rec.Body); err != nil {
				t.Errorf("request body is not JSON: %v", err)
			}
		}
		got = append(got, rec)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return jira.NewClient(srv.URL, "test@example.com", "secret"), &got
}

func TestClient_CreateIssue(t *testing.T) {
	client, got := newRecordingServer(t, http.StatusCreated, `{"id":"10001","key":"PROJ-7"}`)

	created, err := client.CreateIssue(context.Background(), jira.CreateIssueInput{
		Project:           " proj ",
		IssueType:         "Sub-task",
		Summary:           "Extract helper",
		Description:       "h2. Why",
		Priority:          "Low",
		Labels:            []string{"refactor"},
		AssigneeAccountID: "acc-1",
		ParentKey:         "https://example.atlassian.net/browse/PROJ-3",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if created.Key != "PROJ-7" || !strings.HasSuffix(created.URL, "/browse/PROJ-7") {
		t.Errorf("unexpected created issue: %+v", created)
	}
	if len(*got) != 1 || (*got)[0].Method != http.MethodPost || (*got)[0].Path != "/rest/api/2/issue" {
		t.Fatalf("unexpected request: %+v", *got)
	}
	fields := (*got)[0].Body["fields"].(map[string]any)
	wantFields := map[string]string{"project": "PROJ", "issuetype": "Sub-task", "priority": "Low", "parent": "PROJ-3"}
	for name, want := range wantFields {
		inner := fields[name].(map[string]any)
		if inner["key"] != want && inner["name"] != want {
			t.Errorf("field %s = %v, want %s", name, inner, want)
		}
	}
	if fields["assignee"].(map[string]any)["accountId"] != "acc-1" {
		t.Errorf("assignee = %v", fields["assignee"])
	}
	if fields["summary"] != "Extract helper" || fields["description"] != "h2. Why" {
		t.Errorf("summary/description = %v / %v", fields["summary"], fields["description"])
	}
}

func TestClient_CreateIssue_OmitsEmptyOptionalFields(t *testing.T) {
	client, got := newRecordingServer(t, http.StatusCreated, `{"key":"PROJ-8"}`)

	if _, err := client.CreateIssue(context.Background(), jira.CreateIssueInput{
		Project: "PROJ", IssueType: "Task", Summary: "x",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fields := (*got)[0].Body["fields"].(map[string]any)
	for _, name := range []string{"description", "priority", "labels", "assignee", "parent"} {
		if _, ok := fields[name]; ok {
			t.Errorf("field %s must be omitted, got %v", name, fields[name])
		}
	}
}

func TestClient_CreateIssue_SurfacesJiraValidationErrors(t *testing.T) {
	client, _ := newRecordingServer(t, http.StatusBadRequest,
		`{"errorMessages":["Issue type is required"],"errors":{"priority":"Priority is invalid","assignee":"User not found"}}`)

	_, err := client.CreateIssue(context.Background(), jira.CreateIssueInput{Project: "PROJ", IssueType: "Task", Summary: "x"})
	if err == nil {
		t.Fatal("expected error")
	}

	for _, want := range []string{"HTTP 400", "Issue type is required", "assignee: User not found", "priority: Priority is invalid"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err.Error(), want)
		}
	}
}

func TestClient_UpdateIssue(t *testing.T) {
	t.Run("sends only the set fields", func(t *testing.T) {
		client, got := newRecordingServer(t, http.StatusNoContent, "")
		noLabels := []string{}

		err := client.UpdateIssue(context.Background(), "proj-1", jira.UpdateIssueInput{Labels: &noLabels})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if (*got)[0].Method != http.MethodPut || (*got)[0].Path != "/rest/api/2/issue/PROJ-1" {
			t.Fatalf("unexpected request: %+v", (*got)[0])
		}
		fields := (*got)[0].Body["fields"].(map[string]any)
		if len(fields) != 1 {
			t.Errorf("expected only labels, got %v", fields)
		}
		if labels, ok := fields["labels"].([]any); !ok || len(labels) != 0 {
			t.Errorf("labels must be an empty array to clear them, got %#v", fields["labels"])
		}
	})

	t.Run("rejects an empty update without calling Jira", func(t *testing.T) {
		client, got := newRecordingServer(t, http.StatusNoContent, "")

		if err := client.UpdateIssue(context.Background(), "PROJ-1", jira.UpdateIssueInput{}); err == nil {
			t.Fatal("expected error")
		}
		if len(*got) != 0 {
			t.Errorf("no request expected, got %+v", *got)
		}
	})
}

func TestClient_AddComment(t *testing.T) {
	client, got := newRecordingServer(t, http.StatusCreated, `{"id":"555"}`)

	id, err := client.AddComment(context.Background(), "PROJ-1", "fix deployed")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if id != "555" {
		t.Errorf("comment id = %q", id)
	}
	if (*got)[0].Path != "/rest/api/2/issue/PROJ-1/comment" || (*got)[0].Body["body"] != "fix deployed" {
		t.Errorf("unexpected request: %+v", (*got)[0])
	}
}

const transitionsJSON = `{"transitions":[
	{"id":"11","name":"Start Progress","to":{"name":"In Progress"}},
	{"id":"31","name":"Done","to":{"name":"Done"}},
	{"id":"41","name":"Close","to":{"name":"Done"}}
]}`

// newTransitionServer serves the transitions list on GET and records the POST that performs the move.
func newTransitionServer(t *testing.T) (*jira.Client, *map[string]any) {
	t.Helper()

	var posted map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(transitionsJSON))
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&posted)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	return jira.NewClient(srv.URL, "test@example.com", "secret"), &posted
}

func TestClient_TransitionIssue(t *testing.T) {
	t.Run("matches a transition name case-insensitively and sends the comment", func(t *testing.T) {
		client, posted := newTransitionServer(t)

		moved, err := client.TransitionIssue(context.Background(), "PROJ-1", "start progress", "starting")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if moved.ID != "11" || moved.ToStatus != "In Progress" {
			t.Errorf("unexpected transition: %+v", moved)
		}
		if (*posted)["transition"].(map[string]any)["id"] != "11" {
			t.Errorf("posted transition = %v", (*posted)["transition"])
		}
		comment := (*posted)["update"].(map[string]any)["comment"].([]any)[0].(map[string]any)["add"].(map[string]any)
		if comment["body"] != "starting" {
			t.Errorf("posted comment = %v", comment)
		}
	})

	t.Run("accepts a transition ID and omits an empty comment", func(t *testing.T) {
		client, posted := newTransitionServer(t)

		if _, err := client.TransitionIssue(context.Background(), "PROJ-1", "41", ""); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if (*posted)["transition"].(map[string]any)["id"] != "41" {
			t.Errorf("posted transition = %v", (*posted)["transition"])
		}
		if _, ok := (*posted)["update"]; ok {
			t.Errorf("update must be omitted without a comment, got %v", (*posted)["update"])
		}
	})

	t.Run("refuses an ambiguous target status and lists the options", func(t *testing.T) {
		client, posted := newTransitionServer(t)

		_, err := client.TransitionIssue(context.Background(), "PROJ-1", "Done", "")
		if err == nil {
			t.Fatal("expected error")
		}

		if !strings.Contains(err.Error(), "ambiguous") || !strings.Contains(err.Error(), `41 "Close"`) {
			t.Errorf("unexpected error: %v", err)
		}
		if *posted != nil {
			t.Errorf("nothing must be posted, got %v", *posted)
		}
	})

	t.Run("lists the available transitions when none match", func(t *testing.T) {
		client, _ := newTransitionServer(t)

		_, err := client.TransitionIssue(context.Background(), "PROJ-1", "Reopen", "")
		if err == nil || !strings.Contains(err.Error(), `11 "Start Progress"`) {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestClient_SearchUsers(t *testing.T) {
	client, got := newRecordingServer(t, http.StatusOK,
		`[{"accountId":"acc-1","displayName":"Jane Doe","emailAddress":"jane@example.com","active":true}]`)

	users, err := client.SearchUsers(context.Background(), "jane doe", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if (*got)[0].Path != "/rest/api/2/user/search" || (*got)[0].Query != "query=jane+doe&maxResults=5" {
		t.Errorf("unexpected request: %+v", (*got)[0])
	}
	if len(users) != 1 || users[0].AccountID != "acc-1" || !users[0].Active {
		t.Errorf("unexpected users: %+v", users)
	}
}

func TestClient_GetIssue_RelatedIssues(t *testing.T) {
	client, _ := newRecordingServer(t, http.StatusOK, `{
		"key": "PROJ-2",
		"fields": {
			"summary": "Child",
			"status": {"name": "To Do"},
			"issuetype": {"name": "Task"},
			"priority": {"name": "Low"},
			"labels": ["refactor", "tech-debt"],
			"parent": {"key": "PROJ-1", "fields": {"summary": "Epic", "status": {"name": "In Progress"}}},
			"subtasks": [{"key": "PROJ-3", "fields": {"summary": "Sub", "status": {"name": "Done"}}}],
			"issuelinks": [
				{"type": {"inward": "is blocked by", "outward": "blocks"},
				 "inwardIssue": {"key": "PROJ-4", "fields": {"summary": "Blocker", "status": {"name": "To Do"}}}},
				{"type": {"inward": "is blocked by", "outward": "blocks"},
				 "outwardIssue": {"key": "PROJ-5", "fields": {"summary": "Blocked", "status": {"name": "To Do"}}}}
			]
		}
	}`)

	issue, err := client.GetIssue(context.Background(), "PROJ-2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(issue.Labels) != 2 || issue.Parent == nil || issue.Parent.Key != "PROJ-1" || issue.Parent.Status != "In Progress" {
		t.Errorf("unexpected labels/parent: %v / %+v", issue.Labels, issue.Parent)
	}
	if len(issue.Subtasks) != 1 || issue.Subtasks[0].Status != "Done" {
		t.Errorf("unexpected subtasks: %+v", issue.Subtasks)
	}
	if len(issue.Links) != 2 ||
		issue.Links[0].Relationship != "is blocked by" || issue.Links[0].Issue.Key != "PROJ-4" ||
		issue.Links[1].Relationship != "blocks" || issue.Links[1].Issue.Key != "PROJ-5" {
		t.Errorf("unexpected links: %+v", issue.Links)
	}
}

func TestClient_GetIssue_NotFound(t *testing.T) {
	client, _ := newRecordingServer(t, http.StatusNotFound, `{"errorMessages":["Issue does not exist"]}`)

	_, err := client.GetIssue(context.Background(), "PROJ-404")
	if err == nil || !strings.Contains(err.Error(), "PROJ-404 not found (HTTP 404)") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestClient_CreateIssue_CustomFields(t *testing.T) {
	client, got := newRecordingServer(t, http.StatusCreated, `{"key":"PROJ-9"}`)

	_, err := client.CreateIssue(context.Background(), jira.CreateIssueInput{
		Project: "PROJ", IssueType: "Task", Summary: "x",
		CustomFields: map[string]any{"customfield_10001": map[string]any{"id": "10100"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fields := (*got)[0].Body["fields"].(map[string]any)
	if fields["customfield_10001"].(map[string]any)["id"] != "10100" {
		t.Errorf("custom field not sent as given: %v", fields["customfield_10001"])
	}
	if fields["summary"] != "x" {
		t.Errorf("standard fields must stay: %v", fields)
	}
}

func TestClient_UpdateIssue_OnlyCustomFields(t *testing.T) {
	client, got := newRecordingServer(t, http.StatusNoContent, "")

	err := client.UpdateIssue(context.Background(), "PROJ-1", jira.UpdateIssueInput{
		CustomFields: map[string]any{"customfield_10001": map[string]any{"value": "Core"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(*got) != 1 {
		t.Fatalf("expected one request, got %d", len(*got))
	}
}

func TestClient_GetCreateFields(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/rest/api/2/issue/createmeta/PROJ/issuetypes":
			_, _ = w.Write([]byte(`{"issueTypes":[{"id":"1","name":"Bug"},{"id":"3","name":"Task"}]}`))
		case "/rest/api/2/issue/createmeta/PROJ/issuetypes/3":
			_, _ = w.Write([]byte(`{"fields":[
				{"fieldId":"summary","name":"Summary","required":true,"schema":{"type":"string"}},
				{"fieldId":"customfield_10001","name":"Team","required":true,"schema":{"type":"option"},
				 "allowedValues":[{"id":"10100","value":"Team A"},{"id":"10101","value":"Team B"}]}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	client := jira.NewClient(srv.URL, "test@example.com", "secret")

	fields, err := client.GetCreateFields(context.Background(), "proj", "task")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(fields) != 2 || !fields[1].Required || fields[1].ID != "customfield_10001" {
		t.Fatalf("unexpected fields: %+v", fields)
	}
	if len(fields[1].AllowedValues) != 2 || fields[1].AllowedValues[0].ID != "10100" || fields[1].AllowedValues[0].Label != "Team A" {
		t.Errorf("unexpected allowed values: %+v", fields[1].AllowedValues)
	}

	_, err = client.GetCreateFields(context.Background(), "PROJ", "Epic")
	if err == nil || !strings.Contains(err.Error(), "available: Bug, Task") {
		t.Errorf("unknown issue type must list the available ones, got: %v", err)
	}
}
