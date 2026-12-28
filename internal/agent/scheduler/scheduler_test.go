package scheduler

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/migration"
)

const stamp = "2026-12-21T12:00:00Z"

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T, limit int) (*Scheduler, *Scheduler) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.sqlite")
	ctx := t.Context()
	db, err := sql.Open("sqlite", path)
	check(t, err)
	_, err = migration.NewManager(db, migrations.Files, "agent").Apply(ctx)
	check(t, err)
	check(t, db.Close())
	now, err := time.Parse(time.RFC3339, stamp)
	check(t, err)
	open := func() *Scheduler {
		s, err := store.Open(ctx, path)
		check(t, err)
		t.Cleanup(func() { s.Close() })
		return New(s, func() time.Time { return now }, time.UTC, limit)
	}
	return open(), open()
}

func create(t *testing.T, s *Scheduler, project int64, due string, cron *string) store.Task {
	t.Helper()
	task, err := s.db.CreateTask(t.Context(), store.Task{ProjectID: project, Name: "report", Instruction: "original", Enabled: true, StartedAt: due, ScheduledAt: &due, Repeat: cron != nil, CronFormula: cron})
	check(t, err)
	return task
}

func TestConcurrentClaims(t *testing.T) {
	a, b := setup(t, 0)
	ctx := t.Context()
	for i := range 11 {
		create(t, a, int64(1+i%2), stamp, nil)
	}
	runs, err := a.Tick(ctx)
	check(t, err)
	if len(runs) != 11 {
		t.Fatal(len(runs))
	}
	type result struct {
		run store.Run
		err error
	}
	results := make(chan result, 20)
	for i := range 20 {
		s := []*Scheduler{a, b}[i%2]
		go func() {
			r, err := s.Claim(ctx)
			results <- result{r, err}
		}()
	}
	seen := map[int64]bool{}
	for range 20 {
		item := <-results
		if errors.Is(item.err, sql.ErrNoRows) {
			continue
		}
		check(t, item.err)
		if seen[item.run.ID] || item.run.Status != "running" {
			t.Fatal(item.run)
		}
		seen[item.run.ID] = true
	}
	if len(seen) != 10 || seen[runs[10].ID] {
		t.Fatal(seen)
	}
	answer := "done"
	_, err = b.db.Finish(ctx, 1, runs[0].TaskID, runs[0].ID, "succeeded", stamp, &answer, nil)
	check(t, err)
	last, err := a.Claim(ctx)
	check(t, err)
	if last.ID != runs[10].ID {
		t.Fatal(last)
	}
	task, err := a.db.Task(ctx, 1, runs[0].TaskID)
	check(t, err)
	if task.State != "completed" || task.ScheduledAt != nil {
		t.Fatal(task)
	}
	_, err = b.Manual(ctx, 1, task.ID)
	check(t, err)
}

func TestManualAndRecurring(t *testing.T) {
	a, b := setup(t, 1)
	ctx := t.Context()
	cron := "*/5 * * * *"
	task := create(t, a, 1, "2026-12-21T20:45:00+09:00", &cron)
	r, err := a.Manual(ctx, 1, task.ID)
	check(t, err)
	if r.Instruction != nil || r.ScheduledAt != nil {
		t.Fatal(r)
	}
	for _, state := range []string{"queued", "running"} {
		if _, err := b.Manual(ctx, 1, task.ID); !errors.Is(err, store.ErrBusy) {
			t.Fatal(err)
		}
		current, err := b.db.Task(ctx, 1, task.ID)
		check(t, err)
		if current.State != state || *current.ScheduledAt != *task.ScheduledAt {
			t.Fatal(current)
		}
		runs, err := a.Tick(ctx)
		check(t, err)
		if len(runs) != 1 || runs[0].Status != "skipped" || *runs[0].Reason != "busy" || *runs[0].ScheduledAt != *task.ScheduledAt {
			t.Fatal(runs)
		}
		task, err = b.db.EditTask(ctx, 1, task.ID, stamp, func(old store.Task) (store.Task, error) {
			old.Instruction = state
			return old, nil
		})
		check(t, err)
		next := a.now().Add(5 * time.Minute)
		if *task.ScheduledAt != next.Format(time.RFC3339) {
			t.Fatal(*task.ScheduledAt)
		}
		if state == "queued" {
			claimed, err := b.Claim(ctx)
			check(t, err)
			if claimed.ID != r.ID || *claimed.Instruction != "queued" {
				t.Fatal(claimed)
			}
			a.now = func() time.Time { return next }
		}
	}
	saved, err := a.db.Run(ctx, 1, task.ID, r.ID)
	check(t, err)
	if *saved.Instruction != "queued" {
		t.Fatal(saved)
	}
}

