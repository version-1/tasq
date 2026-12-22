package tq

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tqconfig "github.com/version-1/tasq/internal/config"
	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/managed"
)

func projectFlag(fs *flag.FlagSet) *string {
	var key string
	fs.Func("project", "project slug", func(value string) error {
		if strings.TrimSpace(value) == "" {
			return errors.New("project slug cannot be empty")
		}
		key = value
		return nil
	})
	return &key
}

// Inspect the requested checkout even when invoked from another repository's hook.
func checkoutGit(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", dir, "-c", "core.fsmonitor=false"}, args...)...)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "LC_ALL=C", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
	return cmd
}

func origin(ctx context.Context, dir string) (string, error) {
	cmd := checkoutGit(ctx, dir, "config", "--local", "--get", "remote.origin.url")
	out, err := cmd.Output()
	if err == nil {
		return strings.TrimSuffix(string(out), "\n"), nil
	}
	// Only an absent key or a directory outside Git permits saved selection.
	var exit *exec.ExitError
	if errors.As(err, &exit) && (exit.ExitCode() == 1 && len(exit.Stderr) == 0 || strings.TrimSpace(string(exit.Stderr)) == "fatal: --local can only be used inside a git repository") {
		return "", nil
	}
	// Git diagnostics may include credentials from the repository configuration.
	return "", errors.New("cannot read Git origin; check Git and repository configuration")
}

func (a app) projectAdd(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("project add")
	slug := fs.String("slug", "", "project slug")
	base := fs.String("base", "", "base branch")
	source := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		source = args[0]
		args = args[1:]
	}
	if err := fs.Parse(args); err != nil || fs.NArg() > 1 {
		return usageError("usage: tq project add [URL|path] [--slug KEY] [--base BRANCH]")
	}
	remote := source
	if fs.NArg() == 1 {
		if source != "" {
			return usageError("specify one repository")
		}
		remote = fs.Arg(0)
	}
	if remote == "" {
		remote = "."
	}
	if _, err := managed.Repository(remote); err != nil {
		if strings.Contains(remote, "://") {
			return usageError("%s", err)
		}
		remote, err = origin(ctx, remote)
		if err != nil {
			return err
		}
		if remote == "" {
			return usageError("cannot resolve repository origin")
		}
	}
	name, err := managed.Repository(remote)
	if err != nil {
		return usageError("%s", err)
	}
	if *slug == "" {
		*slug = kebabKey(name)
	}
	if *slug == "" {
		return usageError("specify --slug")
	}
	projects, err := a.client.projects(ctx, true)
	if err != nil {
		return err
	}
	for _, p := range projects {
		if p.Remote == remote {
			fmt.Fprintf(a.stderr, "Warning: remote already registered as %s\n", p.Key)
		}
		if p.Key == *slug {
			return usageError("project slug already exists; specify another --slug")
		}
	}
	p, err := a.client.createProject(ctx, entity.CreateProjectInput{Remote: remote, Name: name, Key: *slug, Base: *base})
	if err != nil {
		return err
	}
	return a.showManaged(cfg, p)
}

var errNoProject = usageError("project is required")

func (a app) resolveProject(ctx context.Context, key string, all bool) (entity.Project, error) {
	projects, err := a.client.projects(ctx, all)
	if err != nil {
		return entity.Project{}, err
	}
	if key == "" {
		if len(projects) == 0 {
			return entity.Project{}, errNoProject
		}
		key, err = a.inferProject(ctx, projects)
		if err != nil {
			return entity.Project{}, err
		}
	}
	for _, p := range projects {
		if p.Key == key {
			return p, nil
		}
	}
	return entity.Project{}, fmt.Errorf("project %q not found", key)
}

func (a app) inferProject(ctx context.Context, projects []entity.Project) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	var view entity.SettingsView
	if err := a.client.do(ctx, "GET", "/api/v1/settings", nil, &view); err != nil {
		return "", err
	}
	var root string
	if err := json.Unmarshal(view.Effective["managed_root"], &root); err != nil || !filepath.IsAbs(root) {
		return "", errors.New("invalid managed_root")
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, cwd)
	if err == nil && filepath.IsLocal(rel) && rel != "." {
		slug, _, _ := strings.Cut(rel, string(filepath.Separator))
		return slug, nil
	}
	remote, err := origin(ctx, cwd)
	if err != nil {
		return "", err
	}
	match := ""
	for _, p := range projects {
		if remote != "" && p.Remote == remote {
			if match != "" {
				return "", usageError("multiple projects match origin; specify --project")
			}
			match = p.Key
		}
	}
	if match != "" {
		return match, nil
	}
	state, err := tqconfig.ReadState()
	if err != nil {
		return "", err
	}
	if state.SelectedProject == "" {
		return "", errNoProject
	}
	return state.SelectedProject, nil
}

