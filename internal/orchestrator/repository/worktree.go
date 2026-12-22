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
	"github.com/version-1/tasq/internal/orchestrator/workflow"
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
		if _, statErr := os.Lstat(saved.Path); errors.Is(statErr, os.ErrNotExist) {
			return w.restore(ctx, p, saved)
		}
		if err := verify(ctx, p, saved); err != nil {
			return workspace.Workspace{}, err
		}
		if saved.CreationPending {
			view, err := w.Settings.ProjectSettings(ctx, p.ID)
			if err != nil {
				return workspace.Workspace{}, err
			}
			return w.initialize(ctx, p, saved, view)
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
	if err := repo.add(ctx, path, branch, base, false); err != nil {
		return workspace.Workspace{}, err
	}
	saved = runstore.Worktree{IssueID: id, ProjectID: p.ID, Path: path, Branch: branch, CreationPending: true}
	// Finish recording a successful checkout even during shutdown.
	saveCtx, finish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finish()
	if err := w.Store.SaveWorktree(saveCtx, saved); err != nil {
		return workspace.Workspace{}, fmt.Errorf("save worktree %s (%s): %w", path, branch, err)
	}
	return w.initialize(ctx, p, saved, settings)
}

func (r Repository) add(ctx context.Context, path, branch, base string, restore bool) error {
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
	// A crash or a ref lock can leave the saved branch after removal.
	// Reattach it only if it matches the commit selected for restoration.
	local := "refs/heads/" + branch
	hasLocal := restore && (refs == local || strings.HasPrefix(refs, local+"\n"))
	if hasLocal {
		refs = strings.TrimPrefix(strings.TrimPrefix(refs, local), "\n")
	}
	if refs != "" && (!restore || refs != "refs/remotes/origin/"+branch) {
		return ErrCollision
	}
	commit, err := git(ctx, r.Path, "rev-parse", "--verify", "refs/remotes/origin/"+base+"^{commit}")
	if err != nil {
		return fmt.Errorf("resolve base %s: %w", base, err)
	}
	if refs != "" {
		ahead, err := git(ctx, r.Path, "rev-list", "--max-count=1", commit+".."+refs)
		if err != nil {
			return err
		}
		if ahead != "" {
			commit, err = git(ctx, r.Path, "rev-parse", "--verify", refs+"^{commit}")
			if err != nil {
				return err
			}
		}
	}
	if hasLocal {
		tip, err := git(ctx, r.Path, "rev-parse", "--verify", local)
		if err != nil || tip != commit {
			return ErrCollision
		}
		_, err = git(ctx, r.Path, "worktree", "add", path, branch)
		return err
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
	if saved.CreationPending || saved.Path != path {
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

func (w Worktrees) restore(ctx context.Context, p entity.Project, s runstore.Worktree) (workspace.Workspace, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cfg, err := w.Settings.ProjectSettings(ctx, p.ID)
	if err != nil {
		return workspace.Workspace{}, err
	}
	var root, base string
	if json.Unmarshal(cfg.Effective["managed_root"], &root) != nil || json.Unmarshal(cfg.Effective["base"], &base) != nil || !entity.ValidBase(base) || !entity.ValidBase(s.Branch) || s.ProjectID != p.ID {
		return workspace.Workspace{}, errPath
	}
	repo, err := (Manager{Root: root}).sync(ctx, p.Key, p.Remote)
	if err != nil {
		return workspace.Workspace{}, err
	}
	key := fmt.Sprintf("issue-%d", s.IssueID)
	if s.Path != filepath.Join(filepath.Dir(repo.Path), "worktrees", key) {
		return workspace.Workspace{}, errPath
	}
	if base == "" {
		base = repo.DefaultBranch
	}
	if err := w.Store.SetCreationPending(ctx, s.IssueID, true); err != nil {
		return workspace.Workspace{}, err
	}
	if err := repo.add(ctx, s.Path, s.Branch, base, true); err != nil {
		return workspace.Workspace{}, err
	}
	return w.initialize(ctx, p, s, cfg)
}

// A failed initialization remains pending across restarts. Never discard a
// checkout (or its partial hook output) to retry creation.
func (w Worktrees) initialize(ctx context.Context, p entity.Project, s runstore.Worktree, view entity.SettingsView) (workspace.Workspace, error) {
	d, err := workflow.FromSettings(workflow.Definition{}, view.Effective)
	if err != nil {
		return workspace.Workspace{}, err
	}
	if script := d.Config.HookAfterCreate; script != "" {
		if err := verify(ctx, p, s); err != nil {
			return workspace.Workspace{}, err
		}
		roots, err := WritableRoots(ctx, s.Path)
		if err != nil {
			return workspace.Workspace{}, err
		}
		if err := workspace.RunManagedHook(ctx, script, s.Path, d.Config.HookTimeout, roots); err != nil {
			return workspace.Workspace{}, fmt.Errorf("after_create: %w", err)
		}
		if err := verify(ctx, p, s); err != nil {
			return workspace.Workspace{}, err
		}
	}
	if err := w.Store.SetCreationPending(ctx, s.IssueID, false); err != nil {
		return workspace.Workspace{}, err
	}
	return workspace.Workspace{Path: s.Path, WorkspaceKey: filepath.Base(s.Path), CreatedNow: true}, nil
}
