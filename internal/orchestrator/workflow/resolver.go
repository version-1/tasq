package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

type ProjectWorkflowClient interface {
	ProjectSettings(context.Context, int64) (entity.SettingsView, error)
	Project(ctx context.Context, id int64) (entity.Project, error)
	Workflow(ctx context.Context, projectID int64) (entity.ProjectWorkflow, bool, error)
}

type Resolver struct {
	client   ProjectWorkflowClient
	fallback Definition
}

func NewResolver(client ProjectWorkflowClient, fallback Definition) *Resolver {
	return &Resolver{client: client, fallback: fallback}
}

func (r *Resolver) Resolve(ctx context.Context, projectID int64) (Definition, error) {
	if r.client == nil {
		return Definition{}, fmt.Errorf("workflow resolver client is required")
	}
	project, err := r.client.Project(ctx, projectID)
	if err != nil {
		return Definition{}, fmt.Errorf("fetch project %d: %w", projectID, err)
	}
	if project.Remote != "" {
		view, err := r.client.ProjectSettings(ctx, projectID)
		if err != nil {
			return Definition{}, err
		}
		return FromSettings(r.fallback, view.Effective)
	}
	stored, found, err := r.client.Workflow(ctx, projectID)
	if err != nil {
		return Definition{}, fmt.Errorf("fetch stored workflow for project %d: %w", projectID, err)
	}
	if found {
		return parseStoredWorkflow(project, stored)
	}
	return r.fallback, nil
}

func parseStoredWorkflow(project entity.Project, stored entity.ProjectWorkflow) (Definition, error) {
	workflowDir := project.Location
	if workflowDir == "" {
		workflowDir = "."
	}
	path := filepath.Join(workflowDir, "stored-workflow")
	raw := []byte(stored.Body)
	if len(stored.Frontmatter) > 0 {
		frontmatter, err := json.Marshal(stored.Frontmatter)
		if err != nil {
			return Definition{}, fmt.Errorf("encode stored workflow frontmatter for project %d: %w", project.ID, err)
		}
		raw = []byte("---\n" + string(frontmatter) + "\n---\n" + stored.Body)
	}
	definition, err := ParseDefinition(path, raw, workflowDir)
	if err != nil {
		return Definition{}, fmt.Errorf("parse stored workflow for project %d: %w", project.ID, err)
	}
	return definition, nil
}

func FromSettings(d Definition, s entity.Settings) (Definition, error) {
	c := &d.Config
	var prompt string
	for k, v := range map[string]any{
		"model":                 &c.Model,
		"reasoning_effort":      &c.ReasoningEffort,
		"prompt":                &prompt,
		"max_concurrent_agents": &c.MaxConcurrentRuns,
		"after_create":          &c.HookAfterCreate,
		"before_run":            &c.HookBeforeRun,
		"after_run":             &c.HookAfterRun,
		"before_remove":         &c.HookBeforeRemove,
	} {
		if string(s[k]) == "null" || json.Unmarshal(s[k], v) != nil {
			return Definition{}, fmt.Errorf("invalid setting %s", k)
		}
	}
	if c.MaxConcurrentRuns <= 0 {
		return Definition{}, fmt.Errorf("invalid max_concurrent_agents")
	}
	if prompt != "" {
		d.PromptTemplate = prompt
	}
	for k, v := range map[string]*time.Duration{
		"read_timeout_ms":  &c.CodexReadTimeout,
		"turn_timeout_ms":  &c.CodexTurnTimeout,
		"stall_timeout_ms": &c.StallTimeout,
		"hook_timeout_ms":  &c.HookTimeout,
	} {
		var ms int32
		if string(s[k]) == "null" || json.Unmarshal(s[k], &ms) != nil || (ms <= 0 && k != "stall_timeout_ms") {
			return Definition{}, fmt.Errorf("invalid setting %s", k)
		}
		*v = time.Duration(ms) * time.Millisecond
	}
	return d, nil
}
