package tq

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/issue/api"
	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/issue/store"
	"github.com/version-1/tasq/internal/orchestrator/projectsync"
	"github.com/version-1/tasq/internal/orchestrator/repository"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
	"github.com/version-1/tasq/internal/orchestrator/tracker"
)

func TestManagedIntegration(t *testing.T) {
	for _, mode := range []string{"add", "migrate"} {
		t.Run(mode, func(t *testing.T) { runManagedLifecycle(t, mode) })
	}
}

func runManagedLifecycle(t *testing.T, mode string) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	home, src := managedCheckout(t)
	db, err := store.OpenMigrated(ctx, filepath.Join(home, "tracker.db"))
	check(err)
	defer db.Close()
	runs, err := runstore.OpenMigrated(ctx, filepath.Join(home, "runs.db"))
	check(err)
	defer runs.Close()
	server := httptest.NewServer(api.NewServer(db).Handler())
	defer server.Close()
	cli := func(args ...string) {
		t.Helper()
		out, stderr, code := runCLI(t, append([]string{"--api-url", server.URL, "project"}, args...))
		if code != 0 {
			t.Fatalf("%v: %s %s", args, out, stderr)
		}
	}
	if mode == "migrate" {
		_, err := db.CreateProject(ctx, entity.CreateProjectInput{Key: "demo", Name: "Demo", Location: src})
		check(err)
	} else {
		cli("add", src, "--slug", "demo")
	}
	p, err := db.ProjectByKey(ctx, "demo")
	check(err)
	var ids []int64
	for _, title := range []string{"first", "second"} {
		issue, err := db.CreateIssue(ctx, entity.CreateIssueInput{ProjectID: p.ID, Title: title})
		check(err)
		ids = append(ids, issue.ID)
	}
	if mode == "migrate" {
		cli("migrate", "--project", "demo")
	}
	check(os.Rename(src, src+".offline"))
	client := tracker.NewClient(server.URL)
	worker := projectsync.Worker{
		Tracker: client, Home: home, Store: runs,
		StopProject: func(context.Context, entity.Project, []int64) (bool, error) { return true, nil },
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(runCtx, 20*time.Millisecond) }()
	defer func() { cancel(); <-done }()
	wait := func(status entity.ProjectStatus) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			got, err := db.Project(ctx, p.ID)
			if status == "" && errors.Is(err, sql.ErrNoRows) {
				return
			}
			check(err)
			if got.Status == status && got.Operation == "" {
				p = got
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("want %q, got %+v", status, got)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	wait(entity.ProjectFailed)
	cli("status", "demo")
	check(os.WriteFile(filepath.Join(home, "upstream.git", "authorized"), nil, 0600))
	cli("retry", "demo")
	wait(entity.ProjectReady)
	trees := repository.Worktrees{Store: runs, Settings: client}
	prepareDrafts(t, trees, p, ids)
	cli("remove", "-y", "demo")
	cli("purge", "-y", "demo")
	wait(entity.ProjectArchived)
	if p.FailureReason == "" {
		t.Fatal("dirty worktrees should block purge")
	}
	cli("restore", "demo")
	wait(entity.ProjectReady)
	for _, id := range ids {
		w, err := trees.Prepare(ctx, p, id)
		check(err)
		if w.CreatedNow {
			t.Fatal("recreated existing worktree")
		}
		check(os.Remove(filepath.Join(w.Path, "draft")))
	}
	cli("remove", "-y", "demo")
	cli("purge", "-y", "demo")
	wait("")
	if _, err := os.Stat(filepath.Join(home, "projects", "demo")); !os.IsNotExist(err) {
		t.Fatalf("managed directory after purge: %v", err)
	}
}

func managedCheckout(t *testing.T) (string, string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("TQ_HOME", home)
	// A caller such as a Git hook may already have selected another repository.
	t.Setenv("GIT_DIR", filepath.Join(home, "unrelated.git"))
	t.Setenv("GIT_INDEX_FILE", filepath.Join(home, "unrelated.index"))
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Setenv("UPSTREAM", filepath.Join(home, "upstream.git"))
	// Only the SSH transport is simulated. Deny access until the first retry.
	if err := os.WriteFile(filepath.Join(home, "ssh"), []byte(`#!/bin/sh
test -f "$UPSTREAM/authorized" || { echo "Permission denied (publickey)" >&2; exit 1; }
exec git upload-pack "$UPSTREAM"
`), 0700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(home, "checkout")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
		cmd.Dir = home
		cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	git("init", "-b", "main", src)
	git("-C", src, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "--allow-empty", "-m", "initial")
	git("clone", "--bare", src, "upstream.git")
	git("-C", src, "remote", "add", "origin", "git@example.test:team/demo.git")
	for _, key := range []string{"GIT_DIR", "GIT_INDEX_FILE"} {
		if _, err := os.Lstat(os.Getenv(key)); !os.IsNotExist(err) {
			t.Fatalf("fixture touched inherited %s: %v", key, err)
		}
	}
	return home, src
}

func prepareDrafts(t *testing.T, trees repository.Worktrees, p entity.Project, ids []int64) {
	t.Helper()
	var group sync.WaitGroup
	for _, id := range ids {
		group.Go(func() {
			w, err := trees.Prepare(t.Context(), p, id)
			if err != nil {
				t.Error(err)
				return
			}
			if err := os.WriteFile(filepath.Join(w.Path, "draft"), nil, 0600); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if t.Failed() {
		t.FailNow()
	}
}
