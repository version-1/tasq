package repository

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
	"github.com/version-1/tasq/internal/orchestrator/workflow"
	"github.com/version-1/tasq/internal/orchestrator/workspace"
)

// CheckPurge runs before claim. Purge repeats the checks under the same
// project lock used for fetch, issue preparation and retention.
func (m Manager) CheckPurge(ctx context.Context, p entity.Project, trees []runstore.Worktree) error {
	unlock := lockProject(p.Key)
	defer unlock()
	_, err := m.inspect(ctx, p, trees)
	return err
}

func (m Manager) Purge(ctx context.Context, p entity.Project, trees []runstore.Worktree) error {
	if p.Status != entity.ProjectDeleting || !p.Claimed || p.Operation != entity.OpPurge {
		return entity.ErrProjectTransition
	}
	unlock := lockProject(p.Key)
	defer unlock()
	dir, err := m.inspect(ctx, p, trees)
	if err != nil {
		return err
	}
	if m.Settings != nil {
		view, err := m.Settings.ProjectSettings(ctx, p.ID)
		if err != nil {
			return err
		}
		d, err := workflow.FromSettings(workflow.Definition{}, view.Effective)
		if err != nil {
			return err
		}
		if script := d.Config.HookBeforeRemove; script != "" {
			for _, tree := range trees {
				if tree.ProjectID != p.ID {
					continue
				}
				if _, err := os.Lstat(tree.Path); errors.Is(err, os.ErrNotExist) {
					continue
				}
				if err := verify(ctx, p, tree); err != nil {
					return err
				}
				if err := workspace.RunRemovalHook(ctx, script, tree.Path, d.Config.HookTimeout); err != nil {
					log.Printf("before_remove issue=%d: %v", tree.IssueID, err)
				}
			}
			if _, err := m.inspect(ctx, p, trees); err != nil {
				return err
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

func (m Manager) inspect(ctx context.Context, p entity.Project, trees []runstore.Worktree) (string, error) {
	dir, err := m.projectDir(p.Key)
	if err != nil {
		return "", err
	}
	known := map[string]runstore.Worktree{}
	caches := map[string]bool{}
	for _, tree := range trees {
		if tree.ProjectID != p.ID {
			continue
		}
		if filepath.Dir(tree.Path) != filepath.Join(dir, "worktrees") {
			return "", errPath
		}
		known[tree.Path] = tree
		caches[(workspace.Workspace{Path: tree.Path}).ManagedCache()] = true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return dir, nil
	}
	repo := filepath.Join(dir, "repo.git")
	for _, entry := range entries {
		if !entry.IsDir() || (entry.Name() != "repo.git" && entry.Name() != "worktrees" && !caches[filepath.Join(dir, entry.Name())]) {
			return "", errPath
		}
	}
	if info, err := os.Lstat(repo); err != nil || !info.IsDir() {
		return "", errPath
	}
	if _, err := m.sync(ctx, p.Key, p.Remote); err != nil {
		return "", err
	}
	// Fetch into a separate namespace so local tags are never overwritten.
	if _, err := git(ctx, repo, "fetch", "--no-tags", "--prune", "--no-recurse-submodules", "--refmap=", "origin", "+refs/tags/*:refs/tasq/purge-tags/*"); err != nil {
		return "", err
	}
	if err := checkTrees(ctx, p, repo, known); err != nil {
		return "", err
	}
	// Include branches without a checkout and stashed commits.
	local, err := git(ctx, repo, "rev-list", "--max-count=1", "--branches", "--tags", "--glob=refs/stash*", "--not", "--remotes=origin", "--glob=refs/tasq/purge-tags/*")
	if err != nil || local != "" {
		return "", errors.New("repository has unverified or unpushed commits")
	}
	return dir, nil
}

func checkTrees(ctx context.Context, p entity.Project, repo string, known map[string]runstore.Worktree) error {
	root := filepath.Join(filepath.Dir(repo), "worktrees")
	entries, err := os.ReadDir(root)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	seen := map[string]bool{repo: true}
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		tree, ok := known[path]
		if !ok || !entry.IsDir() {
			return errPath
		}
		if err := verify(ctx, p, tree); err != nil {
			return err
		}
		if _, err := safeHead(ctx, tree); err != nil {
			return err
		}
		seen[path] = true
	}
	list, err := git(ctx, repo, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return err
	}
	for field := range strings.SplitSeq(list, "\x00") {
		if path, ok := strings.CutPrefix(field, "worktree "); ok && !seen[path] {
			return errPath
		}
	}
	return nil
}
