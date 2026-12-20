package coordinator

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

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
	if action == "start" {
		p.pollMu.Lock()
		defer p.pollMu.Unlock()
	}
	latest, err := p.store.RunByIssueID(ctx, id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if latest.AutoMergeURL != "" && latest.Status == run.StatusRunning {
		state := d.mergeState(latest.RunID, action == "stop")
		if action == "" || (action == "stop" && state == "stopping") {
			return state, nil
		}
		return "", errors.New("Auto Merge unavailable: " + state)
	}
	if action == "stop" {
		return "", errors.New("no active Auto Merge run")
	}
	issue, err := p.tracker.Issue(ctx, id)
	if err != nil {
		return "", err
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

// Stopping must not wait for unrelated workspace preparation or tracker I/O.
func (d *Dispatcher) mergeState(runID string, stop bool) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	claim := d.claimed[runID]
	if claim.stopping {
		return "stopping"
	}
	if !claim.delivered {
		return "pending"
	}
	if stop && claim.cancel != nil {
		claim.stopping = true
		d.claimed[runID] = claim
		claim.cancel()
		return "stopping"
	}
	return "running"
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
			d.failRun(r, "Auto Merge interrupted by orchestrator restart. Check the PR before retrying.")
		}
	}
	return nil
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
	if claim.stopping {
		return d.verifyStoppedMerge(task)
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
