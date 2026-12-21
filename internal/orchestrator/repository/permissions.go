package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/version-1/tasq/internal/orchestrator/workspace"
)

// WritableRoots derives grants only from a verified managed checkout. Git can
// suffix the admin directory name when a previous registration still exists.
func WritableRoots(ctx context.Context, path string) ([]string, error) {
	project := filepath.Dir(filepath.Dir(path))
	repo := filepath.Join(project, "repo.git")
	admin, err := git(ctx, path, "--git-dir=.git", "rev-parse", "--absolute-git-dir")
	if err != nil || !filepath.IsAbs(path) || filepath.Dir(admin) != filepath.Join(repo, "worktrees") {
		return nil, errPath
	}
	backlink, err := os.ReadFile(filepath.Join(admin, "gitdir"))
	if err != nil || strings.TrimSuffix(string(backlink), "\n") != filepath.Join(path, ".git") {
		return nil, errPath
	}
	roots := []string{admin, filepath.Join(repo, "objects"), filepath.Join(repo, "refs")}
	// A first commit in a linked checkout can create the bare repo's reflogs.
	for _, dir := range []string{filepath.Join(repo, "logs"), (workspace.Workspace{Path: path}).ManagedCache()} {
		if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		roots = append(roots, dir)
	}
	for _, root := range roots {
		real, err := filepath.EvalSymlinks(root)
		if err != nil {
			return nil, fmt.Errorf("%w: resolve %s: %w", errPath, root, err)
		}
		if real != root {
			return nil, fmt.Errorf("%w: symlink in %s resolves to %s", errPath, root, real)
		}
		info, err := os.Stat(root)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errPath, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%w: %s is not a directory", errPath, root)
		}
	}
	return roots, nil
}
