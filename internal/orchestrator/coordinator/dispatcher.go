package coordinator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/repository"
	"github.com/version-1/tasq/internal/orchestrator/run"
	"github.com/version-1/tasq/internal/orchestrator/runner"
	"github.com/version-1/tasq/internal/orchestrator/workflow"
	"github.com/version-1/tasq/internal/orchestrator/workspace"
	"github.com/version-1/tasq/internal/projectlock"
)

const dispatcherShutdownTimeout = 30 * time.Second
const maxRunnerEventLogPayloadLength = 2000
const ignoredRunnerEventTypeAgentMessageDelta = "item/agentMessage/delta"
const maxContinuationChangeRequests = 20

type IssueReader interface {
	Issue(ctx context.Context, id int64) (entity.Issue, error)
}

type IssueUpdater interface {
	UpdateIssue(ctx context.Context, id int64, input entity.UpdateIssueInput) (entity.Issue, error)
	CreateComment(ctx context.Context, issueID int64, input entity.CreateCommentInput) (entity.Comment, error)
	ChangeRequestsByIssueID(ctx context.Context, issueID int64, status entity.ChangeRequestStatus, limit int) ([]entity.ChangeRequest, error)
	UpdateChangeRequest(ctx context.Context, id int64, input entity.UpdateChangeRequestInput) (entity.ChangeRequest, error)
}

type IssueTracker interface {
	Project(ctx context.Context, id int64) (entity.Project, error)
	IssueReader
	IssueUpdater
}

type DispatchStore interface {
	UpdateRunStatus(ctx context.Context, runID string, status run.Status, errText string) (run.Run, error)
	UpdateRunThreadID(ctx context.Context, runID string, threadID string) (run.Run, error)
	RecordRunnerEvent(ctx context.Context, runID string, eventType string, message string, payloadJSON string) error
	LatestResumeThreadIDByIssueID(ctx context.Context, issueID int64) (string, error)
	RunsByIssueID(ctx context.Context, issueID int64) ([]run.Run, error)
}

type WorkflowResolver interface {
	Resolve(ctx context.Context, projectID int64) (workflow.Definition, error)
}

type runClaim struct {
	unlock              func()
	delivered, stopping bool
	projectID           int64
	issueID             int64
	cancel              context.CancelFunc
}

