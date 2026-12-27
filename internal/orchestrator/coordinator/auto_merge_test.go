package coordinator

import (
	"context"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/run"
	"github.com/version-1/tasq/internal/orchestrator/runner"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
)

type mergeRunner func(context.Context, runner.Task) runner.Result

func (r mergeRunner) Run(ctx context.Context, task runner.Task) runner.Result { return r(ctx, task) }

type unavailableMergeTracker struct{ IssueTracker }

func (unavailableMergeTracker) ReportFailure(context.Context, int64, entity.FailureReport) error {
	return context.DeadlineExceeded
}

func TestAutoMergeLifecycle(t *testing.T) {
	for _, outcome := range []string{"pending", "queued", "cancel-restart", "preparing", "sending", "done", "timeout", "stop", "unknown", "changed", "restart", "lost-reply"} {
		t.Run(outcome, func(t *testing.T) {
			ctx := context.Background()
			store := openTestStore(t)
			const url = "https://github.com/org/repo/pull/42"
			tracker := newFakeTracker([]entity.Issue{{ID: 42, Status: entity.StatusReview, Artifacts: []entity.Artifact{{Type: entity.ArtifactTypePullRequest, DataValue: url}}}})
			started := make(chan struct{})
			agent := mergeRunner(func(ctx context.Context, task runner.Task) runner.Result {
				if task.ResumeThreadID != "previous" || task.ContinueTurns || task.AutoOK || task.AutoMergeURL != url {
					t.Errorf("unexpected task: %+v", task)
				}
				if outcome == "changed" {
					t.Error("ran changed target")
				}
				if task.VerifyMerge {
					if outcome == "stop" {
						task.OnEvent(runner.Event{EventType: "item/completed", PayloadJSON: `{"item":{"type":"agentMessage","text":"NOT_MERGED"}}`})
					}
					return runner.Result{Status: run.StatusSucceeded}
				}
				if outcome == "preparing" {
					close(started)
					<-ctx.Done()
					if task.BeforeMerge() == nil {
						t.Error("cancelled instruction allowed")
					}
					return runner.Result{Status: run.StatusCancelled}
				}
				if err := task.BeforeMerge(); err != nil {
					t.Error(err)
				}
				if outcome == "lost-reply" {
					return runner.Result{Status: run.StatusFailed, Error: "turn/start response lost"}
				}
				if outcome == "sending" {
					close(started)
					<-ctx.Done()
					return runner.Result{Status: run.StatusCancelled}
				}
				if err := task.MergeDelivered(); err != nil {
					t.Error(err)
				}
				close(started)
				switch outcome {
				case "done":
					done := entity.StatusDone
					_, _ = tracker.UpdateIssue(ctx, 42, entity.UpdateIssueInput{Status: &done})
					return runner.Result{Status: run.StatusSucceeded}
				case "stop", "unknown":
					<-ctx.Done()
				}
				return runner.Result{Status: run.StatusFailed, Error: "turn_timeout"}
			})
			d := newTestDispatcherWithTracker(t, store, agent, tracker, 1)
			defer shutdownDispatcher(t, d)
			p := Poller{dispatcher: d, tracker: tracker, store: store}
			if _, err := p.AutoMerge(ctx, 42, "start"); err == nil {
				t.Fatal("accepted without a thread")
			}
			prev := createQueuedRun(t, store, 42)
			if _, err := store.UpdateRunThreadID(ctx, prev.RunID, "previous"); err != nil {
				t.Fatal(err)
			}
			if _, err := p.AutoMerge(ctx, 42, "start"); err == nil {
				t.Fatal("accepted busy issue")
			}
			if _, err := store.UpdateRunStatus(ctx, prev.RunID, run.StatusSucceeded, ""); err != nil {
				t.Fatal(err)
			}
			if state, err := p.AutoMerge(ctx, 42, "start"); err != nil || state != "pending" {
				t.Fatalf("%s %v", state, err)
			}
			if _, err := p.AutoMerge(ctx, 42, "start"); err == nil {
				t.Fatal("accepted twice")
			}
			if outcome == "changed" {
				tracker.issues[42].Artifacts[0].DataValue = url + "1"
			}
			if outcome == "pending" {
				if state, err := p.AutoMerge(ctx, 42, "stop"); err != nil || state != "idle" {
					t.Fatal(state, err)
				}
				if state, err := p.AutoMerge(ctx, 42, ""); err != nil || state != "idle" {
					t.Fatal(state, err)
				}
				return
			}
			r, err := store.CreateRun(ctx, runstore.CreateRunInput{IssueID: 42, Attempt: 2, Workspace: t.TempDir(), AutoMergeURL: url, OrchestratorID: "test"})
			if err != nil {
				t.Fatal(err)
			}
			if outcome == "lost-reply" {
				d.tracker = unavailableMergeTracker{tracker}
				if err := d.Dispatch(ctx, []run.Run{r}); err != nil {
					t.Fatal(err)
				}
				d.wg.Wait()
				if err := p.RecoverAutoMerges(ctx); err != context.DeadlineExceeded {
					t.Fatalf("expected recovery to stop on tracker outage, got %v", err)
				}
				active, err := store.ActiveRuns(ctx)
				if err != nil || len(active) != 1 || active[0].RunID != r.RunID || active[0].Status != run.StatusRunning {
					t.Fatal(active, err)
				}
				d.tracker = tracker
				if err := p.RecoverAutoMerges(ctx); err != nil {
					t.Fatal(err)
				}
			} else if outcome == "cancel-restart" {
				// Simulate a restart after stop returns but before the queued
				// worker has written its terminal status.
				_, cancel := context.WithCancel(ctx)
				d.claimed[r.RunID] = runClaim{cancel: cancel}
				if state, err := p.AutoMerge(ctx, 42, "stop"); err != nil || state != "stopping" {
					t.Fatal(state, err)
				}
				d.release(r.RunID)
				if err := d.Dispatch(ctx, []run.Run{r}); err != nil {
					t.Fatal(err)
				}
				saved, err := store.RunByIssueID(ctx, 42)
				if err != nil || saved.Status != run.StatusCancelled {
					t.Fatal(saved, err)
				}
			} else if outcome == "queued" {
				if state, err := p.AutoMerge(ctx, 42, "stop"); err != nil || state != "idle" {
					t.Fatal(state, err)
				}
				active, err := store.ActiveRuns(ctx)
				if err != nil || len(active) != 0 {
					t.Fatal(active, err)
				}
			} else if outcome == "restart" {
				if _, err := store.UpdateRunStatus(ctx, r.RunID, run.StatusRunning, ""); err != nil {
					t.Fatal(err)
				}
				if err := p.RecoverAutoMerges(ctx); err != nil {
					t.Fatal(err)
				}
			} else if err = d.Dispatch(ctx, []run.Run{r}); err != nil {
				t.Fatal(err)
			}
			if outcome == "stop" || outcome == "unknown" || outcome == "sending" || outcome == "preparing" {
				select {
				case <-started:
				case <-time.After(3 * time.Second):
					t.Fatal("did not start")
				}
				want := "running"
				if outcome == "sending" || outcome == "preparing" {
					want = "pending"
				}
				if state, err := p.AutoMerge(ctx, 42, ""); state != want || err != nil {
					t.Fatalf("%s %v", state, err)
				}
				if state, err := p.AutoMerge(ctx, 42, "stop"); state != "stopping" || err != nil {
					t.Fatalf("%s %v", state, err)
				}
			}
			d.wg.Wait()
			i, _ := tracker.Issue(ctx, 42)
			switch outcome {
			case "done":
				if i.Status != entity.StatusDone {
					t.Fatal(i.Status)
				}
			case "timeout", "changed", "restart", "lost-reply":
				if i.Status != entity.StatusBlocked || len(tracker.comments[42]) != 1 {
					t.Fatal(i.Status)
				}
			default:
				state, err := p.AutoMerge(ctx, 42, "")
				if err != nil || i.AutoMergeURL != "" || i.Status != entity.StatusReview || (state == "unverified") != (outcome == "unknown" || outcome == "sending") {
					t.Fatalf("%s %s %v", state, i.Status, err)
				}
			}
		})
	}
}
