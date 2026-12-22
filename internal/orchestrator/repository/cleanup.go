package repository

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
	"github.com/version-1/tasq/internal/orchestrator/workspace"
)

type CleanupTracker interface {
	Issue(context.Context, int64) (entity.Issue, error)
	Project(context.Context, int64) (entity.Project, error)
}

type Collector struct {
	Worktrees
	Tracker CleanupTracker
	Refresh chan struct{}
	runHook func(context.Context, string, string, time.Duration) error
}

func (c Collector) RequestRefresh() {
	select {
	case c.Refresh <- struct{}{}:
	default:
	}
}

func (c Collector) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		c.sweep(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-c.Refresh:
		}
	}
}

func (c Collector) sweep(ctx context.Context) {
	trees, err := c.Store.Worktrees(ctx)
	if err != nil {
		log.Printf("list managed worktrees: %v", err)
		return
	}
	for _, s := range trees {
		if ctx.Err() != nil {
			return
		}
		if _, err := os.Lstat(s.Path); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err := c.cleanup(ctx, s); err != nil {
			log.Printf("defer managed cleanup issue=%d: %v", s.IssueID, err)
		}
	}
}

func (c Collector) eligible(ctx context.Context, s runstore.Worktree, days int) (bool, error) {
	active, err := c.Store.ActiveRuns(ctx)
	if err != nil {
		return false, err
	}
	for _, r := range active {
		if r.IssueID == s.IssueID {
			return false, nil
		}
	}
	i, err := c.Tracker.Issue(ctx, s.IssueID)
	if err != nil {
		return false, err
	}
	return i.ID == s.IssueID && i.ProjectID == s.ProjectID && (i.Status == entity.StatusDone || i.Status == entity.StatusCancelled) && !i.StatusChangedAt.IsZero() && time.Since(i.StatusChangedAt) >= time.Duration(days)*24*time.Hour, nil
}

func (c Collector) cleanup(ctx context.Context, s runstore.Worktree) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	p, err := c.Tracker.Project(ctx, s.ProjectID)
	if err != nil || p.Status != entity.ProjectReady {
		return err
	}
	unlock := lockProject(p.Key)
	defer unlock()
	cfg, err := c.Settings.ProjectSettings(ctx, p.ID)
	if err != nil {
		return err
	}
	var days, timeout int32
	var hook, root string
	for key, target := range map[string]any{"retention_days": &days, "before_remove": &hook, "hook_timeout_ms": &timeout, "managed_root": &root} {
		if string(cfg.Effective[key]) == "null" || json.Unmarshal(cfg.Effective[key], target) != nil {
			return errors.New("invalid cleanup settings")
		}
	}
	if days < 0 || days > 106751 || timeout <= 0 {
		return errors.New("invalid cleanup interval")
	}
	if ok, err := c.eligible(ctx, s, int(days)); err != nil || !ok {
		return err
	}
	if err := verify(ctx, p, s); err != nil {
		return err
	}
	repo, err := (Manager{Root: root}).sync(ctx, p.Key, p.Remote)
	if err != nil {
		return err
	}
	if repo.Path != filepath.Join(filepath.Dir(filepath.Dir(s.Path)), "repo.git") {
		return errPath
	}
	head, err := safeHead(ctx, s)
	if err != nil {
		return err
	}
	if hook != "" {
		runHook := c.runHook
		if runHook == nil {
			runHook = workspace.RunRemovalHook
		}
		if err := runHook(ctx, hook, s.Path, time.Duration(timeout)*time.Millisecond); err != nil {
			log.Printf("before_remove issue=%d: %v", s.IssueID, err)
		}
		if err := verify(ctx, p, s); err != nil {
			return err
		}
		if after, err := safeHead(ctx, s); err != nil || head != after {
			return errors.New("worktree changed during before_remove")
		}
	}
	if ok, err := c.eligible(ctx, s, int(days)); err != nil || !ok {
		return err
	}
	if _, err := git(ctx, repo.Path, "worktree", "remove", s.Path); err != nil {
		return err
	}
	// Compare-and-delete only the commit inspected above.
	if _, err := git(ctx, repo.Path, "update-ref", "--no-deref", "-d", "refs/heads/"+s.Branch, head); err != nil {
		return err
	}
	return c.Store.MarkWorkspaceCleanup(ctx, filepath.Base(s.Path), "removed", "")
}

func safeHead(ctx context.Context, s runstore.Worktree) (string, error) {
	status, err := git(ctx, s.Path, "--git-dir=.git", "--work-tree=.", "status", "--porcelain", "--untracked-files=all", "--ignore-submodules=none")
	if err != nil || status != "" {
		return "", errors.New("worktree not clean")
	}
	head, err := git(ctx, s.Path, "--git-dir=.git", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", err
	}
	local, err := git(ctx, s.Path, "--git-dir=.git", "rev-list", "--max-count=1", head, "--not", "--remotes=origin")
	if err != nil || local != "" {
		return "", errors.New("worktree has unverified or unpushed commits")
	}
	return head, nil
}
