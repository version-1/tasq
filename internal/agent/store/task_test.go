package store

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
)

func TestTaskRollback(t *testing.T) {
	s, _ := setup(t)
	ctx := t.Context()
	id := create(t, s).ID
	check(t, s.BindThread(ctx, 1, id, nil, "old"))
	r, err := s.Queue(ctx, 1, id, now)
	check(t, err)
	before, err := s.Task(ctx, 1, id)
	check(t, err)
	_, err = s.db.Exec(`CREATE TRIGGER fail_reset BEFORE UPDATE ON sessions BEGIN SELECT RAISE(ABORT,'stop'); END;
 CREATE TRIGGER fail_cancel BEFORE UPDATE ON runs BEGIN SELECT RAISE(ABORT,'stop'); END;`)
	check(t, err)
	if _, err = s.ResetSession(ctx, 1, id); err == nil {
		t.Fatal("reset succeeded")
	}
	_, err = s.EditTask(ctx, 1, id, now, func(v Task) (Task, error) {
		v.Enabled = false
		v.ScheduledAt = nil
		return v, nil
	})
	if err == nil {
		t.Fatal("disable succeeded")
	}
	got, err := s.Task(ctx, 1, id)
	check(t, err)
	run, err := s.Run(ctx, 1, id, r.ID)
	check(t, err)
	ids, err := s.PendingThreads(ctx)
	check(t, err)
	if !reflect.DeepEqual(got, before) || !reflect.DeepEqual(run, r) || len(ids) != 0 {
		t.Fatal(got, run, ids)
	}
}

func TestDisposalDelivery(t *testing.T) {
	s, path := setup(t)
	ctx := t.Context()
	id := create(t, s).ID
	check(t, s.BindThread(ctx, 1, id, nil, "old"))
	for range 2 {
		_, err := s.ResetSession(ctx, 1, id)
		check(t, err)
	}
	if err := s.BindThread(ctx, 1, id, nil, "old"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	check(t, s.BindThread(ctx, 1, id, nil, "new"))
	check(t, s.DeleteTask(ctx, 1, id))
	check(t, s.Close())
	reopened, err := Open(ctx, path)
	check(t, err)
	defer reopened.Close()
	ids, err := reopened.PendingThreads(ctx)
	check(t, err)
	if !reflect.DeepEqual(ids, []string{"old", "new"}) {
		t.Fatal(ids)
	}
	check(t, reopened.CompleteDisposal(ctx, "old"))
	ids, err = reopened.PendingThreads(ctx)
	check(t, err)
	if !reflect.DeepEqual(ids, []string{"new"}) {
		t.Fatal(ids)
	}
}

func TestReplaceLostThread(t *testing.T) {
	s, _ := setup(t)
	ctx := t.Context()
	id := create(t, s).ID
	old := "lost"
	check(t, s.BindThread(ctx, 1, id, nil, old))
	check(t, s.BindThread(ctx, 1, id, &old, "fresh"))
	if err := s.BindThread(ctx, 1, id, &old, "late"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	task, err := s.Task(ctx, 1, id)
	check(t, err)
	if task.ThreadID == nil || *task.ThreadID != "fresh" {
		t.Fatal(task)
	}
}
