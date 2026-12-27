package coordinator

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"sync"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/run"
	"github.com/version-1/tasq/internal/orchestrator/runner"
)

const unverified = "Auto Merge stopped: merge result unverified"

// AutoMerge serializes requests with queue creation and dispatch.
func (p *Poller) AutoMerge(ctx context.Context, id int64, action string) (string, error) {
	d, ok := p.dispatcher.(*Dispatcher)
	if !ok {
		return "", errors.New("dispatcher unavailable")
	}
	if action == "stop" {
		// Interrupt claimed runs without waiting for unrelated poll work.
		latest, err := p.store.RunByIssueID(ctx, id)
		if err == nil && latest.AutoMergeURL != "" {
			if state, err := d.mergeState(latest, true); state == "stopping" || err != nil {
				return state, err
			}
		}
	}
	if action == "start" || action == "stop" {
		p.pollMu.Lock()
		defer p.pollMu.Unlock()
	}
	latest, err := p.store.RunByIssueID(ctx, id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if latest.AutoMergeURL != "" && (latest.Status == run.StatusRunning || latest.Status == run.StatusQueued) {
		state, err := d.mergeState(latest, action == "stop")
		if err != nil {
			return "", err
		}
		if action == "" || (action == "stop" && state == "stopping") {
			return state, nil
		}
		if action != "stop" || latest.Status == run.StatusRunning {
			return "", errors.New("Auto Merge unavailable: " + state)
		}
	}
	issue, err := p.tracker.Issue(ctx, id)
	if err != nil {
		return "", err
	}
	if action == "stop" {
		if issue.AutoMergeURL == "" {
			return "", errors.New("no pending Auto Merge request")
		}
		if latest.Status == run.StatusQueued && latest.AutoMergeURL != "" {
			if _, err := d.store.UpdateRunStatus(ctx, latest.RunID, run.StatusCancelled, ""); err != nil {
				return "", err
			}
		}
		if err := d.clearPendingMerge(ctx, id); err != nil {
			return "", err
		}
		return "idle", nil
	}
	state, err := d.mergeAvailability(ctx, issue, latest)
	if err != nil || action == "" {
		return state, err
	}
	if action != "start" || (state != "idle" && state != "unverified") {
		return "", errors.New("Auto Merge unavailable: " + state)
	}
	target := issue.ReviewPR()
	if _, err = d.tracker.UpdateIssue(ctx, id, entity.UpdateIssueInput{AutoMergeURL: &target}); err != nil {
		return "", err
	}
	p.RequestRefresh()
	return "pending", nil
}

// The stop handler and runner must both observe durable cancellation before
// acknowledging a stop or releasing the claim for a new request.
type mergeStop struct {
	clear func() error
}

func (d *Dispatcher) mergeState(r run.Run, stop bool) (string, error) {
	d.mu.Lock()
	claim := d.claimed[r.RunID]
	if stop && claim.stop == nil && claim.cancel != nil {
		delivered := claim.delivered
		claim.stop = &mergeStop{clear: sync.OnceValue(func() error {
			if delivered {
				return nil
			}
			return d.clearPendingMerge(context.Background(), r.IssueID)
		})}
		d.claimed[r.RunID] = claim
		claim.cancel()
	}
	d.mu.Unlock()
	if claim.stop != nil {
		if stop {
			if err := claim.stop.clear(); err != nil {
				return "", err
			}
		}
		return "stopping", nil
	}
	if !claim.delivered {
		return "pending", nil
	}
	return "running", nil
}

func (d *Dispatcher) mergeAvailability(ctx context.Context, issue entity.Issue, latest run.Run) (string, error) {
	switch {
	case issue.AutoMergeURL != "":
		return "pending", nil
	case latest.Status == run.StatusRunning || latest.Status == run.StatusQueued:
		return "busy", nil
	case issue.ReviewPR() == "":
		return "invalid", nil
	}
	thread, err := d.store.LatestResumeThreadIDByIssueID(ctx, issue.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if thread == "" {
		return "no_session", nil
	}
	if latest.Error == unverified {
		return "unverified", nil
	}
	return "idle", nil
}

// RecoverAutoMerges runs once before polling. A lost process may already
// have submitted the merge, so never replay its turn.
func (p *Poller) RecoverAutoMerges(ctx context.Context) error {
	d, ok := p.dispatcher.(*Dispatcher)
	if !ok {
		return errors.New("dispatcher unavailable")
	}
	runs, err := p.store.ActiveRuns(ctx)
	if err != nil {
		return err
	}
	for _, r := range runs {
		if r.Status == run.StatusRunning && r.AutoMergeURL != "" {
			reason := "Auto Merge interrupted by orchestrator restart. Check the PR before retrying."
			if err := d.failMerge(ctx, r, reason, reason); err != nil {
				return err
			}
		}
	}
	return nil
}

// Keep the run active until the tracker has consumed the pending request.
// Recovery can safely repeat the report with the same operation ID.
func (d *Dispatcher) failMerge(ctx context.Context, r run.Run, message, reason string) error {
	if err := d.reportFailure(ctx, r, reason); err != nil {
		return err
	}
	if _, err := d.store.UpdateRunStatus(ctx, r.RunID, run.StatusFailed, message); err != nil {
		return err
	}
	d.recordEvent(r.RunID, string(run.StatusFailed), message, "")
	return nil
}

func (d *Dispatcher) clearPendingMerge(ctx context.Context, id int64) error {
	empty := ""
	_, err := d.tracker.UpdateIssue(ctx, id, entity.UpdateIssueInput{AutoMergeURL: &empty})
	return err
}

func (d *Dispatcher) mergeCallbacks(task *runner.Task) {
	task.BeforeMerge = func() error {
		current, err := d.tracker.Issue(context.Background(), task.Issue.ID)
		if err != nil {
			return err
		}
		if current.ReviewPR() != task.AutoMergeURL || current.AutoMergeURL != task.AutoMergeURL {
			return errors.New("Auto Merge target changed")
		}
		// After this point startTurn might reach the server even if its reply is lost.
		d.mu.Lock()
		defer d.mu.Unlock()
		claim := d.claimed[task.RunID]
		if claim.stop != nil {
			return context.Canceled
		}
		claim.sending = true
		d.claimed[task.RunID] = claim
		return nil
	}
	task.MergeDelivered = func() error {
		empty := ""
		off := false
		if _, err := d.tracker.UpdateIssue(context.Background(), task.Issue.ID, entity.UpdateIssueInput{AutoMergeURL: &empty, AutoOK: &off}); err != nil {
			return err
		}
		d.mu.Lock()
		claim := d.claimed[task.RunID]
		claim.delivered = true
		d.claimed[task.RunID] = claim
		d.mu.Unlock()
		d.recordEvent(task.RunID, "auto_merge", "Auto Merge instruction delivered", "")
		return nil
	}
}

func (d *Dispatcher) finishMerge(task runner.Task, result runner.Result) runner.Result {
	d.mu.Lock()
	claim := d.claimed[task.RunID]
	if claim.cancel != nil {
		claim.cancel()
	}
	claim.cancel = nil
	d.claimed[task.RunID] = claim
	d.mu.Unlock()
	if claim.stop != nil {
		err := claim.stop.clear()
		if !claim.sending {
			if err != nil {
				return runner.Result{Status: run.StatusFailed, Error: err.Error()}
			}
			return runner.Result{Status: run.StatusCancelled}
		}
		verified := d.verifyStoppedMerge(task)
		if err != nil && !claim.delivered && verified.Status != run.StatusSucceeded {
			return runner.Result{Status: run.StatusFailed, Error: err.Error()}
		}
		return verified
	}
	if result.Status != run.StatusSucceeded {
		return runner.Result{Status: run.StatusFailed, Error: result.Error}
	}
	current, err := d.tracker.Issue(context.Background(), task.Issue.ID)
	if err != nil {
		return runner.Result{Status: run.StatusFailed, Error: err.Error()}
	}
	if !claim.delivered || current.Status == entity.StatusReview {
		return runner.Result{Status: run.StatusFailed, Error: "Auto Merge ended without reporting an outcome"}
	}
	return result
}

func (d *Dispatcher) verifyStoppedMerge(task runner.Task) runner.Result {
	task.VerifyMerge = true
	task.BeforeMerge = nil
	task.MergeDelivered = nil
	original := task.OnEvent
	confirmed := false
	task.OnEvent = func(event runner.Event) {
		original(event)
		if event.EventType != "item/completed" {
			return
		}
		var payload struct{ Item struct{ Type, Text string } }
		if json.Unmarshal([]byte(event.PayloadJSON), &payload) == nil && payload.Item.Type == "agentMessage" {
			confirmed = strings.TrimSpace(payload.Item.Text) == "NOT_MERGED"
		}
	}
	result := d.runner.Run(d.runCtx, task)
	current, err := d.tracker.Issue(context.Background(), task.Issue.ID)
	if err == nil && current.Status == entity.StatusDone {
		return runner.Result{Status: run.StatusSucceeded}
	}
	if err == nil && confirmed && result.Status == run.StatusSucceeded {
		return runner.Result{Status: run.StatusCancelled}
	}
	return runner.Result{Status: run.StatusCancelled, Error: unverified}
}

func (d *Dispatcher) finishMergePreparation(task runner.Task, stored run.Run, cause error) {
	result := d.finishMerge(task, runner.Result{Status: run.StatusFailed, Error: cause.Error()})
	if result.Status == run.StatusCancelled {
		if _, err := d.store.UpdateRunStatus(context.Background(), stored.RunID, result.Status, ""); err != nil {
			d.failRun(stored, err.Error())
		}
		return
	}
	d.failRun(stored, result.Error)
}
