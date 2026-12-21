package coordinator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/issue/api"
	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/issue/store"
	"github.com/version-1/tasq/internal/orchestrator/run"
	"github.com/version-1/tasq/internal/orchestrator/runner"
	"github.com/version-1/tasq/internal/orchestrator/tracker"
	"github.com/version-1/tasq/internal/orchestrator/workflow"
	"github.com/version-1/tasq/internal/projectlock"
)

func TestProjectDeletionDuringAndAfterDispatch(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	issues, err := store.OpenMigrated(ctx, filepath.Join(dir, "issues.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer issues.Close()
	project, err := issues.CreateProject(ctx, entity.CreateProjectInput{Key: "TEST", Name: "test", Location: dir})
	if err != nil {
		t.Fatal(err)
	}
	issue, err := issues.CreateIssue(ctx, entity.CreateIssueInput{ProjectID: project.ID, Title: "work", Status: entity.StatusReady})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api.NewServer(issues).WithProjectLocks(dir).Handler())
	defer server.Close()
	client := tracker.NewClient(server.URL)
	runs := openTestStore(t)
	queued := createQueuedRun(t, runs, issue.ID)
	other := createQueuedRun(t, runs, issue.ID+100)
	worker := waitingRunner{make(chan struct{})}
	dispatcher, err := NewDispatcher(DispatcherConfig{
		Tracker:           client,
		Store:             runs,
		Runner:            worker,
		WorkflowResolver:  staticWorkflowResolver(testWorkflowDefinition()),
		MaxConcurrentRuns: 1,
		ProjectLockDir:    dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer dispatcher.cancel()
	if err := dispatcher.Dispatch(ctx, []run.Run{queued}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-worker.started:
	case <-time.After(3 * time.Second):
		t.Fatal("runner did not start")
	}
	remove := func(want int) {
		req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/v1/projects/%d", server.URL, project.ID), nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("delete status %d, want %d", resp.StatusCode, want)
		}
	}
	remove(http.StatusConflict)
	shutdownDispatcher(t, dispatcher)
	remove(http.StatusNoContent)
	if _, err := runs.RunByRunID(ctx, queued.RunID); err != nil {
		t.Fatalf("before reconciliation: %v", err)
	}
	for range 2 {
		if err := DeletionReconciler(client, runs)(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := runs.RunByRunID(ctx, queued.RunID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("deleted run: %v", err)
	}
	if _, err := runs.RunByRunID(ctx, other.RunID); err != nil {
		t.Fatalf("unconfirmed run: %v", err)
	}
}

type waitingRunner struct{ started chan struct{} }

func (r waitingRunner) Run(ctx context.Context, _ runner.Task) runner.Result {
	close(r.started)
	<-ctx.Done()
	return runner.Result{Status: run.StatusFailed}
}

func TestQueueIssueLocksProjectDuringSetup(t *testing.T) {
	manager := newTestWorkspaceManager(t)
	poller := newTestPoller(t, openTestStore(t), manager, nil)
	poller.locks = projectlock.Directory(t.TempDir())
	setupFailed := errors.New("setup failed")
	poller.workflow = workflowResolverFunc(func(_ context.Context, id int64) (workflow.Definition, error) {
		if lock, err := poller.locks.TryDelete(id); !errors.Is(err, syscall.EWOULDBLOCK) {
			if lock != nil {
				lock.Close()
			}
			t.Fatalf("expected deletion to be locked, got %v", err)
		}
		return workflow.Definition{}, setupFailed
	})
	if _, err := poller.queueIssue(t.Context(), entity.Issue{ID: 42, ProjectID: 1}); !errors.Is(err, setupFailed) {
		t.Fatalf("setup error: %v", err)
	}
	lock, err := poller.locks.TryDelete(1)
	if err != nil {
		t.Fatal(err)
	}
	lock.Close()
}
