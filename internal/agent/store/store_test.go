package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/migration"
)

const now = "2026-12-21T12:00:00+09:00"

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent #1.sqlite")
	ctx := t.Context()
	if s, err := Open(ctx, path); err == nil || !strings.Contains(err.Error(), "migrate agent") {
		t.Fatalf("unmigrated: %v %v", s, err)
	}
	db, err := sql.Open("sqlite", path)
	check(t, err)
	_, err = migration.NewManager(db, migrations.Files, "agent").Apply(ctx)
	check(t, err)
	check(t, db.Close())
	s, err := Open(ctx, path)
	check(t, err)
	t.Cleanup(func() { s.Close() })
	return s, path
}

func create(t *testing.T, s *Store) Task {
	t.Helper()
	due := now
	task, err := s.CreateTask(t.Context(), Task{ProjectID: 1, Name: "report", Enabled: true, Instruction: "first\nsecond", StartedAt: now, ScheduledAt: &due})
	check(t, err)
	if task.ThreadID != nil {
		t.Fatal("unexpected thread")
	}
	return task
}

func TestPersistence(t *testing.T) {
	s, path := setup(t)
	ctx := t.Context()
	id := create(t, s).ID
	r, err := s.Queue(ctx, 1, id, now)
	check(t, err)
	if _, err = s.Queue(ctx, 1, id, now); err == nil {
		t.Fatal("duplicate queue")
	}
	_, err = s.Claim(ctx, 1, id, r.ID, now)
	check(t, err)
	if _, err = s.Queue(ctx, 1, id, now); err == nil {
		t.Fatal("queued while running")
	}
	if err = s.DeleteTask(ctx, 1, id); !errors.Is(err, ErrRunning) {
		t.Fatal(err)
	}
	check(t, s.BindThread(ctx, 1, id, "abc"))
	_, err = s.db.Exec("UPDATE tasks SET instruction='changed'")
	check(t, err)
	skip, err := s.Schedule(ctx, 1, id, now, now, nil, false)
	check(t, err)
	if skip.Status != "skipped" || *skip.Reason != "busy" {
		t.Fatal(skip)
	}
	answer := "done"
	_, err = s.Finish(ctx, 1, id, r.ID, "succeeded", now, &answer, nil)
	check(t, err)
	if _, err = s.Finish(ctx, 1, id, r.ID, "cancelled", now, nil, nil); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	failed, err := s.Queue(ctx, 1, id, now)
	check(t, err)
	_, err = s.Claim(ctx, 1, id, failed.ID, now)
	check(t, err)
	failure := "failure"
	_, err = s.Finish(ctx, 1, id, failed.ID, "failed", now, nil, &failure)
	check(t, err)
	check(t, s.Close())
	s, err = Open(ctx, path)
	check(t, err)
	defer s.Close()
	task, err := s.Task(ctx, 1, id)
	check(t, err)
	if !task.Consumed || task.ScheduledAt != nil || *task.ThreadID != "abc" {
		t.Fatal(task)
	}
	saved, err := s.Run(ctx, 1, id, r.ID)
	check(t, err)
	if saved.Status != "succeeded" || *saved.Instruction != "first\nsecond" || *saved.FinalAnswer != answer || *saved.StartedAt != now || *saved.FinishedAt != now {
		t.Fatal(saved)
	}
	saved, err = s.Run(ctx, 1, id, failed.ID)
	check(t, err)
	if *saved.Error != failure {
		t.Fatal(saved)
	}
	if _, err = s.Run(ctx, 2, id, r.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	check(t, s.DeleteTask(ctx, 1, id))
	assertEmpty(t, s)
	var thread string
	check(t, s.db.QueryRow("SELECT thread_id FROM pending_thread_disposals").Scan(&thread))
	if thread != "abc" {
		t.Fatal(thread)
	}
}

func TestRollbackWithForeignKeys(t *testing.T) {
	s, _ := setup(t)
	id := create(t, s).ID
	_, err := s.Queue(t.Context(), 1, id, now)
	check(t, err)
	m := migration.NewManager(s.db, migrations.Files, "agent")
	_, err = m.Down(t.Context())
	check(t, err)
	_, err = m.Apply(t.Context())
	check(t, err)
	assertEmpty(t, s)
}

func assertEmpty(t *testing.T, s *Store) {
	t.Helper()
	for _, table := range []string{"tasks", "agents", "sessions", "runs"} {
		var count int
		check(t, s.db.QueryRow("SELECT count(*) FROM "+table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s: %d", table, count)
		}
	}
}

func TestAtomicCreation(t *testing.T) {
	s, _ := setup(t)
	_, err := s.db.Exec(`INSERT INTO tasks(project_id,name,instruction,enabled,repeat,started_at) VALUES(1,'x','y',0,0,'2026-12-21T00:00:00Z')`)
	if err == nil {
		t.Fatal("partial task committed")
	}
	assertEmpty(t, s)
	_, err = s.db.Exec(`CREATE TRIGGER reject BEFORE INSERT ON sessions BEGIN SELECT RAISE(ABORT,'test'); END`)
	check(t, err)
	_, err = s.CreateTask(t.Context(), Task{ProjectID: 1, Name: "test", StartedAt: now, Instruction: "test"})
	if err == nil || !strings.Contains(err.Error(), "test") {
		t.Fatal(err)
	}
	assertEmpty(t, s)
	_, err = s.db.Exec("DROP TRIGGER reject")
	check(t, err)
	a, b := create(t, s), create(t, s)
	for _, q := range []string{"INSERT INTO agents(id) VALUES(?)", "INSERT INTO sessions(id) VALUES(?)", "DELETE FROM sessions WHERE id=?"} {
		if _, err = s.db.Exec(q, a.ID); err == nil {
			t.Fatal(q)
		}
	}
	check(t, s.BindThread(t.Context(), 1, a.ID, "thread"))
	if err = s.BindThread(t.Context(), 1, b.ID, "thread"); err == nil {
		t.Fatal("shared thread")
	}
}

func TestConcurrentQueueAcrossConnections(t *testing.T) {
	first, path := setup(t)
	ctx := t.Context()
	id := create(t, first).ID
	second, err := Open(ctx, path)
	check(t, err)
	defer second.Close()

	results := make(chan error, 2)
	for _, s := range []*Store{first, second} {
		go func() {
			_, err := s.Queue(ctx, 1, id, now)
			results <- err
		}()
	}
	var successes int
	for range 2 {
		if err := <-results; err == nil {
			successes++
		} else if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
			t.Error(err)
		}
	}
	if successes != 1 {
		t.Fatalf("queued %d runs", successes)
	}
}

func TestScheduleRollback(t *testing.T) {
	s, _ := setup(t)
	id := create(t, s).ID
	ctx := t.Context()
	_, err := s.Schedule(ctx, 1, id, now, "", nil, false)
	if err == nil {
		t.Fatal("accepted empty created_at")
	}
	task, err := s.Task(ctx, 1, id)
	check(t, err)
	if task.Consumed || *task.ScheduledAt != now {
		t.Fatal(task)
	}
	r, err := s.Schedule(ctx, 1, id, now, now, nil, false)
	check(t, err)
	if r.Status != "queued" || *r.ScheduledAt != now {
		t.Fatal(r)
	}
	if _, err = s.Schedule(ctx, 1, id, now, now, nil, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
}
