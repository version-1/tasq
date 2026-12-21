package repository

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
	"github.com/version-1/tasq/internal/orchestrator/workspace"
)

type settings entity.Settings

func (s settings) ProjectSettings(context.Context, int64) (entity.SettingsView, error) {
	return entity.SettingsView{Effective: entity.Settings(s)}, nil
}

func TestWorktrees(t *testing.T) {
	ctx := t.Context()
	m := setupRemote(t)
	db, err := runstore.OpenMigrated(ctx, filepath.Join(t.TempDir(), "runs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := settings(entity.DefaultSettings(os.Getenv("HOME")))
	w := Worktrees{Store: db, Settings: cfg}
	p := entity.Project{ID: 1, Key: "app", Remote: remote}
	repo, err := m.Sync(ctx, p.Key, remote)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DENY", "yes")
	if _, err := w.Prepare(ctx, p, 1); err == nil {
		t.Fatal("started offline")
	}
	t.Setenv("DENY", "no")
	if hooksAvailable(t) {
		cfg["after_create"] = []byte(`"exit 1"`)
		if _, err := w.Prepare(ctx, p, 1); err == nil {
			t.Fatal("ignored failed creation")
		}
		pending, err := db.Worktree(ctx, 1)
		if err != nil || !pending.CreationPending {
			t.Fatal(pending, err)
		}
		cfg["after_create"] = []byte(`"test ! -e initialized && touch initialized"`)
	}
	first, err := w.Prepare(ctx, p, 1)
	if err != nil || !first.CreatedNow || first.Path != filepath.Join(m.Root, "app", "worktrees", "issue-1") {
		t.Fatal(first, err)
	}
	if got := run(t, first.Path, "branch", "--show-current"); got != "tasq/app/issue-1" {
		t.Fatal(got)
	}
	run(t, first.Path, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "--allow-empty", "-m", "local")
	head := run(t, first.Path, "rev-parse", "HEAD")
	cfg["branch_template"] = json.RawMessage(`"new/{issue_id}"`)
	cfg["base"] = json.RawMessage(`"old"`)
	t.Setenv("DENY", "yes")
	again, err := w.Prepare(ctx, p, 1)
	if err != nil || again.CreatedNow || again.Path != first.Path || run(t, again.Path, "rev-parse", "HEAD") != head {
		t.Fatal(again, err)
	}
	t.Setenv("DENY", "no")
	cfg["after_create"] = json.RawMessage(`""`)
	run(t, repo.Path, "branch", "new/2")
	run(t, os.Getenv("UPSTREAM"), "branch", "new/3")
	for _, id := range []int64{2, 3} {
		if _, err := w.Prepare(ctx, p, id); !errors.Is(err, ErrCollision) {
			t.Fatal(id, err)
		}
	}
	upstream := os.Getenv("UPSTREAM")
	run(t, upstream, "-c", "user.name=test", "-c", "user.email=test@example.test", "update-ref", "refs/heads/old", run(t, upstream, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit-tree", "HEAD^{tree}", "-m", "base"))
	results := make(chan error, 3)
	for _, id := range []int64{4, 5, 4} {
		go func() { _, err := w.Prepare(ctx, p, id); results <- err }()
	}
	for range 3 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	for _, id := range []int64{4, 5} {
		saved, err := db.Worktree(ctx, id)
		if err != nil || run(t, saved.Path, "rev-parse", "HEAD") != run(t, upstream, "rev-parse", "old") {
			t.Fatal(saved, err)
		}
	}
	run(t, first.Path, "checkout", "--detach")
	if _, err := w.Prepare(ctx, p, 1); err == nil {
		t.Fatal("reused detached HEAD")
	}
}

func TestManagedWritableRoots(t *testing.T) {
	m := setupRemote(t)
	ctx := t.Context()
	repo, err := m.Sync(ctx, "app", remote)
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Dir(repo.Path)
	path := filepath.Join(project, "worktrees", "issue-1")
	run(t, repo.Path, "worktree", "add", "--no-track", "-b", "task/1", path, "refs/remotes/origin/"+repo.DefaultBranch)
	roots, err := WritableRoots(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"repo.git/worktrees/issue-1", "repo.git/objects", "repo.git/refs", "repo.git/logs", "cache-issue-1"}
	if len(roots) != len(want) {
		t.Fatal(roots)
	}
	for i, rel := range want {
		if roots[i] != filepath.Join(project, rel) {
			t.Fatal(roots)
		}
	}
	cache := filepath.Join(project, "cache-issue-1")
	if err := os.Rename(cache, cache+".original"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(project, cache); err != nil {
		t.Fatal(err)
	}
	if _, err := WritableRoots(ctx, path); !errors.Is(err, errPath) || !strings.Contains(err.Error(), cache) || !strings.Contains(err.Error(), "symlink") {
		t.Fatal("expected redirected cache path and cause", err)
	}
	if err := os.Rename(cache, cache+".link"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cache, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := WritableRoots(ctx, path); !errors.Is(err, errPath) || !strings.Contains(err.Error(), cache) || !strings.Contains(err.Error(), "not a directory") {
		t.Fatal("expected cache file path and cause", err)
	}
}

func hooksAvailable(t *testing.T) bool {
	if runtime.GOOS == "linux" && workspace.RunRemovalHook(t.Context(), "true", t.TempDir(), time.Second) != nil {
		t.Log("bubblewrap unavailable; skipping integration with OS hooks")
		return false
	}
	return true
}