type Dispatcher struct {
	locks             projectlock.Directory
	managed           ManagedWorkspaces
	tracker           IssueTracker
	store             DispatchStore
	runner            runner.Runner
	workflowResolver  WorkflowResolver
	tasqCommand       string
	maxConcurrentRuns int

	mu      sync.Mutex
	claimed map[string]runClaim
	runCtx  context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

type DispatcherConfig struct {
	ProjectLockDir    string
	Managed           ManagedWorkspaces
	Tracker           IssueTracker
	Store             DispatchStore
	Runner            runner.Runner
	WorkflowResolver  WorkflowResolver
	TasqCommand       string
	MaxConcurrentRuns int
}

func NewDispatcher(config DispatcherConfig) (*Dispatcher, error) {
	if config.Tracker == nil {
		return nil, errors.New("tracker is required")
	}
	if config.Store == nil {
		return nil, errors.New("store is required")
	}
	if config.Runner == nil {
		return nil, errors.New("runner is required")
	}
	if config.WorkflowResolver == nil {
		return nil, errors.New("workflow resolver is required")
	}
	if config.MaxConcurrentRuns <= 0 {
		return nil, errors.New("max concurrent runs must be positive")
	}
	if config.TasqCommand == "" {
		config.TasqCommand = "tq"
	}
	runCtx, cancel := context.WithCancel(context.Background())
	return &Dispatcher{
		locks:             projectlock.Directory(config.ProjectLockDir),
		managed:           config.Managed,
		tracker:           config.Tracker,
		store:             config.Store,
		runner:            config.Runner,
		workflowResolver:  config.WorkflowResolver,
		tasqCommand:       config.TasqCommand,
		maxConcurrentRuns: config.MaxConcurrentRuns,
		claimed:           make(map[string]runClaim),
		runCtx:            runCtx,
		cancel:            cancel,
	}, nil
}

func (d *Dispatcher) Dispatch(ctx context.Context, activeRuns []run.Run) error {
	if len(activeRuns) == 0 {
		return nil
	}
	runningCount := 0
	var queuedRuns []run.Run
	for _, activeRun := range activeRuns {
		switch activeRun.Status {
		case run.StatusRunning:
			runningCount++
		case run.StatusQueued:
			queuedRuns = append(queuedRuns, activeRun)
		}
	}
	if len(queuedRuns) == 0 {
		return nil
	}
	sort.SliceStable(queuedRuns, func(i, j int) bool {
		// Retry failed preparation behind fresh work, oldest retry first.
		if (queuedRuns[i].Error == "") != (queuedRuns[j].Error == "") {
			return queuedRuns[i].Error == ""
		}
		if queuedRuns[i].Error != "" && !queuedRuns[i].UpdatedAt.Equal(queuedRuns[j].UpdatedAt) {
			return queuedRuns[i].UpdatedAt.Before(queuedRuns[j].UpdatedAt)
		}
		if queuedRuns[i].CreatedAt.Equal(queuedRuns[j].CreatedAt) {
			return queuedRuns[i].ID < queuedRuns[j].ID
		}
		return queuedRuns[i].CreatedAt.Before(queuedRuns[j].CreatedAt)
	})

	limit, err := currentLimit(ctx, d.tracker, d.maxConcurrentRuns)
	if err != nil {
		return err
	}
	availableSlots := limit - runningCount - d.claimedCount()
	if availableSlots <= 0 {
		return nil
	}
	for _, queuedRun := range queuedRuns {
		if availableSlots <= 0 {
			break
		}
		if !d.claim(queuedRun.RunID) {
			continue
		}
		issue, err := d.tracker.Issue(ctx, queuedRun.IssueID)
		if err != nil {
			d.release(queuedRun.RunID)
			return fmt.Errorf("fetch issue %d for run %s: %w", queuedRun.IssueID, queuedRun.RunID, err)
		}
		if queuedRun.AutoMergeURL != "" && (issue.ReviewPR() != queuedRun.AutoMergeURL || issue.AutoMergeURL != queuedRun.AutoMergeURL) {
			d.failRun(queuedRun, "Auto Merge target changed")
			d.release(queuedRun.RunID)
			continue
		}
		if queuedRun.AutoMergeURL == "" && issue.Status != entity.StatusReady && issue.Status != entity.StatusInProgress {
			_, err := d.store.UpdateRunStatus(ctx, queuedRun.RunID, run.StatusCancelled, "issue is no longer ready")
			d.release(queuedRun.RunID)
			if err != nil {
				return err
			}
			continue
		}
		// Hold the project through the final readiness check and execution.
		if d.locks != "" {
			lock, err := d.locks.Use(issue.ProjectID)
			if err != nil {
				d.release(queuedRun.RunID)
				return fmt.Errorf("lock project %d: %w", issue.ProjectID, err)
			}
			d.mu.Lock()
			d.claimed[queuedRun.RunID] = runClaim{unlock: func() { lock.Close() }}
			d.mu.Unlock()
		}
		// Persisted runs may predate migration or a change in project readiness.
		project, err := d.tracker.Project(ctx, issue.ProjectID)
		if err != nil {
			d.release(queuedRun.RunID)
			return fmt.Errorf("fetch project %d for run %s: %w", issue.ProjectID, queuedRun.RunID, err)
		}
		var roots []string
		if project.Remote != "" && project.Status == entity.ProjectReady && d.managed != nil {
			if err = d.managed.Validate(ctx, project, issue.ID, queuedRun.Workspace); err == nil {
				roots, err = repository.WritableRoots(ctx, queuedRun.Workspace)
			}
		}
		if err != nil {
			log.Printf("managed sandbox validation failed run=%s: %v", queuedRun.RunID, err)
		}
		if project.Status != entity.ProjectReady || (project.Remote != "") != (d.managed != nil) || (project.Remote != "" && (err != nil || len(roots) == 0)) {
			if queuedRun.AutoMergeURL != "" {
				d.failRun(queuedRun, errSkipProject.Error())
				d.release(queuedRun.RunID)
				continue
			}
			_, err := d.store.UpdateRunStatus(ctx, queuedRun.RunID, run.StatusCancelled, errSkipProject.Error())
			d.release(queuedRun.RunID)
			if err != nil {
				return err
			}
			continue
		}
		definition, err := d.workflowResolver.Resolve(ctx, issue.ProjectID)
		if err != nil {
			if queuedRun.AutoMergeURL != "" {
				d.failRun(queuedRun, err.Error())
			} else if issue.AutoOKPending {
				d.failAutoOKRun(ctx, queuedRun, issue, err)
			}
			d.release(queuedRun.RunID)
			return fmt.Errorf("resolve workflow for project %d run %s: %w", issue.ProjectID, queuedRun.RunID, err)
		}
		if project.Remote != "" && d.projectAtLimit(issue.ProjectID, definition.Config.MaxConcurrentRuns) {
			d.release(queuedRun.RunID)
			continue
		}
		task, err := d.taskForRun(ctx, queuedRun, issue, definition)
		if err != nil {
			if queuedRun.AutoMergeURL != "" {
				d.failRun(queuedRun, err.Error())
			} else if issue.AutoOKPending {
				d.failAutoOKRun(ctx, queuedRun, issue, err)
			}
			d.release(queuedRun.RunID)
			return err
		}
		task.WritableRoots = roots
		d.wg.Add(1)
		runCtx, cancel := context.WithCancel(d.runCtx)
		d.mu.Lock()
		d.claimed[queuedRun.RunID] = runClaim{unlock: d.claimed[queuedRun.RunID].unlock, issueID: queuedRun.IssueID, cancel: cancel, projectID: issue.ProjectID}
		d.mu.Unlock()
		go d.startRun(runCtx, queuedRun, task, project)
		availableSlots--
	}
	return nil
}

func (d *Dispatcher) Shutdown(ctx context.Context) error {
	d.cancel()
	done := make(chan struct{})
	go func() {
		d.wg.Wait()
		close(done)
	}()
	timeout := dispatcherShutdownTimeout
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
		if timeout <= 0 {
			timeout = dispatcherShutdownTimeout
		}
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return fmt.Errorf("dispatcher shutdown timed out after %s", timeout)
	}
}

