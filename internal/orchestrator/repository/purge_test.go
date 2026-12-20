package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
)

func TestPurgeRechecksWorkAndPreservesRemote(t *testing.T) {
	ctx := t.Context()
	m := setupRemote(t)
	p := entity.Project{ID: 1, Key: "app", Remote: remote, Status: entity.ProjectDeleting, Operation: entity.OpPurge, Claimed: true}
	repo, err := m.Sync(ctx, p.Key, p.Remote)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(repo.Path)
	path := filepath.Join(dir, "worktrees", "issue-1")
	trees := []runstore.Worktree{{IssueID: 1, ProjectID: 1, Path: path, Branch: "work"}}
	run(t, repo.Path, "worktree", "add", "-b", "work", path, "HEAD")
	if err := m.CheckPurge(ctx, p, trees); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "draft"), []byte("draft"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.Purge(ctx, p, trees); err == nil {
		t.Fatal("deleted dirty worktree")
	}
	run(t, path, "add", "draft")
	run(t, path, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "-m", "unpublished")
	if err := m.Purge(ctx, p, trees); err == nil {
		t.Fatal("deleted unpublished work")
	}
	run(t, path, "remote", "add", "test", os.Getenv("UPSTREAM"))
	run(t, path, "push", "test", "work")
	run(t, path, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "--allow-empty", "-m", "tag only")
	run(t, path, "tag", "local-only")
	run(t, path, "reset", "--hard", "HEAD^")
	if err := m.Purge(ctx, p, trees); err == nil {
		t.Fatal("deleted unpublished tagged commit")
	}
	run(t, path, "push", "test", "refs/tags/local-only")
	before := run(t, os.Getenv("UPSTREAM"), "show-ref")
	if _, err := WritableRoots(ctx, path); err != nil {
		t.Fatal(err)
	}
	cfg := settings(entity.DefaultSettings(os.Getenv("HOME")))
	m.Settings = cfg
	if hooksAvailable(t) {
		cfg["before_remove"] = []byte(`"touch modified"`)
		if err := m.Purge(ctx, p, trees); err == nil {
			t.Fatal("ignored hook changes")
		}
		if err := os.Remove(filepath.Join(path, "modified")); err != nil {
			t.Fatal(err)
		}
	}
	cfg["before_remove"] = []byte(`"exit 1"`)
	if err := m.Purge(ctx, p, trees); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if run(t, os.Getenv("UPSTREAM"), "show-ref") != before {
		t.Fatal("remote changed")
	}
}
