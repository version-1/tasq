package runtime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/agent/codex"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/migration"
)

const stamp = "2026-12-21T12:00:00Z"
const future = "2026-12-22T12:00:00Z"

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type fake struct {
	run         func(context.Context, codex.RunRequest) (string, error)
	disposed    []string
	failDispose bool
}

func (f *fake) Run(ctx context.Context, req codex.RunRequest) (string, error) {
	if req.ThreadID == "" {
		if err := req.Bind(fmt.Sprintf("thread%d", req.AgentID)); err != nil {
			return "", err
		}
	}
	return f.run(ctx, req)
}
func (f *fake) Dispose(_ context.Context, id string) error {
	if f.failDispose {
		return errors.New("offline")
	}
	f.disposed = append(f.disposed, id)
	return nil
}

func setup(t *testing.T) (*store.Store, Config) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.db")
	ctx := t.Context()
	raw, err := sql.Open("sqlite", path)
	check(t, err)
	_, err = migration.NewManager(raw, migrations.Files, "agent").Apply(ctx)
	check(t, err)
	check(t, raw.Close())
	db, err := store.Open(ctx, path)
	check(t, err)
	t.Cleanup(func() { db.Close() })
	now, err := time.Parse(time.RFC3339, stamp)
	check(t, err)
	return db, Config{Limit: 1, Model: "test-model", ReasoningEffort: "high", BinDir: t.TempDir(), TrackerURL: "http://localhost", Development: true, Now: func() time.Time { return now }, Location: time.UTC}
}

func create(t *testing.T, db *store.Store, due string, cron *string) int64 {
	t.Helper()
	task, err := db.CreateTask(t.Context(), store.Task{ProjectID: 7, Name: "test", Instruction: "do\nwork", Enabled: true, StartedAt: due, ScheduledAt: &due, Repeat: cron != nil, CronFormula: cron})
	check(t, err)
	return task.ID
}

func history(t *testing.T, db *store.Store, task, id int64, status string) store.Run {
	t.Helper()
	run, err := db.Run(t.Context(), 7, task, id)
	check(t, err)
	if run.Status != status || run.FinishedAt == nil || *run.FinishedAt != stamp {
		t.Fatalf("history %+v", run)
	}
	return run
}

