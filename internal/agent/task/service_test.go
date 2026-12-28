package task

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/migration"
)

const stamp = "2026-12-21T12:00:00.123Z"

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (*Service, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", path)
	check(t, err)
	_, err = migration.NewManager(db, migrations.Files, "agent").Apply(t.Context())
	check(t, err)
	check(t, db.Close())
	st, err := store.Open(t.Context(), path)
	check(t, err)
	t.Cleanup(func() { st.Close() })
	now, err := time.Parse(time.RFC3339, stamp)
	check(t, err)
	return New(st, func() time.Time { return now }, time.UTC), path
}

func input() Input {
	return Input{Name: "report", Instruction: "new\ntext", StartedAt: new(stamp), Enabled: new(true)}
}

func seed(t *testing.T, s *Service, state string) (store.Task, store.Run) {
	t.Helper()
	ctx := t.Context()
	task, err := s.Create(ctx, 1, Input{Name: "a", Instruction: "original"})
	check(t, err)
	if !task.Enabled || task.StartedAt != stamp || *task.ScheduledAt != stamp || task.SessionID != task.ID || task.AgentID != task.ID {
		t.Fatal(task)
	}
	id := task.ID
	check(t, s.db.BindThread(ctx, 1, id, nil, "thread"))
	var r store.Run
	if state == "completed" {
		r, err = s.db.Schedule(ctx, 1, id, stamp, stamp, nil, false)
	} else if state != "idle" {
		r, err = s.db.Queue(ctx, 1, id, stamp)
	}
	check(t, err)
	if state == "running" || state == "completed" {
		r, err = s.db.Claim(ctx, 1, id, r.ID, stamp)
		check(t, err)
	}
	if state == "completed" {
		r, err = s.db.Finish(ctx, 1, id, r.ID, "succeeded", stamp, new("answer"), nil)
		check(t, err)
	}
	task, err = s.Get(ctx, 1, id)
	check(t, err)
	list, err := s.List(ctx, 1)
	check(t, err)
	if !reflect.DeepEqual(list, []store.Task{task}) || task.State != state {
		t.Fatal(task, list)
	}
	if state == "queued" || state == "running" {
		if *task.ActiveRunID != r.ID {
			t.Fatal(task)
		}
	} else if task.ActiveRunID != nil {
		t.Fatal(task)
	}
	return task, r
}

func TestOperations(t *testing.T) {
	for _, state := range []string{"idle", "queued", "running", "completed"} {
		for _, op := range []string{"edit", "disable", "reset", "delete"} {
			t.Run(state+"/"+op, func(t *testing.T) {
				s, _ := setup(t)
				ctx := t.Context()
				old, r := seed(t, s, state)
				id := old.ID
				var got store.Task
				var err error
				switch op {
				case "edit", "disable":
					in := input()
					in.Enabled = new(op == "edit")
					got, err = s.Replace(ctx, 1, id, in)
					check(t, err)
					if *got.ThreadID != "thread" || got.Instruction != in.Instruction || got.Enabled != *in.Enabled || got.Consumed != old.Consumed {
						t.Fatal(got)
					}
					if (op == "disable" || state == "completed") && got.ScheduledAt != nil {
						t.Fatal(got)
					}
					if state == "queued" && op == "edit" {
						claimed, err := s.db.Claim(ctx, 1, id, r.ID, stamp)
						check(t, err)
						if *claimed.Instruction != in.Instruction {
							t.Fatal(claimed)
						}
						return
					}
					if state == "queued" {
						cancelled, err := s.db.Run(ctx, 1, id, r.ID)
						check(t, err)
						if cancelled.Status != "cancelled" || cancelled.Instruction != nil || cancelled.StartedAt != nil || got.State != "idle" || got.ActiveRunID != nil {
							t.Fatal(cancelled, got)
						}
						return
					}
				case "reset":
					got, err = s.ResetSession(ctx, 1, id)
				case "delete":
					err = s.Delete(ctx, 1, id)
				}
				pending, e := s.db.PendingThreads(ctx)
				check(t, e)
				if op == "reset" || op == "delete" {
					if state == "running" {
						current, e := s.Get(ctx, 1, id)
						check(t, e)
						if !errors.Is(err, store.ErrRunning) || len(pending) != 0 || !reflect.DeepEqual(current, old) {
							t.Fatal(err, current)
						}
					} else {
						check(t, err)
						if !reflect.DeepEqual(pending, []string{"thread"}) {
							t.Fatal(pending)
						}
						if op == "delete" {
							if _, e = s.Get(ctx, 1, id); !errors.Is(e, sql.ErrNoRows) {
								t.Fatal(e)
							}
							if _, e = s.db.Run(ctx, 1, id, r.ID); !errors.Is(e, sql.ErrNoRows) {
								t.Fatal(e)
							}
							return
						}
						old.ThreadID = nil
						if !reflect.DeepEqual(got, old) {
							t.Fatal(got, old)
						}
					}
				} else if len(pending) != 0 || got.State != state {
					t.Fatal(pending, got)
				}
				if r.ID != 0 {
					current, e := s.db.Run(ctx, 1, id, r.ID)
					check(t, e)
					if !reflect.DeepEqual(current, r) {
						t.Fatal(current, r)
					}
				}
			})
		}
	}
}