func (d *Dispatcher) startRun(runCtx context.Context, storedRun run.Run, task runner.Task, project entity.Project) {
	defer d.wg.Done()
	defer d.release(storedRun.RunID)
	autoOKDelivered := false
	if task.AutoMergeURL != "" {
		d.mergeCallbacks(&task)
	}
	if task.AutoOK {
		task.OnAutoOKStarting = func() error {
			if err := claimAutoOK(context.Background(), d.tracker, task.Issue); err != nil {
				return err
			}
			return nil
		}
		task.OnAutoOKDelivered = func() error {
			if err := completeAutoOK(context.Background(), d.tracker, task.Issue, nil); err != nil {
				return err
			}
			autoOKDelivered = true
			d.recordEvent(storedRun.RunID, "auto_ok_reply", "Auto OK: sent ok and resumed", "")
			return nil
		}
	}
	defer func() {
		if value := recover(); value != nil {
			message := fmt.Sprintf("runner panic: %v", value)
			if task.AutoOK && !autoOKDelivered {
				_ = completeAutoOK(context.Background(), d.tracker, task.Issue, errors.New(message))
			}
			d.failRun(storedRun, message)
		}
	}()

	// Leave the run queued on hook failure. The next poll re-resolves
	// settings and retries before claiming continuation requests.
	if err := workspace.RunManagedHook(runCtx, task.Hooks.BeforeRun, task.Workspace.Path, task.Hooks.Timeout, task.WritableRoots); err != nil {
		if task.AutoMergeURL != "" {
			d.failRun(storedRun, err.Error())
			return
		}
		log.Printf("before_run run=%s: %v", storedRun.RunID, err)
		if _, saveErr := d.store.UpdateRunStatus(context.Background(), task.RunID, run.StatusQueued, "before_run: "+err.Error()); saveErr != nil {
			log.Printf("record before_run failure: %v", saveErr)
		}
		d.recordEvent(storedRun.RunID, "before_run_failed", err.Error(), "")
		return
	}
	if task.Hooks.BeforeRun != "" {
		if err := d.refreshRoots(runCtx, project, &task); err != nil {
			if task.AutoMergeURL != "" {
				d.failRun(storedRun, err.Error())
				return
			}
			d.recordEvent(task.RunID, "before_run_failed", err.Error(), "")
			return
		}
	}
	if !task.AutoOK && task.AutoMergeURL == "" {
		requests, err := d.claimContinuationChangeRequests(context.Background(), storedRun)
		if err != nil {
			log.Printf("claim change requests: %v", err)
			return
		}
		task.ChangeRequests = requests
	}
	if _, err := d.store.UpdateRunStatus(context.Background(), storedRun.RunID, run.StatusRunning, ""); err != nil {
		log.Printf("orchestrator dispatch update running failed run=%s: %v", storedRun.RunID, err)
		if task.AutoOK {
			d.failAutoOKRun(context.Background(), storedRun, task.Issue, err)
		}
		return
	}
	d.recordEvent(storedRun.RunID, "running", "runner started", "")

	task.OnEvent = func(event runner.Event) {
		if !shouldKeepRunnerEvent(event) {
			return
		}
		logRunnerEvent(storedRun.RunID, event)
		d.recordEvent(storedRun.RunID, event.EventType, event.Message, event.PayloadJSON)
	}
	result := d.runAgent(runCtx, task, project)
	if task.AutoOK && !autoOKDelivered {
		cause := result.Error
		if cause == "" {
			cause = "Auto OK run ended before the reply was accepted"
		}
		if err := completeAutoOK(context.Background(), d.tracker, task.Issue, errors.New(cause)); err != nil {
			log.Printf("orchestrator Auto OK failure issue=%d: %v", task.Issue.ID, err)
		}
		result = runner.Result{Status: run.StatusFailed, Error: cause}
	}
	if task.AutoMergeURL == "" && runCtx.Err() != nil && d.runCtx.Err() == nil {
		result = runner.Result{Status: run.StatusCancelled, Error: "project archived"}
	}
	if result.Status == "" {
		result.Status = run.StatusFailed
		if result.Error == "" {
			result.Error = "runner returned empty status"
		}
	}
	if _, err := d.store.UpdateRunStatus(context.Background(), storedRun.RunID, result.Status, result.Error); err != nil {
		log.Printf("orchestrator dispatch update terminal failed run=%s status=%s: %v", storedRun.RunID, result.Status, err)
		return
	}
	d.recordEvent(storedRun.RunID, string(result.Status), result.Error, "")
	if result.Status == run.StatusFailed {
		d.blockRunnableIssue(context.Background(), storedRun, result.Error)
	}
}

