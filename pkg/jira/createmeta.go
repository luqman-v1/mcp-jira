package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// GetCreateFields lists the fields Jira accepts when creating an issue of the given type, with the required ones
// flagged. Use it to find custom fields a project insists on (e.g. a team picker).
func (c *Client) GetCreateFields(ctx context.Context, project, issueType string) ([]FieldMeta, error) {
	project = strings.ToUpper(strings.TrimSpace(project))
	base := "/rest/api/2/issue/createmeta/" + url.PathEscape(project) + "/issuetypes"

	var types struct {
		IssueTypes []rawIssueTypeMeta `json:"issueTypes"`
		Values     []rawIssueTypeMeta `json:"values"`
	}
	if err := c.do(ctx, http.MethodGet, base+"?maxResults=100", nil, &types); err != nil {
		return nil, fmt.Errorf("get issue types of %s: %w", project, err)
	}

	typeID, err := findIssueTypeID(append(types.IssueTypes, types.Values...), issueType)
	if err != nil {
		return nil, fmt.Errorf("project %s: %w", project, err)
	}

	var meta struct {
		Fields []rawFieldMeta `json:"fields"`
		Values []rawFieldMeta `json:"values"`
	}
	if err := c.do(ctx, http.MethodGet, base+"/"+url.PathEscape(typeID)+"?maxResults=200", nil, &meta); err != nil {
		return nil, fmt.Errorf("get create fields of %s %s: %w", project, issueType, err)
	}

	raw := append(meta.Fields, meta.Values...)
	fields := make([]FieldMeta, 0, len(raw))
	for _, f := range raw {
		fields = append(fields, f.toFieldMeta())
	}

	return fields, nil
}

func findIssueTypeID(types []rawIssueTypeMeta, name string) (string, error) {
	names := make([]string, 0, len(types))
	for _, t := range types {
		if strings.EqualFold(t.Name, strings.TrimSpace(name)) {
			return t.ID, nil
		}
		names = append(names, t.Name)
	}

	return "", fmt.Errorf("no issue type %q, available: %s", name, strings.Join(names, ", "))
}

type rawIssueTypeMeta struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type rawFieldMeta struct {
	FieldID  string `json:"fieldId"`
	Key      string `json:"key"`
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Schema   struct {
		Type string `json:"type"`
	} `json:"schema"`
	AllowedValues []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"allowedValues"`
}

func (f rawFieldMeta) toFieldMeta() FieldMeta {
	meta := FieldMeta{ID: f.FieldID, Name: f.Name, Required: f.Required, Type: f.Schema.Type}
	if meta.ID == "" {
		meta.ID = f.Key
	}
	for _, v := range f.AllowedValues {
		label := v.Name
		if label == "" {
			label = v.Value
		}
		meta.AllowedValues = append(meta.AllowedValues, AllowedValue{ID: v.ID, Label: label})
	}

	return meta
}