func TestCancelOrClaim(t *testing.T) {
	a, b := setup(t, 1)
	ctx := t.Context()
	task := create(t, a, 1, stamp, nil)
	for range 20 {
		r, err := a.Manual(ctx, 1, task.ID)
		check(t, err)
		cancelled := make(chan error, 1)
		go func() {
			_, err := b.CancelQueued(ctx, 1, task.ID, r.ID)
			cancelled <- err
		}()
		claimed, claimErr := a.Claim(ctx)
		cancelErr := <-cancelled
		if claimErr == nil {
			if claimed.ID != r.ID || !errors.Is(cancelErr, sql.ErrNoRows) {
				t.Fatal(claimed, cancelErr)
			}
			_, err = a.db.Finish(ctx, 1, task.ID, r.ID, "cancelled", stamp, nil, nil)
			check(t, err)
		} else {
			check(t, cancelErr)
			if !errors.Is(claimErr, sql.ErrNoRows) {
				t.Fatal(claimErr)
			}
		}
		if _, err := b.Claim(ctx); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal(err)
		}
	}
}

func TestInvalidDisabledAndFuture(t *testing.T) {
	a, b := setup(t, 1)
	ctx := t.Context()
	bad := "99 * * * *"
	create(t, a, 1, stamp, &bad)
	create(t, a, 1, "broken", nil)
	create(t, a, 1, "2026-12-21T12:00:00.001Z", nil)
	disabled, err := a.db.CreateTask(ctx, store.Task{ProjectID: 1, Name: "off", Instruction: "x", StartedAt: stamp})
	check(t, err)
	if _, err := b.Manual(ctx, 1, disabled.ID); !errors.Is(err, store.ErrDisabled) {
		t.Fatal(err)
	}
	later := create(t, a, 1, stamp, nil)
	earlier := create(t, a, 1, "2026-12-21T20:59:59+09:00", nil)
	runs, err := a.Tick(ctx)
	if err == nil || len(runs) != 2 || runs[0].TaskID != earlier.ID || runs[1].TaskID != later.ID {
		t.Fatal(runs, err)
	}
	first, err := b.Claim(ctx)
	check(t, err)
	if first.TaskID != earlier.ID {
		t.Fatal(first)
	}
	if _, err := a.Claim(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}

func TestStaleScheduleAndConcurrentTicks(t *testing.T) {
	a, b := setup(t, 1)
	ctx := t.Context()
	cron := "*/5 * * * *"
	task := create(t, a, 1, stamp, &cron)
	snapshot, err := a.db.Occurrences(ctx)
	check(t, err)
	replacement := "*/10 * * * *"
	_, err = b.db.EditTask(ctx, 1, task.ID, stamp, func(old store.Task) (store.Task, error) {
		old.CronFormula = &replacement
		return old, nil
	})
	check(t, err)
	stale := "2026-12-21T12:05:00Z"
	if _, err := a.db.Admit(ctx, snapshot[0], stamp, &stale); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	results := make(chan int, 2)
	for _, s := range []*Scheduler{a, b} {
		go func() {
			runs, err := s.Tick(ctx)
			if err != nil {
				t.Error(err)
			}
			results <- len(runs)
		}()
	}
	if n := <-results + <-results; n != 1 {
		t.Fatal(n)
	}
	updated, err := a.db.Task(ctx, 1, task.ID)
	check(t, err)
	if *updated.ScheduledAt != "2026-12-21T12:10:00Z" {
		t.Fatal(updated)
	}
}