func (d *Dispatcher) taskForRun(ctx context.Context, storedRun run.Run, issue entity.Issue, definition workflow.Definition) (runner.Task, error) {
	resumeThreadID, err := d.store.LatestResumeThreadIDByIssueID(ctx, storedRun.IssueID)
	if errors.Is(err, sql.ErrNoRows) {
		resumeThreadID = ""
	} else if err != nil {
		return runner.Task{}, fmt.Errorf("read resume thread id for issue %d run %s: %w", storedRun.IssueID, storedRun.RunID, err)
	}
	if storedRun.AutoMergeURL != "" && resumeThreadID == "" {
		return runner.Task{}, errors.New("Auto Merge requires a previous thread")
	}
	if issue.AutoOKPending && resumeThreadID == "" {
		return runner.Task{}, errors.New("Auto OK requires a previous thread to resume")
	}
	return runner.Task{
		AutoMergeURL:    storedRun.AutoMergeURL,
		AutoOK:          issue.AutoOKPending,
		Issue:           issue,
		Attempt:         storedRun.Attempt,
		RunID:           storedRun.RunID,
		Workspace:       workspace.Workspace{Path: storedRun.Workspace, WorkspaceKey: issueIdentifier(storedRun.IssueID)},
		PromptTemplate:  definition.PromptTemplate,
		TaskWorkPrompt:  definition.Config.Tasq.TaskWorkPrompt,
		TasqCommand:     d.tasqCommand,
		ResumeThreadID:  resumeThreadID,
		Hooks:           hookConfig(definition.Config),
		Model:           definition.Config.Model,
		ReasoningEffort: definition.Config.ReasoningEffort,
		StallTimeout:    definition.Config.StallTimeout,
		MaxTurns:        definition.Config.MaxTurns,
		ContinueTurns:   definition.Config.ContinuationTurns && !issue.AutoOKPending && storedRun.AutoMergeURL == "",
		Command:         definition.Config.CodexCommand,
		ReadTimeout:     definition.Config.CodexReadTimeout,
		TurnTimeout:     definition.Config.CodexTurnTimeout,
	}, nil
}

