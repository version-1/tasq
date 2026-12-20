package tq

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

const workflowFileName = "WORKFLOW.md"

type projectAddResult struct {
	Project entity.Project `json:"project"`
}

type projectCheckResult struct {
	Passed bool   `json:"passed"`
	Reason string `json:"reason"`
}

type projectCheckItem struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason"`
}

func (a app) projectList(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("project list")
	all := fs.Bool("all", false, "include archived")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return usageError("usage: tq project list [--all]")
	}
	projects, err := a.client.projects(ctx, *all)
	if err != nil {
		return err
	}
	return writeProjects(a.stdout, cfg.output, projects)
}

func (a app) projectRemove(ctx context.Context, args []string, cfg config) error {
	if len(args) > 0 && (args[0] == "help" || args[0] == "-help" || args[0] == "--help") {
		printProjectRemoveHelp(a.stdout)
		return nil
	}
	fs := newFlagSet("project remove")
	yes := fs.Bool("y", false, "remove without confirmation")
	if err := fs.Parse(args); err != nil {
		return usageError("%s", err)
	}
	if fs.NArg() != 1 {
		return usageError("usage: tq project remove [-y] <project-key>")
	}
	project, err := a.projectByKey(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	if project.Remote != "" {
		return a.confirmAction(ctx, cfg, project, "archive", *yes)
	}
	if !*yes {
		ok, err := a.confirmProjectRemoval(project)
		if err != nil {
			return err
		}
		if !ok {
			return writeFaintMessage(a.stdout, "Project removal cancelled")
		}
	}
	if err := a.client.deleteProject(ctx, project.ID); err != nil {
		return err
	}
	if cfg.output == "json" {
		return writeJSON(a.stdout, map[string]any{"removed": true, "project": project})
	}
	return writeProjectRemoved(a.stdout, project.Key)
}

func (a app) confirmProjectRemoval(project entity.Project) (bool, error) {
	if err := writeProjectRemovalConfirmation(a.stdout, project); err != nil {
		return false, err
	}
	line, err := bufio.NewReader(a.stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("read confirmation: %w", err)
	}
	return strings.TrimSpace(line) == project.Key, nil
}

func (a app) workflowRemove(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("workflow remove")
	projectKey := fs.String("project", "", "project key")
	if err := fs.Parse(args); err != nil {
		return usageError("%s", err)
	}
	if fs.NArg() != 0 {
		return usageError("workflow remove does not accept positional arguments")
	}
	if *projectKey == "" {
		return usageError("project is required")
	}
	project, err := a.projectByKey(ctx, *projectKey)
	if err != nil {
		return err
	}
	if err := a.client.deleteProjectWorkflow(ctx, project.ID); err != nil {
		return err
	}
	if cfg.output == "json" {
		return writeJSON(a.stdout, map[string]any{"removed": true, "project": project})
	}
	return writeWorkflowOverrideRemoved(a.stdout, project.Key)
}

func (a app) workflowAdd(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("workflow add")
	projectKey := fs.String("project", "", "project key")
	filePath := fs.String("file", "", "workflow file path")
	body := fs.String("body", "", "workflow content")
	if err := fs.Parse(args); err != nil {
		return usageError("%s", err)
	}
	if fs.NArg() != 0 {
		return usageError("workflow add does not accept positional arguments")
	}
	if *projectKey == "" {
		return usageError("project is required")
	}
	if (*filePath == "" && *body == "") || (*filePath != "" && *body != "") {
		return usageError("exactly one of file or body is required")
	}

	content := *body
	if *filePath != "" {
		read, err := os.ReadFile(*filePath)
		if err != nil {
			return fmt.Errorf("read workflow file: %w", err)
		}
		content = string(read)
	}

	parsed, err := parseWorkflowAddContent(content)
	if err != nil {
		return err
	}
	project, err := a.projectByKey(ctx, *projectKey)
	if err != nil {
		return err
	}
	workflow, err := a.client.upsertProjectWorkflow(ctx, project.ID, upsertProjectWorkflowInput{
		Frontmatter: parsed.Frontmatter,
		Body:        parsed.Body,
		Checksum:    parsed.Checksum,
	})
	if err != nil {
		return err
	}
	return writeWorkflowAddResult(a.stdout, cfg.output, project, workflow)
}

func (a app) projectCheck(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("project check")
	key := fs.String("project", "", "project slug")
	if err := fs.Parse(args); err != nil || fs.NArg() > 1 || fs.NArg() == 1 && *key != "" {
		return usageError("usage: tq project check [project-key]")
	}
	if fs.NArg() == 1 {
		*key = fs.Arg(0)
	}
	project, err := a.resolveProject(ctx, *key, false)
	if err == errNoProject {
		cwd, wdErr := os.Getwd()
		if wdErr != nil {
			return wdErr
		}
		projects, listErr := a.client.listProjects(ctx)
		if listErr != nil {
			return listErr
		}
		for _, legacy := range projects {
			if legacy.Remote == "" && filepath.Clean(legacy.Location) == cwd {
				project, err = legacy, nil
				break
			}
		}
	}
	if err != nil {
		return err
	}

	if project.Remote != "" {
		return a.showManaged(cfg, project)
	}
	workflowPath := filepath.Join(project.Location, workflowFileName)
	workflowContent, readErr := os.ReadFile(workflowPath)
	items := []projectCheckItem{
		checkWorkflowExists(readErr),
	}
	if readErr == nil {
		items = append(items, checkWorkflowFrontMatter(workflowContent))
		apiResult, err := a.client.checkProject(ctx, project.ID, string(workflowContent))
		if err != nil {
			return err
		}
		items = append(items, projectCheckItem{Name: "api.tq_usage", Passed: apiResult.Passed, Reason: apiResult.Reason})
	} else {
		items = append(items, projectCheckItem{Name: "workflow.front_matter", Passed: false, Reason: "WORKFLOW.md is missing"})
		items = append(items, projectCheckItem{Name: "api.tq_usage", Passed: false, Reason: "WORKFLOW.md is missing"})
	}
	if err := writeProjectCheckItems(a.stdout, cfg.output, items); err != nil {
		return err
	}
	for _, item := range items {
		if !item.Passed {
			return cliError{message: "project check failed", code: 1}
		}
	}
	return nil
}

func (a app) projectByKey(ctx context.Context, key string) (entity.Project, error) {
	projects, err := a.client.listProjects(ctx)
	if err != nil {
		return entity.Project{}, err
	}
	for _, project := range projects {
		if project.Key == key {
			return project, nil
		}
	}
	return entity.Project{}, cliError{message: "project not found", code: 1}
}

var invalidKeyChars = regexp.MustCompile(`[^a-z0-9]+`)
