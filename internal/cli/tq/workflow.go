package tq

import (
	"context"
	"fmt"
	"io"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"gopkg.in/yaml.v3"
)

type workflowShowResult struct {
	Project entity.Project     `json:"project"`
	Source  workflowShowSource `json:"source"`
	Content string             `json:"content"`
}

type workflowShowSource struct {
	Type      string `json:"type"`
	ProjectID int64  `json:"projectId,omitempty"`
}

func (a app) workflowShow(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("workflow show")
	projectKey := fs.String("project", "", "project key")
	jsonOutput := fs.Bool("json", false, "output structured JSON")
	if err := fs.Parse(args); err != nil {
		return usageError("%s", err)
	}
	if fs.NArg() != 0 {
		return usageError("workflow show does not accept positional arguments")
	}
	if *projectKey == "" {
		return usageError("project is required")
	}

	project, err := a.projectByKey(ctx, *projectKey)
	if err != nil {
		return err
	}
	result, err := a.resolveWorkflow(ctx, project)
	if err != nil {
		return err
	}
	if *jsonOutput || cfg.output == "json" {
		return writeJSON(a.stdout, result)
	}
	return writeWorkflowShow(a.stdout, result)
}

func (a app) resolveWorkflow(ctx context.Context, project entity.Project) (workflowShowResult, error) {
	dbWorkflow, found, err := a.client.projectWorkflow(ctx, project.ID)
	if err != nil {
		return workflowShowResult{}, err
	}
	if found {
		content, err := formatStoredWorkflow(dbWorkflow)
		if err != nil {
			return workflowShowResult{}, err
		}
		return workflowShowResult{
			Project: project,
			Source:  workflowShowSource{Type: "db", ProjectID: project.ID},
			Content: content,
		}, nil
	}

	return workflowShowResult{}, cliError{message: "workflow not found", code: 1}
}

func formatStoredWorkflow(workflow entity.ProjectWorkflow) (string, error) {
	if len(workflow.Frontmatter) == 0 {
		return workflow.Body, nil
	}
	frontmatter, err := yaml.Marshal(workflow.Frontmatter)
	if err != nil {
		return "", fmt.Errorf("format workflow front matter: %w", err)
	}
	return "---\n" + string(frontmatter) + "---\n" + workflow.Body, nil
}

func writeWorkflowShow(w io.Writer, result workflowShowResult) error {
	if _, err := fmt.Fprintf(w, "# Source: db (project %s, id %d)\n\n", result.Project.Key, result.Source.ProjectID); err != nil {
		return err
	}
	_, err := io.WriteString(w, result.Content)
	return err
}
