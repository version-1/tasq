// Package tools implements the project-bound CLI operations available to Agent.
package tools

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

var ErrInvalid = errors.New("invalid agent tool request")

type request struct {
	operation    string
	id           int64
	dependencies []int64
	flags        []string
}

// Reject duplicate keys (including a second target ID), nulls and unknown
// fields. All operations use a flat object with exact field names.
func parse(data []byte) (request, error) {
	var r request
	if len(data) > 128*1024 || !utf8.Valid(data) || !json.Valid(data) {
		return r, ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if tok, _ := d.Token(); tok != json.Delim('{') {
		return r, ErrInvalid
	}
	var patch entity.UpdateIssueInput
	comment := entity.CreateCommentInput{Author: "codex"}
	fields := map[string]any{
		"operation": &r.operation, "issueId": &r.id,
		"title": &patch.Title, "description": &patch.Description, "status": &patch.Status,
		"priority": &patch.Priority, "assignee": &patch.Assignee, "dependency_ids": &patch.DependencyIDs,
		"body": &comment.Body, "type": &comment.Type,
	}
	seen := map[string]bool{}
	for d.More() {
		tok, _ := d.Token()
		key := tok.(string)
		var raw json.RawMessage
		if fields[key] == nil || seen[key] || d.Decode(&raw) != nil || string(raw) == "null" || json.Unmarshal(raw, fields[key]) != nil {
			return r, ErrInvalid
		}
		seen[key] = true
	}
	targetsIssue := false
	switch r.operation {
	case "project.get", "issue.list":
	case "issue.get", "comment.list":
		targetsIssue = true
	case "comment.add":
		targetsIssue = true
		comment.IssueID = r.id
		normalized, err := entity.NormalizeCreateComment(comment)
		if err != nil {
			return r, ErrInvalid
		}
		r.flags = []string{"--author=codex", "--type=" + string(normalized.Type), "--body=" + comment.Body}
		delete(seen, "body")
		delete(seen, "type")
	case "issue.create", "issue.update":
		targetsIssue = r.operation == "issue.update"
		if !targetsIssue && patch.Title == nil {
			return r, ErrInvalid
		}
		if err := r.issueFlags(patch); err != nil {
			return r, err
		}
		for _, k := range []string{"title", "description", "status", "priority", "assignee", "dependency_ids"} {
			delete(seen, k)
		}
	default:
		return r, ErrInvalid
	}
	if targetsIssue != seen["issueId"] || (targetsIssue && r.id <= 0) {
		return r, ErrInvalid
	}
	delete(seen, "operation")
	delete(seen, "issueId")
	if len(seen) != 0 {
		return r, ErrInvalid
	}
	for _, flag := range r.flags {
		if strings.ContainsRune(flag, 0) {
			return r, ErrInvalid
		}
	}
	return r, nil
}

// The CLI scans every argv element for global options. Never separate
// untrusted values from their flag names.
func (r *request) issueFlags(patch entity.UpdateIssueInput) error {
	if _, err := entity.NormalizeUpdateIssue(patch); err != nil {
		return ErrInvalid
	}
	if patch.Title != nil {
		r.flags = append(r.flags, "--title="+*patch.Title)
	}
	if patch.Description != nil {
		r.flags = append(r.flags, "--description="+*patch.Description)
	}
	if patch.Status != nil {
		r.flags = append(r.flags, "--status="+string(*patch.Status))
	}
	if patch.Priority != nil {
		r.flags = append(r.flags, "--priority="+string(*patch.Priority))
	}
	if patch.Assignee != nil {
		r.flags = append(r.flags, "--assignee="+*patch.Assignee)
	}
	if patch.DependencyIDs != nil {
		r.dependencies = *patch.DependencyIDs
		var ids []string
		for _, id := range r.dependencies {
			if id == r.id {
				return ErrInvalid
			}
			ids = append(ids, decimal(id))
		}
		if len(ids) > 0 {
			r.flags = append(r.flags, "--dependency="+strings.Join(ids, ","))
		} else if r.operation == "issue.update" {
			r.flags = append(r.flags, "--clear-dependencies")
		}
	}
	if len(r.flags) == 0 {
		return ErrInvalid
	}
	return nil
}

func decimal(id int64) string { return strconv.FormatInt(id, 10) }
