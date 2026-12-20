package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
	"github.com/version-1/tasq/internal/orchestrator/workspace"
)

var projectLocks sync.Map
var ErrCollision = errors.New("managed worktree or branch already exists")

// Coordinate manual sync and issue creation within the orchestrator.
func lockProject(slug string) func() {
	v, _ := projectLocks.LoadOrStore(slug, new(sync.Mutex))
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

type SettingsReader interface {
	ProjectSettings(context.Context, int64) (entity.SettingsView, error)
}

type Worktrees struct {
	Store    *runstore.Store
	Settings SettingsReader
}

func (w Worktrees) Prepare(ctx context.Context, p entity.Project, id int64) (workspace.Workspace, error) {
	unlock := lockProject(p.Key)
	defer unlock()
	saved, err := w.Store.Worktree(ctx, id)
	if err == nil {
		if err := verify(ctx, p, saved); err != nil {
			return workspace.Workspace{}, err
		}
		return workspace.Workspace{WorkspaceKey: filepath.Base(saved.Path), Path: saved.Path}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return workspace.Workspace{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	settings, err := w.Settings.ProjectSettings(ctx, p.ID)
	if err != nil {
		return workspace.Workspace{}, err
	}
	var m Manager
	var base, template string
	for key, dest := range map[string]*string{"managed_root": &m.Root, "base": &base, "branch_template": &template} {
		if err := json.Unmarshal(settings.Effective[key], dest); err != nil {
			return workspace.Workspace{}, fmt.Errorf("read %s: %w", key, err)
		}
	}
	branch := strings.NewReplacer("{project_slug}", p.Key, "{issue_id}", strconv.FormatInt(id, 10)).Replace(template)
	if id <= 0 || !strings.Contains(template, "{issue_id}") || !entity.ValidBase(branch) || !entity.ValidBase(base) {
		return workspace.Workspace{}, errors.New("invalid worktree settings")
	}
	repo, err := m.sync(ctx, p.Key, p.Remote)
	if err != nil {
		return workspace.Workspace{}, err
	}
	if base == "" {
		base = repo.DefaultBranch
	}
	key := fmt.Sprintf("issue-%d", id)
	path := filepath.Join(filepath.Dir(repo.Path), "worktrees", key)
	if err := repo.add(ctx, path, branch, base); err != nil {
		return workspace.Workspace{}, err
	}
	saved = runstore.Worktree{IssueID: id, ProjectID: p.ID, Path: path, Branch: branch}
	// Finish recording a successful checkout even during shutdown.
	saveCtx, finish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finish()
	if err := w.Store.SaveWorktree(saveCtx, saved); err != nil {
		return workspace.Workspace{}, fmt.Errorf("save worktree %s (%s): %w", path, branch, err)
	}
	return workspace.Workspace{WorkspaceKey: key, Path: path, CreatedNow: true}, nil
}

func (r Repository) add(ctx context.Context, path, branch, base string) error {
	parent := filepath.Dir(path)
	if err := os.Mkdir(parent, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if info, err := os.Lstat(parent); err != nil || !info.IsDir() {
		return errPath
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return ErrCollision
	}
	refs, err := git(ctx, r.Path, "for-each-ref", "--format=%(refname)", "refs/heads/"+branch, "refs/remotes/origin/"+branch)
	if err != nil {
		return err
	}
	if refs != "" {
		return ErrCollision
	}
	commit, err := git(ctx, r.Path, "rev-parse", "--verify", "refs/remotes/origin/"+base+"^{commit}")
	if err != nil {
		return fmt.Errorf("resolve base %s: %w", base, err)
	}
	_, err = git(ctx, r.Path, "worktree", "add", "--no-track", "-b", branch, path, commit)
	return err
}

// Check persisted runs too, so a legacy checkout cannot be dispatched after migration.
func (w Worktrees) Validate(ctx context.Context, p entity.Project, id int64, path string) error {
	saved, err := w.Store.Worktree(ctx, id)
	if err != nil {
		return err
	}
	if saved.Path != path {
		return errPath
	}
	return verify(ctx, p, saved)
}

func verify(ctx context.Context, p entity.Project, s runstore.Worktree) error {
	dir := filepath.Dir(filepath.Dir(s.Path))
	repo := filepath.Join(dir, "repo.git")
	expected := filepath.Join(dir, "worktrees", fmt.Sprintf("issue-%d", s.IssueID))
	if s.ProjectID != p.ID || filepath.Base(dir) != p.Key || s.Path != expected {
		return errPath
	}
	for _, path := range []string{s.Path, repo, filepath.Join(s.Path, ".git")} {
		if real, err := filepath.EvalSymlinks(path); err != nil || real != path {
			return errPath
		}
	}
	if err := checkLayout(repo); err != nil {
		return err
	}
	common, err := git(ctx, s.Path, "--git-dir=.git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil || common != repo {
		return errPath
	}
	head, err := git(ctx, s.Path, "--git-dir=.git", "symbolic-ref", "HEAD")
	if err != nil || head != "refs/heads/"+s.Branch {
		return errPath
	}
	list, err := git(ctx, repo, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return err
	}
	for entry := range strings.SplitSeq(list, "\x00\x00") {
		if strings.HasPrefix(entry, "worktree "+s.Path+"\x00") && strings.Contains(entry+"\x00", "\x00branch refs/heads/"+s.Branch+"\x00") {
			return nil
		}
	}
	return errPath
}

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
		if err != nil || real != root {
			return nil, errPath
		}
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			return nil, errPath
		}
	}
	return roots, nil
}
