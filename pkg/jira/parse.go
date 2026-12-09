package jira

func toIssueRef(raw rawIssueLite) IssueRef {
	return IssueRef{
		Key:     raw.Key,
		Summary: raw.Fields.Summary,
		Status:  raw.Fields.Status.Name,
	}
}

func parseSubtasks(raw []rawIssueLite) []IssueRef {
	refs := make([]IssueRef, 0, len(raw))
	for _, r := range raw {
		refs = append(refs, toIssueRef(r))
	}

	return refs
}

// parseLinks phrases each link from the viewpoint of the fetched issue: an inwardIssue entry means the other issue
// relates to this one by the type's inward phrase (e.g. "is blocked by").
func parseLinks(raw []rawIssueLink) []IssueLink {
	links := make([]IssueLink, 0, len(raw))
	for _, l := range raw {
		switch {
		case l.InwardIssue != nil:
			links = append(links, IssueLink{Relationship: l.Type.Inward, Issue: toIssueRef(*l.InwardIssue)})
		case l.OutwardIssue != nil:
			links = append(links, IssueLink{Relationship: l.Type.Outward, Issue: toIssueRef(*l.OutwardIssue)})
		}
	}

	return links
}
