// Package runtime drives the persistent Agent queue and owns active turns.
package runtime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/version-1/tasq/internal/agent/codex"
	"github.com/version-1/tasq/internal/agent/scheduler"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/agent/tools"
)

const DefaultTimeout = 30 * time.Minute

var ErrFinished = errors.New("run already finished")
var errTimeout = errors.New("run timed out")
var errManual = errors.New("manual cancellation")

type Runner interface {
	Run(context.Context, codex.RunRequest) (string, error)
	Dispose(context.Context, string) error
}

var _ Runner = (*codex.Client)(nil)

type Config struct {
	Model, ReasoningEffort string
	BinDir, TrackerURL     string
	Development            bool
	Timeout                time.Duration
	Limit                  int
	Now                    func() time.Time
	Location               *time.Location
}

type Runtime struct {
	db      *store.Store
	queue   *scheduler.Scheduler
	runner  Runner
	cfg     Config
	wake    chan struct{}
	mu      sync.Mutex // serializes claim/registration, cancellation and completion
	active  map[int64]*turn
	workers sync.WaitGroup
	failure error
}

type turn struct {
	task   store.Task
	run    store.Run
	cancel context.CancelCauseFunc
	done   chan struct{}
	err    error
}

// New performs exclusive recovery. Only expose Task management after it returns.
func New(ctx context.Context, db *store.Store, runner Runner, cfg Config) (*Runtime, error) {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Location == nil {
		cfg.Location = time.Local
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	if _, err := tools.New(1, cfg.BinDir, cfg.TrackerURL, cfg.Development); err != nil {
		return nil, err
	}
	q := scheduler.New(db, cfg.Now, cfg.Location, cfg.Limit)
	if _, err := q.Recover(ctx); err != nil {
		return nil, err
	}
	return &Runtime{db: db, queue: q, runner: runner, cfg: cfg, wake: make(chan struct{}, 1), active: make(map[int64]*turn)}, nil
}

func (r *Runtime) signal() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *Runtime) Manual(ctx context.Context, project, task int64) (store.Run, error) {
	run, err := r.queue.Manual(ctx, project, task)
	if err == nil {
		r.signal()
	}
	return run, err
}

// Run drives one service instance. Shutdown waits for targeted interrupts
// and durable results. Unclaimed work stays queued for the next instance.
func (r *Runtime) Run(ctx context.Context) (result error) {
	ctx, stop := context.WithCancel(ctx)
	defer func() {
		stop()
		r.workers.Wait()
		if r.failure != nil && !errors.Is(result, r.failure) {
			result = errors.Join(result, r.failure)
		}
	}()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := r.queue.Tick(ctx); err != nil {
			return err
		}
		if err := r.dispose(ctx); err != nil {
			return err
		}
		for {
			err := r.start(ctx)
			if err == sql.ErrNoRows {
				break
			}
			if err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		case <-r.wake:
		}
	}
}

func (r *Runtime) dispose(ctx context.Context) error {
	ids, err := r.db.PendingThreads(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := r.runner.Dispose(ctx, id); err != nil {
			slog.Warn("agent thread disposal deferred", "error", err)
			continue
		}
		if err := r.db.CompleteDisposal(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runtime) start(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failure != nil {
		return r.failure
	}
	run, err := r.queue.Claim(ctx)
	if err != nil {
		return err
	}
	task, err := r.db.RunningTask(context.WithoutCancel(ctx), run.ID)
	if err != nil {
		return fmt.Errorf("load claimed run %d: %w", run.ID, err)
	}
	turnCtx, cancel := context.WithCancelCause(ctx)
	t := &turn{task: task, run: run, cancel: cancel, done: make(chan struct{})}
	r.active[run.ID] = t
	r.workers.Go(func() {
		deadline, release := context.WithTimeoutCause(turnCtx, r.cfg.Timeout, errTimeout)
		defer release()
		defer cancel(nil)
		answer, err := r.execute(deadline, t)
		r.finish(deadline, t, answer, err)
	})
	return nil
}

func (r *Runtime) execute(ctx context.Context, t *turn) (string, error) {
	task := t.task
	executor, err := tools.New(task.ProjectID, r.cfg.BinDir, r.cfg.TrackerURL, r.cfg.Development)
	if err != nil {
		return "", err
	}
	req := codex.RunRequest{
		AgentID: task.AgentID, Tools: executor, Instruction: *t.run.Instruction,
		Model: r.cfg.Model, ReasoningEffort: r.cfg.ReasoningEffort,
		Bind: func(id string) error {
			return r.db.BindThread(context.WithoutCancel(ctx), task.ProjectID, task.ID, task.ThreadID, id)
		},
	}
	if task.ThreadID != nil {
		req.ThreadID = *task.ThreadID
	}
	return r.runner.Run(ctx, req)
}

func outcome(cause error, answer string, err error) (string, *string, *string) {
	switch {
	case errors.Is(cause, errManual):
		return "cancelled", nil, nil
	case errors.Is(cause, errTimeout):
		return "timed_out", nil, new("run timed out")
	case cause != nil:
		return "interrupted", nil, new("agent stopped")
	case err != nil:
		msg := err.Error()
		if strings.TrimSpace(msg) == "" {
			msg = "agent run failed"
		}
		return "failed", nil, &msg
	default:
		return "succeeded", &answer, nil
	}
}

func (r *Runtime) finish(ctx context.Context, t *turn, answer string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	status, result, failure := outcome(context.Cause(ctx), answer, err)
	id := t.run.ID
	t.run, t.err = r.db.Finish(context.WithoutCancel(ctx), t.task.ProjectID, t.task.ID, t.run.ID, status, r.cfg.Now().Format(time.RFC3339Nano), result, failure)
	if t.err != nil {
		r.failure = errors.Join(r.failure, fmt.Errorf("persist run %d: %w", id, t.err))
	}
	delete(r.active, id)
	close(t.done)
	r.signal()
}

func (r *Runtime) CancelQueued(ctx context.Context, project, task, id int64) (store.Run, error) {
	return r.queue.CancelQueued(ctx, project, task, id)
}

// Cancel waits for the Runner to stop before releasing the execution slot.
func (r *Runtime) Cancel(ctx context.Context, project, task, id int64) (store.Run, error) {
	r.mu.Lock()
	t := r.active[id]
	if t == nil {
		defer r.mu.Unlock()
		run, err := r.queue.CancelQueued(ctx, project, task, id)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err = r.db.Run(ctx, project, task, id); err == nil {
				err = ErrFinished
			}
		}
		return run, err
	}
	if t.task.ProjectID != project || t.task.ID != task {
		r.mu.Unlock()
		return store.Run{}, sql.ErrNoRows
	}
	t.cancel(errManual)
	r.mu.Unlock()
	select {
	case <-ctx.Done():
		return store.Run{}, ctx.Err()
	case <-t.done:
		if t.err != nil {
			return store.Run{}, t.err
		}
		if t.run.Status != "cancelled" {
			return store.Run{}, ErrFinished
		}
		return t.run, nil
	}
}