func (a app) managedCommand(ctx context.Context, action string, args []string, cfg config) error {
	fs := newFlagSet("project " + action)
	key := projectFlag(fs)
	var yes, global bool
	var patch string
	if action == "purge" {
		fs.BoolVar(&yes, "y", false, "skip confirmation")
	}
	if action == "settings" {
		fs.BoolVar(&global, "global", false, "global settings")
		fs.StringVar(&patch, "patch", "", "JSON object")
	}
	if err := fs.Parse(args); err != nil {
		return usageError("%s", err)
	}
	if fs.NArg() > 1 || (fs.NArg() == 1 && *key != "") {
		return usageError("specify one project")
	}
	if fs.NArg() == 1 {
		if fs.Arg(0) == "" {
			return usageError("project slug cannot be empty")
		}
		*key = fs.Arg(0)
	}
	if global {
		if *key != "" {
			return usageError("--global cannot select a project")
		}
		return a.settings(ctx, cfg, "/api/v1/settings", patch)
	}
	if *key == "" && (action == "use" || action == "purge" || action == "restore") {
		return usageError("specify a project slug")
	}
	p, err := a.resolveProject(ctx, *key, action == "restore" || action == "purge" || action == "status" && *key != "")
	if err != nil {
		return err
	}
	if p.Remote == "" {
		return usageError("managed project required")
	}
	switch action {
	case "use":
		err = tqconfig.UpdateState(func(s *tqconfig.State) error { s.SelectedProject = p.Key; return nil })
		if err != nil {
			return err
		}
	case "status":
	case "settings":
		return a.settings(ctx, cfg, fmt.Sprintf("/api/v1/projects/%d/settings", p.ID), patch)
	case "purge":
		return a.confirmAction(ctx, cfg, p, action, yes)
	default:
		return a.requestAction(ctx, cfg, p, action)
	}
	return a.showManaged(cfg, p)
}

func (a app) confirmAction(ctx context.Context, cfg config, p entity.Project, action string, yes bool) error {
	if !yes {
		if action == "purge" {
			fmt.Fprintln(a.stderr, "Purge permanently deletes all project data.")
		}
		fmt.Fprintf(a.stderr, "%s project %s. Type the slug to confirm: ", action, p.Key)
		line, err := bufio.NewReader(a.stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if strings.TrimSpace(line) != p.Key {
			return errors.New("operation cancelled")
		}
	}
	return a.requestAction(ctx, cfg, p, action)
}

func (a app) requestAction(ctx context.Context, cfg config, p entity.Project, action string) error {
	var result entity.Project
	err := a.client.do(ctx, "POST", fmt.Sprintf("/api/v1/projects/%d/operations", p.ID), entity.ProjectAction{Action: action, Revision: p.Revision}, &result)
	if err != nil {
		return err
	}
	return a.showManaged(cfg, result)
}

func (a app) showManaged(cfg config, p entity.Project) error {
	return writeProjectAddResult(a.stdout, cfg.output, projectAddResult{Project: p})
}

func (a app) settings(ctx context.Context, cfg config, path, patch string) error {
	var view entity.SettingsView
	var err error
	if patch == "" {
		err = a.client.do(ctx, "GET", path, nil, &view)
	} else {
		var input entity.Settings
		if json.Unmarshal([]byte(patch), &input) != nil || input == nil {
			return usageError("--patch requires a JSON object")
		}
		err = a.client.do(ctx, "PATCH", path, input, &view)
	}
	if err != nil {
		return err
	}
	if cfg.output == "json" {
		return writeJSON(a.stdout, view)
	}
	fmt.Fprintln(a.stdout, "Overrides:")
	if err := writeJSON(a.stdout, view.Overrides); err != nil {
		return err
	}
	fmt.Fprintln(a.stdout, "Effective:")
	return writeJSON(a.stdout, view.Effective)
}
