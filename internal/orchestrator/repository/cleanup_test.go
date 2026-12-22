package repository

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
)

type cleanupTracker struct {
	p entity.Project
	i entity.Issue
}

func (f *cleanupTracker) Issue(context.Context, int64) (entity.Issue, error)     { return f.i, nil }
func (f *cleanupTracker) Project(context.Context, int64) (entity.Project, error) { return f.p, nil }

func TestRetention(t *testing.T) {
	ctx := t.Context()
	setupRemote(t)
	db, err := runstore.OpenMigrated(ctx, filepath.Join(t.TempDir(), "runs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := settings(entity.DefaultSettings(os.Getenv("HOME")))
	tracker := &cleanupTracker{entity.Project{ID: 1, Key: "app", Remote: remote, Status: entity.ProjectReady}, entity.Issue{ID: 1, ProjectID: 1, Status: entity.StatusDone, StatusChangedAt: time.Now()}}
	c := Collector{Worktrees: Worktrees{Store: db, Settings: cfg}, Tracker: tracker}
	prepare := func() string {
		t.Helper()
		ws, err := c.Prepare(ctx, tracker.p, 1)
		if err != nil {
			t.Fatal(err)
		}
		return ws.Path
	}
	path := prepare()
	branch := run(t, path, "branch", "--show-current")
	upstream := os.Getenv("UPSTREAM")
	check := func(removed bool) {
		t.Helper()
		c.sweep(ctx)
		if _, err := os.Stat(path); os.IsNotExist(err) != removed {
			t.Fatalf("expected removed=%v: %v", removed, err)
		}
	}
	check(false)
	tracker.i.StatusChangedAt = time.Now().Add(-7 * 24 * time.Hour)
	tracker.i.Status = entity.StatusReady
	check(false)
	tracker.i.Status = entity.StatusCancelled
	c.runHook = func(_ context.Context, script, path string, timeout time.Duration) error {
		if script != "touch dirty" || timeout != time.Minute {
			t.Fatal(script, timeout)
		}
		return os.WriteFile(filepath.Join(path, "dirty"), nil, 0600)
	}
	cfg["before_remove"] = json.RawMessage(`"touch dirty"`)
	check(false)
	c.runHook = nil
	cfg["before_remove"] = json.RawMessage(`"exit 1"`)
	check(false)
	run(t, path, "add", "dirty")
	check(false)
	run(t, path, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-m", "local")
	head := run(t, path, "rev-parse", "HEAD")
	check(false)
	if run(t, prepare(), "rev-parse", "HEAD") != head {
		t.Fatal("lost existing tree")
	}
	run(t, upstream, "fetch", path, "HEAD:refs/heads/"+branch)
	repo := filepath.Join(filepath.Dir(filepath.Dir(path)), "repo.git")
	lock := filepath.Join(repo, "refs", "heads", branch+".lock")
	if err := os.WriteFile(lock, nil, 0600); err != nil {
		t.Fatal(err)
	}
	check(true)
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if run(t, prepare(), "rev-parse", "HEAD") != head {
		t.Fatal("failed to recover from branch lock")
	}
	check(true)
	cfg["branch_template"] = json.RawMessage(`"other/{issue_id}"`)
	if run(t, prepare(), "rev-parse", "HEAD") != head || run(t, path, "branch", "--show-current") != branch {
		t.Fatal("lost unmerged branch")
	}
	tracker.i.Status = entity.StatusDone
	check(true)
	tip := run(t, upstream, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit-tree", head+"^{tree}", "-p", head, "-m", "merged")
	run(t, upstream, "update-ref", "refs/heads/trunk", tip)
	if run(t, prepare(), "rev-parse", "HEAD") != tip {
		t.Fatal("merged branch should use latest base")
	}
	check(true)
	run(t, upstream, "update-ref", "-d", "refs/heads/"+branch)
	if run(t, prepare(), "rev-parse", "HEAD") != tip {
		t.Fatal("missing branch should use latest base")
	}
}
