package tools

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

var ErrDenied = errors.New("agent tool operation could not be verified")

type Executor struct {
	projectID int64
	run       func(context.Context, ...string) ([]byte, error)
}

// New binds a Task's numeric owner and trusted service configuration once.
// Neither the installation directory nor the tracker URL comes from tool input.
func New(projectID int64, binDir, trackerURL string, development bool) (*Executor, error) {
	u, err := url.Parse(trackerURL)
	if projectID <= 0 || !filepath.IsAbs(binDir) || err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, ErrInvalid
	}
	name := "tq"
	if development {
		name = "tqdev"
	}
	path := filepath.Join(binDir, name)
	return &Executor{projectID: projectID, run: func(ctx context.Context, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, path, append([]string{"--api-url=" + trackerURL, "--output=json"}, args...)...)
		cmd.Env = []string{}
		return cmd.Output()
	}}, nil
}

type project struct {
	ID          int64  `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (e *Executor) read(ctx context.Context, out any, args ...string) error {
	data, err := e.run(ctx, args...)
	if err != nil || json.Unmarshal(data, out) != nil {
		return ErrDenied
	}
	return nil
}

// ProjectExists distinguishes a missing Project from a failed CLI lookup.
func (e *Executor) ProjectExists(ctx context.Context) (bool, error) {
	p, err := e.lookup(ctx)
	return p.ID != 0, err
}

func (e *Executor) owner(ctx context.Context) (project, error) {
	p, err := e.lookup(ctx)
	if err != nil || p.ID == 0 {
		return project{}, ErrDenied
	}
	return p, nil
}

// The CLI resolves --project by first matching key, so ambiguous keys fail closed.
func (e *Executor) lookup(ctx context.Context) (project, error) {
	var projects []project
	if err := e.read(ctx, &projects, "project", "list"); err != nil {
		return project{}, err
	}
	var p project
	keys := map[string]bool{}
	for _, candidate := range projects {
		if candidate.ID <= 0 || keys[candidate.Key] {
			return project{}, ErrDenied
		}
		keys[candidate.Key] = true
		if candidate.ID == e.projectID {
			if p.ID != 0 {
				return project{}, ErrDenied
			}
			p = candidate
		}
	}
	if projects == nil {
		return project{}, ErrDenied
	}
	if p.ID == 0 {
		return project{}, nil
	}
	if _, err := entity.NormalizeUpdateProject(entity.UpdateProjectInput{Key: &p.Key}); err != nil {
		return project{}, ErrDenied
	}
	return p, nil
}

func (p project) owns(i entity.Issue) bool {
	return i.ID > 0 && i.ProjectID == p.ID && i.ProjectKey == p.Key
}

// Execute accepts a single flat JSON object. Raw output and subprocess errors
// never cross the tool boundary.
func (e *Executor) Execute(ctx context.Context, input []byte) (json.RawMessage, error) {
	r, err := parse(input)
	if err != nil {
		return nil, err
	}
	p, err := e.owner(ctx)
	if err != nil {
		return nil, err
	}
	switch r.operation {
	case "project.get":
		return json.Marshal(p)
	case "issue.list":
		return e.list(ctx, p)
	}
	checked := map[int64]bool{}
	var target entity.Issue
	if r.id != 0 {
		if err := e.get(ctx, p, r.id, &target); err != nil {
			return nil, err
		}
		checked[r.id] = true
	}
	for _, id := range slices.Concat(target.DependencyIDs, r.dependencies) {
		if !checked[id] {
			if err := e.get(ctx, p, id, &entity.Issue{}); err != nil {
				return nil, err
			}
			checked[id] = true
		}
	}
	switch r.operation {
	case "issue.get":
		return json.Marshal(target)
	case "issue.create", "issue.update":
		return e.writeIssue(ctx, p, r, checked)
	case "comment.list", "comment.add":
		return e.comments(ctx, r)
	default:
		return nil, ErrInvalid
	}
}

func (e *Executor) get(ctx context.Context, p project, id int64, i *entity.Issue) error {
	if id <= 0 || e.read(ctx, i, "issue", "get", decimal(id)) != nil || i.ID != id || !p.owns(*i) {
		return ErrDenied
	}
	return nil
}

func (e *Executor) list(ctx context.Context, p project) (json.RawMessage, error) {
	var issues []entity.Issue
	if err := e.read(ctx, &issues, "issue", "list", "--project="+p.Key); err != nil {
		return nil, err
	}
	ids := map[int64]bool{}
	for _, i := range issues {
		if !p.owns(i) || ids[i.ID] {
			return nil, ErrDenied
		}
		ids[i.ID] = true
	}
	for _, i := range issues {
		for _, id := range i.DependencyIDs {
			if !ids[id] {
				return nil, ErrDenied
			}
		}
	}
	if issues == nil {
		issues = []entity.Issue{}
	}
	return json.Marshal(issues)
}

func (e *Executor) writeIssue(ctx context.Context, p project, r request, checked map[int64]bool) (json.RawMessage, error) {
	args := []string{"issue", "create", "--project=" + p.Key}
	if r.operation == "issue.update" {
		args = []string{"issue", "update", decimal(r.id)}
	}
	var i entity.Issue
	if e.read(ctx, &i, append(args, r.flags...)...) != nil || !p.owns(i) || (r.id != 0 && i.ID != r.id) {
		return nil, ErrDenied
	}
	for _, id := range i.DependencyIDs {
		if !checked[id] || id == i.ID {
			return nil, ErrDenied
		}
	}
	return json.Marshal(i)
}

func (e *Executor) comments(ctx context.Context, r request) (json.RawMessage, error) {
	if r.operation == "comment.add" {
		var c entity.Comment
		args := append([]string{"comment", "add", decimal(r.id)}, r.flags...)
		if e.read(ctx, &c, args...) != nil || c.ID <= 0 || c.IssueID != r.id {
			return nil, ErrDenied
		}
		return json.Marshal(c)
	}
	var comments []entity.Comment
	if e.read(ctx, &comments, "comment", "list", decimal(r.id)) != nil || comments == nil {
		return nil, ErrDenied
	}
	for _, c := range comments {
		if c.ID <= 0 || c.IssueID != r.id {
			return nil, ErrDenied
		}
	}
	return json.Marshal(comments)
}

// ProjectID identifies the trusted owner bound at construction.
func (e *Executor) ProjectID() int64 { return e.projectID }