func (d *Dispatcher) failAutoOKRun(ctx context.Context, storedRun run.Run, issue entity.Issue, cause error) {
	if err := completeAutoOK(ctx, d.tracker, issue, cause); err != nil {
		log.Printf("orchestrator Auto OK failure issue=%d: %v", issue.ID, err)
	}
	if _, err := d.store.UpdateRunStatus(ctx, storedRun.RunID, run.StatusFailed, cause.Error()); err != nil {
		log.Printf("orchestrator Auto OK update run failed run=%s: %v", storedRun.RunID, err)
	}
}

func (d *Dispatcher) claimContinuationChangeRequests(ctx context.Context, storedRun run.Run) ([]entity.ChangeRequest, error) {
	runs, err := d.store.RunsByIssueID(ctx, storedRun.IssueID)
	if err != nil {
		return nil, fmt.Errorf("list runs for issue %d run %s: %w", storedRun.IssueID, storedRun.RunID, err)
	}
	if !hasPriorRun(runs, storedRun.RunID) {
		return nil, nil
	}
	openRequests, err := d.tracker.ChangeRequestsByIssueID(ctx, storedRun.IssueID, entity.ChangeRequestOpen, maxContinuationChangeRequests)
	if err != nil {
		return nil, fmt.Errorf("list open change requests for issue %d run %s: %w", storedRun.IssueID, storedRun.RunID, err)
	}
	claimed := make([]entity.ChangeRequest, 0, len(openRequests))
	for _, request := range openRequests {
		status := entity.ChangeRequestInProgress
		updated, err := d.tracker.UpdateChangeRequest(ctx, request.ID, entity.UpdateChangeRequestInput{Status: &status})
		if err != nil {
			return nil, fmt.Errorf("claim change request %d for run %s: %w", request.ID, storedRun.RunID, err)
		}
		claimed = append(claimed, updated)
	}
	return claimed, nil
}

func hasPriorRun(runs []run.Run, currentRunID string) bool {
	for _, storedRun := range runs {
		if storedRun.RunID != currentRunID {
			return true
		}
	}
	return false
}

func (d *Dispatcher) failRun(storedRun run.Run, message string) {
	if _, err := d.store.UpdateRunStatus(context.Background(), storedRun.RunID, run.StatusFailed, message); err != nil {
		log.Printf("orchestrator dispatch update panic failed run=%s: %v", storedRun.RunID, err)
		return
	}
	d.recordEvent(storedRun.RunID, string(run.StatusFailed), message, "")
	d.blockRunnableIssue(context.Background(), storedRun, message)
}

func (d *Dispatcher) blockRunnableIssue(ctx context.Context, storedRun run.Run, errText string) {
	issue, err := d.tracker.Issue(ctx, storedRun.IssueID)
	if err != nil {
		log.Printf("orchestrator dispatch fetch issue failed run=%s issue=%d: %v", storedRun.RunID, storedRun.IssueID, err)
		return
	}
	merge := storedRun.AutoMergeURL != ""
	if (merge && issue.Status != entity.StatusReview) || (!merge && !shouldBlockFailedRunIssue(issue.Status)) {
		return
	}
	blocked := entity.StatusBlocked
	if _, err := d.tracker.UpdateIssue(ctx, storedRun.IssueID, failureUpdate(blocked, merge)); err != nil {
		log.Printf("orchestrator dispatch block issue failed run=%s issue=%d: %v", storedRun.RunID, storedRun.IssueID, err)
		return
	}
	body := failureCommentBody(storedRun.RunID, errText)
	if _, err := d.tracker.CreateComment(ctx, storedRun.IssueID, entity.CreateCommentInput{
		Author: "tasq-orchestrator",
		Type:   entity.CommentBlocker,
		Body:   body,
	}); err != nil {
		log.Printf("orchestrator dispatch comment issue failure failed run=%s issue=%d: %v", storedRun.RunID, storedRun.IssueID, err)
	}
}

func failureUpdate(status entity.Status, merge bool) entity.UpdateIssueInput {
	input := entity.UpdateIssueInput{Status: &status}
	if merge {
		off := false
		input.AutoOK = &off
	}
	return input
}

