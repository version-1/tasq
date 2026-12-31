// Package store persists Agent tasks and execution history in a dedicated SQLite file.
package store

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/migration"
)

type Store struct{ db *sql.DB }

func Open(ctx context.Context, path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(abs), RawQuery: "_txlock=immediate&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migration.NewManager(db, migrations.Files, "agent").CheckNoPending(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Task embeds the dedicated Agent and Session identities. Dates are RFC3339
// strings supplied by the scheduler, including the original offset.
type Task struct {
	ID, ProjectID, AgentID, SessionID int64
	ThreadID                          *string
	State                             string
	ActiveRunID                       *int64
	Name, Instruction                 string
	Enabled, Repeat, Consumed         bool
	CronFormula                       *string
	StartedAt                         string
	ScheduledAt                       *string
}

func (s *Store) CreateTask(ctx context.Context, t Task) (Task, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO tasks(project_id,name,instruction,enabled,repeat,cron_formula,started_at,scheduled_at)
 VALUES(?,?,?,?,?,?,?,?) RETURNING id`, t.ProjectID, t.Name, t.Instruction, t.Enabled, t.Repeat, t.CronFormula, t.StartedAt, t.ScheduledAt).Scan(&id)
	if err != nil {
		return Task{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO agents(id) VALUES(?)", id); err != nil {
		return Task{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO sessions(id) VALUES(?)", id); err != nil {
		return Task{}, err
	}
	return commitTask(ctx, tx, t.ProjectID, id)
}

const taskFields = `SELECT t.id,t.project_id,a.id,s.id,s.thread_id,t.name,t.instruction,t.enabled,t.repeat,t.consumed,t.cron_formula,t.started_at,t.scheduled_at,
 coalesce(r.status,CASE WHEN t.consumed THEN 'completed' ELSE 'idle' END),r.id
 FROM tasks t JOIN agents a ON a.id=t.id JOIN sessions s ON s.id=a.id
 LEFT JOIN runs r ON r.task_id=t.id AND r.status IN ('queued','running')`

const selectTask = taskFields + ` WHERE t.project_id=?`

func scanTask(row interface{ Scan(...any) error }) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.ProjectID, &t.AgentID, &t.SessionID, &t.ThreadID, &t.Name, &t.Instruction, &t.Enabled, &t.Repeat, &t.Consumed, &t.CronFormula, &t.StartedAt, &t.ScheduledAt, &t.State, &t.ActiveRunID)
	return t, err
}

func (s *Store) Task(ctx context.Context, project, id int64) (Task, error) {
	return scanTask(s.db.QueryRowContext(ctx, selectTask+" AND t.id=?", project, id))
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Store) BindThread(ctx context.Context, project, id int64, expected *string, thread string) error {
	return changed(s.db.ExecContext(ctx, `UPDATE sessions SET thread_id=? WHERE id=? AND thread_id IS ?
 AND NOT EXISTS(SELECT 1 FROM pending_thread_disposals WHERE thread_id=?)
 AND EXISTS(SELECT 1 FROM tasks WHERE id=? AND project_id=?)`, thread, id, expected, thread, id, project))
}

var ErrRunning = errors.New("agent running")