func TestScheduleChanges(t *testing.T) {
	s, _ := setup(t)
	ctx := t.Context()
	old, _ := seed(t, s, "completed")
	in := input()
	in.StartedAt = new("2026-12-21T21:00:00.123+09:00")
	for _, enabled := range []bool{false, true} {
		in.Enabled = &enabled
		got, err := s.Replace(ctx, 1, old.ID, in)
		check(t, err)
		if got.State != "completed" || got.ScheduledAt != nil {
			t.Fatal(got)
		}
	}
	in.Repeat = true
	in.CronFormula = new("0 9 * * *")
	got, err := s.Replace(ctx, 1, old.ID, in)
	check(t, err)
	if got.State != "idle" || *got.ScheduledAt != "2026-12-22T09:00:00Z" {
		t.Fatal(got)
	}
	in.Enabled = new(false)
	_, err = s.Replace(ctx, 1, old.ID, in)
	check(t, err)
	s.now = func() time.Time { return time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC) }
	in.Enabled = new(true)
	got, err = s.Replace(ctx, 1, old.ID, in)
	check(t, err)
	if *got.ScheduledAt != "2026-12-26T09:00:00Z" {
		t.Fatal(got)
	}
}

func TestRejectedChanges(t *testing.T) {
	s, _ := setup(t)
	ctx := t.Context()
	old, _ := seed(t, s, "queued")
	id := old.ID
	list, err := s.List(ctx, 2)
	check(t, err)
	if len(list) != 0 {
		t.Fatal(list)
	}
	_, get := s.Get(ctx, 2, id)
	_, edit := s.Replace(ctx, 2, id, input())
	_, reset := s.ResetSession(ctx, 2, id)
	for _, err := range []error{get, edit, reset, s.Delete(ctx, 2, id)} {
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatal(err)
		}
	}
	for _, change := range []func(*Input){
		func(i *Input) { i.Name = "\t" },
		func(i *Input) { i.Instruction = "\n" },
		func(i *Input) { i.StartedAt = new("now") },
		func(i *Input) { i.Repeat = true },
		func(i *Input) { i.CronFormula = new("* * * * *") },
		func(i *Input) { i.Repeat = true; i.CronFormula = new("0 0 31 2 *"); i.Enabled = new(false) },
	} {
		in := input()
		change(&in)
		if _, err = s.Replace(ctx, 1, id, in); !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
		if _, err = s.Create(ctx, 1, in); !errors.Is(err, ErrInvalid) {
			t.Fatal(err)
		}
	}
	if _, err = s.Replace(ctx, 1, id, Input{Name: "a", Instruction: "b"}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	got, err := s.List(ctx, 1)
	check(t, err)
	if !reflect.DeepEqual(got, []store.Task{old}) {
		t.Fatal(got)
	}
}

func TestEditRacesScheduledAdmission(t *testing.T) {
	s, path := setup(t)
	ctx := t.Context()
	scheduler, err := store.Open(ctx, path)
	check(t, err)
	defer scheduler.Close()
	for range 12 {
		old, err := s.Create(ctx, 1, input())
		check(t, err)
		in := input()
		in.Instruction = "updated"
		start := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			<-start
			_, err := scheduler.Schedule(ctx, 1, old.ID, stamp, stamp, nil, false)
			done <- err
		}()
		close(start)
		_, editErr := s.Replace(ctx, 1, old.ID, in)
		check(t, <-done)
		check(t, editErr)
		got, err := s.Get(ctx, 1, old.ID)
		check(t, err)
		if !got.Consumed || got.ScheduledAt != nil || got.State != "queued" || got.Instruction != "updated" {
			t.Fatal(got)
		}
	}
}
