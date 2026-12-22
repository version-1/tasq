package projectsync

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/issue/api"
	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/issue/store"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
	"github.com/version-1/tasq/internal/orchestrator/tracker"
)

type countingTracker struct {
	*tracker.Client
	claims     atomic.Int32
	dropReport atomic.Bool
	dropClaim  atomic.Bool
}

func (c *countingTracker) ProjectAction(ctx context.Context, id int64, a entity.ProjectAction) (entity.Project, error) {
	if a.Action == "fail" && c.dropReport.Swap(false) {
		return entity.Project{}, errors.New("offline")
	}
	p, err := c.Client.ProjectAction(ctx, id, a)
	if a.Action == "claim" && err == nil {
		c.claims.Add(1)
		if c.dropClaim.Swap(false) {
			return entity.Project{}, errors.New("lost claim response")
		}
	}
	return p, err
}

func TestManagedRequests(t *testing.T) {
	ctx := t.Context()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("TQ_HOME", home)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	upstream := filepath.Join(home, "upstream")
	t.Setenv("UPSTREAM", upstream)
	if err := os.WriteFile(filepath.Join(home, "ssh"), []byte("#!/bin/sh\nexec git upload-pack \"$UPSTREAM\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := store.OpenMigrated(ctx, filepath.Join(home, "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := httptest.NewServer(api.NewServer(db).Handler())
	defer server.Close()
	client := &countingTracker{Client: tracker.NewClient(server.URL)}
	p, err := db.CreateProject(ctx, entity.CreateProjectInput{Key: "demo", Name: "Demo", Remote: "git@example.test:team/demo.git"})
	if err != nil || p.Status != entity.ProjectPending {
		t.Fatal(p, err)
	}
	root := filepath.Join(home, "projects")
	client.dropReport.Store(true)
	// Both workers see the same pending revision. Only one can start Git.
	var group sync.WaitGroup
	workers := []Worker{{Tracker: client, Home: home}, {Tracker: client, Home: home}}
	for i := range workers {
		w := &workers[i]
		w.reports = make(map[int64]pendingReport)
		group.Go(func() { w.process(ctx, p) })
	}
	group.Wait()
	if client.claims.Load() != 1 {
		t.Fatal("expected one successful claim")
	}
	read := func() entity.Project {
		got, err := client.Project(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := read(); got.Status != entity.ProjectCloning || !got.Claimed {
		t.Fatal(got)
	}
	observer := Worker{Tracker: client, Home: home, reports: make(map[int64]pendingReport)}
	observer.poll(ctx)
	if !read().Claimed {
		t.Fatal("recovered a live claim")
	}
	for i := range workers {
		workers[i].poll(ctx)
	}
	p = read()
	if p.Status != entity.ProjectFailed || p.FailureReason == "" || p.Claimed {
		t.Fatal(p)
	}
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
		return string(out)
	}
	git(home, "init", "-b", "main", upstream)
	commit := func() {
		git(upstream, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "--allow-empty", "-m", "change")
	}
	commit()
	request := func(action string) {
		t.Helper()
		p, err = client.ProjectAction(ctx, p.ID, entity.ProjectAction{Action: action, Revision: p.Revision})
		if err != nil {
			t.Fatal(err)
		}
	}
	request("retry")
	client.dropClaim.Store(true)
	workers[0].poll(ctx)
	if !read().Claimed {
		t.Fatal("expected lost claim response")
	}
	observer.poll(ctx)
	p = read()
	if p.Status != entity.ProjectFailed || p.Claimed || p.FailureReason == "" {
		t.Fatal(p)
	}
	request("retry")
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); workers[0].Run(runCtx, 20*time.Millisecond) }()
	defer func() { stop(); <-done }()
	waitReady := func() {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			p = read()
			if p.Status == entity.ProjectReady && p.Operation == "" && p.FailureReason == "" {
				return
			}
			if time.Now().After(deadline) || p.Status == entity.ProjectFailed {
				t.Fatal(p)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitReady()
	bare := filepath.Join(root, "demo", "repo.git")
	tree := filepath.Join(home, "tree")
	git(bare, "worktree", "add", "-b", "local", tree, "HEAD")
	before := git(tree, "rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(tree, "draft"), []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	git(tree, "add", "draft")
	commit()
	request("sync")
	waitReady()
	if git(bare, "rev-parse", "refs/remotes/origin/main") != git(upstream, "rev-parse", "HEAD") || git(tree, "rev-parse", "HEAD") != before || git(tree, "status", "--porcelain") != "A  draft\n" {
		t.Fatal("sync did not isolate worktree")
	}
}

func TestArchiveRestoreAndPurge(t *testing.T) {
	ctx := t.Context()
	home := t.TempDir()
	t.Setenv("TQ_HOME", home)
	db, err := store.OpenMigrated(ctx, filepath.Join(home, "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	runs, err := runstore.OpenMigrated(ctx, filepath.Join(home, "runs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer runs.Close()
	server := httptest.NewServer(api.NewServer(db).Handler())
	defer server.Close()
	client := tracker.NewClient(server.URL)
	p, err := db.CreateProject(ctx, entity.CreateProjectInput{Key: "demo", Name: "Demo", Remote: "git@example.test:team/demo.git"})
	if err != nil {
		t.Fatal(err)
	}
	issue, err := db.CreateIssue(ctx, entity.CreateIssueInput{ProjectID: p.ID, Title: "keep until purge"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := runs.CreateRun(ctx, runstore.CreateRunInput{IssueID: issue.ID, OrchestratorID: "test", Workspace: home, Attempt: 1})
	if err != nil {
		t.Fatal(err)
	}
	request := func(action string) {
		t.Helper()
		p, err = client.ProjectAction(ctx, p.ID, entity.ProjectAction{Action: action, Revision: p.Revision})
		if err != nil {
			t.Fatal(err)
		}
	}
	stopped := false
	calls := 0
	w := Worker{Tracker: client, Home: home, Store: runs, reports: make(map[int64]pendingReport), StopProject: func(_ context.Context, _ entity.Project, ids []int64) (bool, error) {
		calls++
		if len(ids) != 1 || ids[0] != issue.ID {
			t.Fatal(ids)
		}
		return stopped, nil
	}}
	request("archive")
	request("restore")
	w.poll(ctx)
	if calls != 1 {
		t.Fatal("restore skipped drain")
	}
	request("archive")
	request("purge")
	w.poll(ctx)
	if _, err := runs.RunByRunID(ctx, r.RunID); err != nil {
		t.Fatal(err)
	}
	stopped = true
	w.poll(ctx)
	if _, err := runs.RunByRunID(ctx, r.RunID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if _, err := db.Project(ctx, p.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if _, err := db.Issue(ctx, issue.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}
