package main

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestUpdateInputFromArgs(t *testing.T) {
	build := func(args map[string]any) mcp.CallToolRequest {
		var req mcp.CallToolRequest
		req.Params.Arguments = args
		return req
	}

	t.Run("absent arguments stay untouched", func(t *testing.T) {
		req := build(map[string]any{"issue": "PROJ-1"})

		if !updateInputFromArgs(req.GetArguments(), req).IsEmpty() {
			t.Error("expected an empty update")
		}
	})

	t.Run("an empty description and an empty label list are written deliberately", func(t *testing.T) {
		req := build(map[string]any{"issue": "PROJ-1", "description": "", "labels": []any{}})

		input := updateInputFromArgs(req.GetArguments(), req)

		if input.Description == nil || *input.Description != "" {
			t.Errorf("description = %v, want pointer to empty string", input.Description)
		}
		if input.Labels == nil || len(*input.Labels) != 0 {
			t.Errorf("labels = %v, want pointer to empty slice", input.Labels)
		}
		if input.Summary != nil || input.Priority != nil || input.AssigneeAccountID != nil {
			t.Errorf("unset fields must stay nil: %+v", input)
		}
	})

	t.Run("set values are carried over", func(t *testing.T) {
		req := build(map[string]any{"summary": "New", "priority": "High", "assignee_account_id": "acc-1", "labels": []any{"a", "b"}})

		input := updateInputFromArgs(req.GetArguments(), req)

		if *input.Summary != "New" || *input.Priority != "High" || *input.AssigneeAccountID != "acc-1" {
			t.Errorf("unexpected input: %+v", input)
		}
		if len(*input.Labels) != 2 {
			t.Errorf("labels = %v", *input.Labels)
		}
	})
}