func shouldBlockFailedRunIssue(status entity.Status) bool {
	return status == entity.StatusReady || status == entity.StatusInProgress
}

func failureCommentBody(runID string, errText string) string {
	if errText == "" {
		errText = "runner failed without an error message"
	}
	const maxErrorLength = 4000
	if len(errText) > maxErrorLength {
		errText = errText[:maxErrorLength] + "... truncated"
	}
	return fmt.Sprintf("Orchestrator marked this issue blocked because runner run %s failed.\n\nError: %s", runID, errText)
}

func (d *Dispatcher) recordEvent(runID string, eventType string, message string, payloadJSON string) {
	if err := d.store.RecordRunnerEvent(context.Background(), runID, eventType, message, payloadJSON); err != nil {
		log.Printf("orchestrator dispatch record event failed run=%s event=%s: %v", runID, eventType, err)
	}
	if eventType != "session_started" {
		return
	}
	threadID := strings.TrimPrefix(message, "thread_id=")
	if threadID == "" || threadID == message {
		return
	}
	if _, err := d.store.UpdateRunThreadID(context.Background(), runID, threadID); err != nil {
		log.Printf("orchestrator dispatch update thread id failed run=%s: %v", runID, err)
	}
}

func logRunnerEvent(runID string, event runner.Event) {
	if !shouldKeepRunnerEvent(event) {
		return
	}
	log.Print(formatRunnerEventLog(runID, event))
}

func shouldKeepRunnerEvent(event runner.Event) bool {
	return event.EventType != ignoredRunnerEventTypeAgentMessageDelta
}

func formatRunnerEventLog(runID string, event runner.Event) string {
	if event.PayloadJSON == "" {
		return fmt.Sprintf("orchestrator runner event run=%s event=%s message=%q", runID, event.EventType, event.Message)
	}
	return fmt.Sprintf(
		"orchestrator runner event run=%s event=%s message=%q payload=%s",
		runID,
		event.EventType,
		event.Message,
		truncateLogPayload(event.PayloadJSON),
	)
}

func truncateLogPayload(payload string) string {
	if len(payload) <= maxRunnerEventLogPayloadLength {
		return payload
	}
	return payload[:maxRunnerEventLogPayloadLength] + "... truncated"
}

func (d *Dispatcher) claim(runID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.claimed[runID]; ok {
		return false
	}
	d.claimed[runID] = runClaim{}
	return true
}

func (d *Dispatcher) release(runID string) {
	d.mu.Lock()
	if cancel := d.claimed[runID].cancel; cancel != nil {
		cancel()
	}
	if unlock := d.claimed[runID].unlock; unlock != nil {
		unlock()
	}
	delete(d.claimed, runID)
	d.mu.Unlock()
}

func (d *Dispatcher) projectAtLimit(id int64, limit int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	count := 0
	for _, claim := range d.claimed {
		if claim.projectID == id {
			count++
		}
	}
	return limit > 0 && count >= limit
}

func (d *Dispatcher) claimedCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.claimed)
}

func (d *Dispatcher) refreshRoots(ctx context.Context, p entity.Project, task *runner.Task) error {
	if p.Remote == "" {
		return nil
	}
	if err := d.managed.Validate(ctx, p, task.Issue.ID, task.Workspace.Path); err != nil {
		return err
	}
	roots, err := repository.WritableRoots(ctx, task.Workspace.Path)
	if err != nil {
		return err
	}
	task.WritableRoots = roots
	return nil
}

func (d *Dispatcher) runAgent(ctx context.Context, task runner.Task, p entity.Project) runner.Result {
	defer func() {
		if task.Hooks.AfterRun == "" {
			return
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), task.Hooks.Timeout)
		defer cancel()
		err := d.refreshRoots(cleanup, p, &task)
		if err == nil {
			err = workspace.RunManagedHook(cleanup, task.Hooks.AfterRun, task.Workspace.Path, task.Hooks.Timeout, task.WritableRoots)
		}
		if err != nil {
			log.Printf("after_run run=%s: %v", task.RunID, err)
			d.recordEvent(task.RunID, "after_run_failed", err.Error(), "")
		}
	}()
	result := d.runner.Run(ctx, task)
	if task.AutoMergeURL != "" {
		return d.finishMerge(task, result)
	}
	return result
}