func TestRecoveryAndFreshAdmission(t *testing.T) {
	db, cfg := setup(t)
	ctx := t.Context()
	active := create(t, db, future, nil)
	waiting := create(t, db, future, nil)
	once := create(t, db, stamp, nil)
	repeat := create(t, db, "2026-12-20T12:00:00Z", new("0 * * * *"))
	a, err := db.Queue(ctx, 7, active, stamp)
	check(t, err)
	_, err = db.ClaimNext(ctx, 1, stamp)
	check(t, err)
	check(t, db.BindThread(ctx, 7, active, nil, "old"))
	b, err := db.Queue(ctx, 7, waiting, stamp)
	check(t, err)
	var order []int64
	f := &fake{run: func(_ context.Context, q codex.RunRequest) (string, error) {
		order = append(order, q.AgentID)
		return "ok", nil
	}}
	r, err := New(ctx, db, f, cfg)
	check(t, err)
	if history(t, db, active, a.ID, "interrupted").Error == nil {
		t.Fatal("missing interruption")
	}
	task, err := db.Task(ctx, 7, active)
	check(t, err)
	if *task.ThreadID != "old" || task.ActiveRunID != nil {
		t.Fatal(task)
	}
	for i, id := range []int64{repeat, once} {
		run := history(t, db, id, b.ID+int64(i)+1, "skipped")
		task, err := db.Task(ctx, 7, id)
		check(t, err)
		if *run.Reason != "downtime" || *run.ScheduledAt != task.StartedAt {
			t.Fatal(run)
		}
		if id == once && (!task.Consumed || task.ScheduledAt != nil) {
			t.Fatal(task)
		}
		if id == repeat && *task.ScheduledAt != "2026-12-21T13:00:00Z" {
			t.Fatal(task)
		}
	}
	fresh := create(t, db, stamp, nil)
	runs, err := r.queue.Tick(ctx)
	check(t, err)
	if len(runs) != 1 || runs[0].TaskID != fresh {
		t.Fatal(runs)
	}
	for range 2 {
		check(t, r.start(ctx))
		r.workers.Wait()
	}
	if len(order) != 2 || order[0] != waiting || order[1] != fresh {
		t.Fatal(order)
	}
	history(t, db, waiting, b.ID, "succeeded")
	if err := r.start(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}

func TestFailureNextScheduleAndDisposal(t *testing.T) {
	db, cfg := setup(t)
	ctx := t.Context()
	calls := 0
	f := &fake{run: func(ctx context.Context, q codex.RunRequest) (string, error) {
		calls++
		if q.Model != "test-model" || q.ReasoningEffort != "high" || q.Tools.ProjectID() != 7 || q.Instruction != "do\nwork" {
			t.Errorf("request %+v", q)
		}
		if d, ok := ctx.Deadline(); !ok || time.Until(d) < 29*time.Minute || time.Until(d) > 30*time.Minute {
			t.Error(d)
		}
		if calls == 1 {
			return "", errors.New("failed turn")
		}
		if q.ThreadID != "thread1" {
			t.Error(q.ThreadID)
		}
		return "answer", nil
	}}
	now := cfg.Now()
	cfg.Now = func() time.Time { return now }
	r, err := New(ctx, db, f, cfg)
	check(t, err)
	id := create(t, db, stamp, new("* * * * *"))
	runs, err := r.queue.Tick(ctx)
	check(t, err)
	check(t, r.start(ctx))
	r.workers.Wait()
	run := history(t, db, id, runs[0].ID, "failed")
	if *run.Error != "failed turn" || *run.StartedAt != stamp || run.FinalAnswer != nil {
		t.Fatal(run)
	}
	if err := r.start(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	runs, err = r.queue.Tick(ctx)
	check(t, err)
	check(t, r.start(ctx))
	r.workers.Wait()
	run, err = db.Run(ctx, 7, id, runs[0].ID)
	check(t, err)
	if calls != 2 || run.Status != "succeeded" || *run.FinalAnswer != "answer" || run.Error != nil {
		t.Fatal(run)
	}
	_, err = db.ResetSession(ctx, 7, id)
	check(t, err)
	f.failDispose = true
	check(t, r.dispose(ctx))
	f.failDispose = false
	check(t, r.dispose(ctx))
	check(t, r.dispose(ctx))
	if len(f.disposed) != 1 || f.disposed[0] != "thread1" {
		t.Fatal(f.disposed)
	}
}

func TestStopWinsOverLateSuccess(t *testing.T) {
	for _, status := range []string{"cancelled", "timed_out", "interrupted"} {
		t.Run(status, func(t *testing.T) {
			db, cfg := setup(t)
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			started := make(chan struct{})
			stopped := make(chan struct{})
			release := make(chan struct{})
			f := &fake{run: func(ctx context.Context, q codex.RunRequest) (string, error) {
				close(started)
				<-ctx.Done()
				close(stopped)
				<-release
				return "late", nil
			}}
			if status == "timed_out" {
				cfg.Timeout = 10 * time.Millisecond
			}
			r, err := New(ctx, db, f, cfg)
			check(t, err)
			id := create(t, db, future, nil)
			run, err := r.Manual(ctx, 7, id)
			check(t, err)
			check(t, r.start(ctx))
			<-started
			if _, err := r.Cancel(ctx, 8, id, run.ID); !errors.Is(err, sql.ErrNoRows) {
				t.Fatal(err)
			}
			result := make(chan error, 1)
			switch status {
			case "cancelled":
				go func() { _, err := r.Cancel(ctx, 7, id, run.ID); result <- err }()
			case "interrupted":
				stop()
			}
			select {
			case <-stopped:
			case <-time.After(3 * time.Second):
				t.Fatal("turn still active")
			}
			other := create(t, db, future, nil)
			queued, err := r.Manual(t.Context(), 7, other)
			check(t, err)
			if err := r.start(t.Context()); !errors.Is(err, sql.ErrNoRows) {
				t.Fatal("slot released early", err)
			}
			close(release)
			r.workers.Wait()
			if status == "cancelled" {
				check(t, <-result)
			}
			saved := history(t, db, id, run.ID, status)
			if saved.FinalAnswer != nil || (saved.Error == nil) != (status == "cancelled") {
				t.Fatal(saved)
			}
			task, err := db.Task(t.Context(), 7, id)
			check(t, err)
			if *task.ThreadID != "thread1" || task.ActiveRunID != nil {
				t.Fatal(task)
			}
			if _, err := r.Cancel(t.Context(), 7, id, run.ID); !errors.Is(err, ErrFinished) {
				t.Fatal(err)
			}
			cancelled, err := r.Cancel(t.Context(), 7, other, queued.ID)
			check(t, err)
			if cancelled.Status != "cancelled" || cancelled.StartedAt != nil {
				t.Fatal(cancelled)
			}
		})
	}
}

func TestRunRefillsAndDrains(t *testing.T) {
	db, cfg := setup(t)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	started := make(chan int64, 2)
	f := &fake{run: func(ctx context.Context, q codex.RunRequest) (string, error) {
		started <- q.AgentID
		<-ctx.Done()
		return "", ctx.Err()
	}}
	r, err := New(ctx, db, f, cfg)
	check(t, err)
	a := create(t, db, future, nil)
	b := create(t, db, future, nil)
	first, err := r.Manual(ctx, 7, a)
	check(t, err)
	second, err := r.Manual(ctx, 7, b)
	check(t, err)
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()
	for _, want := range []int64{a, b} {
		select {
		case got := <-started:
			if got != want {
				t.Fatal(got)
			}
		case err := <-done:
			t.Fatal(err)
		case <-time.After(3 * time.Second):
			t.Fatal("dispatch stalled")
		}
		if want == a {
			_, err = r.Cancel(ctx, 7, a, first.ID)
			check(t, err)
		}
	}
	stop()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	history(t, db, a, first.ID, "cancelled")
	history(t, db, b, second.ID, "interrupted")
}
