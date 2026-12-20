package tq

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/managed"
)

type migrationResult struct {
	Key      string   `json:"key"`
	Origin   string   `json:"origin"`
	DryRun   bool     `json:"dryRun"`
	Warnings []string `json:"warnings"`
	entity.MigrationReport
}

func (a app) projectMigrate(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("project migrate")
	dry := fs.Bool("dry-run", false, "preview changes")
	key := projectFlag(fs)
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return usageError("usage: tq project migrate [--dry-run] [--project KEY]")
	}
	projects, err := a.client.projects(ctx, false)
	if err != nil {
		return err
	}
	found := false
	var failures []error
	results := []migrationResult{}
	for _, p := range projects {
		if *key != "" && *key != p.Key {
			continue
		}
		found = true
		if p.Remote != "" {
			continue
		}
		result, err := a.migrateOne(ctx, p, *dry)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", p.Key, err))
		}
		results = append(results, result)
		if cfg.output != "json" {
			fmt.Fprintf(a.stdout, "%s origin=%s dry-run=%t\n", p.Key, result.Origin, *dry)
			for _, field := range result.Converted {
				fmt.Fprintln(a.stdout, " ", field)
			}
			for _, field := range result.Skipped {
				fmt.Fprintf(a.stderr, "Warning: %s skipped %q\n", p.Key, field)
			}
			for _, warning := range result.Warnings {
				fmt.Fprintf(a.stderr, "Warning: %s %s\n", p.Key, warning)
			}
		}
	}
	if !found && *key != "" {
		return usageError("unknown project %q", *key)
	}
	if cfg.output == "json" {
		if err := writeJSON(a.stdout, results); err != nil {
			return err
		}
	}
	return errors.Join(failures...)
}

func (a app) migrateOne(ctx context.Context, p entity.Project, dry bool) (migrationResult, error) {
	result := migrationResult{Key: p.Key, DryRun: dry, Warnings: []string{}}
	// Never pick up a parent repository if the original checkout disappeared.
	if _, err := os.Stat(filepath.Join(p.Location, ".git")); err == nil {
		remote, err := origin(ctx, p.Location)
		if _, validErr := managed.Repository(remote); err == nil && validErr == nil {
			result.Origin = remote
		}
		result.Warnings = localWorkWarnings(ctx, p.Location)
	}
	input := entity.MigrationRequest{Location: p.Location, Remote: result.Origin, DryRun: dry}
	err := a.client.do(ctx, "POST", fmt.Sprintf("/api/v1/projects/%d/migrate", p.ID), input, &result.MigrationReport)
	if err == nil && result.Origin == "" {
		err = errors.New("cannot resolve a supported origin; fix the checkout and rerun migration")
	}
	return result, err
}

// Use local origin refs only. Disable optional index writes and lazy fetches.
func localWorkWarnings(ctx context.Context, dir string) []string {
	git := func(path string, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", path, "-c", "core.fsmonitor=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1")
		out, err := cmd.Output()
		return string(out), err
	}
	warnings := []string{}
	list, err := git(dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return []string{"could not inspect local worktrees"}
	}
	refs := []string{"rev-list", "--max-count=1", "--branches"}
	for _, entry := range strings.Split(list, "\x00") {
		if head, ok := strings.CutPrefix(entry, "HEAD "); ok && strings.Trim(head, "0") != "" {
			refs = append(refs, head)
		}
		if path, ok := strings.CutPrefix(entry, "worktree "); ok {
			status, err := git(path, "status", "--porcelain", "--untracked-files=normal", "--ignore-submodules=all")
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("could not inspect %q", path))
			} else if status != "" {
				warnings = append(warnings, fmt.Sprintf("uncommitted work in %q will not transfer", path))
			}
		}
	}
	commits, err := git(dir, append(refs, "--not", "--remotes=origin")...)
	if err != nil {
		warnings = append(warnings, "could not check unpushed commits")
	} else if commits != "" {
		warnings = append(warnings, "possibly unpushed commits will not transfer")
	}
	return warnings
}
