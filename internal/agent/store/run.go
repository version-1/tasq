package store

import (
	"context"
	"errors"
)

type Run struct {
	ID, TaskID                              int64
	Trigger, Status, CreatedAt              string
	ScheduledAt, StartedAt, FinishedAt      *string
	Instruction, FinalAnswer, Error, Reason *string
}

const runFields = `id,task_id,trigger,status,created_at,scheduled_at,started_at,finished_at,instruction,final_answer,error,reason`

func scanRun(row interface{ Scan(...any) error }) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.TaskID, &r.Trigger, &r.Status, &r.CreatedAt, &r.ScheduledAt, &r.StartedAt, &r.FinishedAt, &r.Instruction, &r.FinalAnswer, &r.Error, &r.Reason)
	return r, err
}

// Runs distinguishes an empty history from a missing or out-of-scope task.
func (s *Store) Runs(ctx context.Context, project, task int64) ([]Run, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := readTask(ctx, tx, project, task); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT `+runFields+` FROM runs WHERE task_id=? ORDER BY id DESC`, task)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

func (s *Store) Run(ctx context.Context, project, task, id int64) (Run, error) {
	return scanRun(s.db.QueryRowContext(ctx, `SELECT `+runFields+` FROM runs WHERE id=? AND task_id=?
 AND task_id IN (SELECT id FROM tasks WHERE project_id=?)`, id, task, project))
}

var (
	ErrBusy     = errors.New("agent busy")
	ErrDisabled = errors.New("task disabled")
)

func (s *Store) Queue(ctx context.Context, project, task int64, created string) (Run, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Run{}, err
	}
	defer tx.Rollback()
	t, err := readTask(ctx, tx, project, task)
	if err != nil {
		return Run{}, err
	}
	if !t.Enabled {
		return Run{}, ErrDisabled
	}
	if t.ActiveRunID != nil {
		return Run{}, ErrBusy
	}
	r, err := scanRun(tx.QueryRowContext(ctx, `INSERT INTO runs(task_id,trigger,status,created_at)
 VALUES(?,'manual','queued',?) RETURNING `+runFields, task, created))
	if err != nil {
		return Run{}, err
	}
	return r, tx.Commit()
}

// Schedule records a due occurrence and advances the matching date together.
// A nil next date consumes a one-shot. Recovery supplies downtime=true.
func (s *Store) Schedule(ctx context.Context, project, task int64, due, created string, next *string, downtime bool) (Run, error) {
	return s.schedule(ctx, project, task, due, created, next, downtime, nil)
}

func (s *Store) schedule(ctx context.Context, project, task int64, due, created string, next *string, downtime bool, expected *Occurrence) (Run, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Run{}, err
	}
	defer tx.Rollback()
	query := `UPDATE tasks SET scheduled_at=?,consumed=NOT repeat
 WHERE project_id=? AND id=? AND scheduled_at=? AND enabled`
	args := []any{next, project, task, due}
	if expected != nil {
		query += " AND started_at=? AND cron_formula IS ?"
		args = append(args, expected.StartedAt, expected.CronFormula)
	}
	err = changed(tx.ExecContext(ctx, query, args...))
	if err != nil {
		return Run{}, err
	}
	r, err := scanRun(tx.QueryRowContext(ctx, `WITH occurrence AS (
 SELECT CASE WHEN ? THEN 'downtime' WHEN EXISTS (
 SELECT 1 FROM runs WHERE task_id=? AND status IN ('queued','running')) THEN 'busy' END AS reason)
 INSERT INTO runs(task_id,trigger,status,created_at,scheduled_at,reason,finished_at)
 SELECT ?,'scheduled',CASE WHEN reason IS NULL THEN 'queued' ELSE 'skipped' END,?,?,reason,
 CASE WHEN reason IS NOT NULL THEN ? END FROM occurrence RETURNING `+runFields, downtime, task, task, created, due, created))
	if err != nil {
		return Run{}, err
	}
	if err = tx.Commit(); err != nil {
		return Run{}, err
	}
	return r, nil
}

func (s *Store) Claim(ctx context.Context, project, task, id int64, started string) (Run, error) {
	return scanRun(s.db.QueryRowContext(ctx, `UPDATE runs SET status='running',started_at=?,
 instruction=(SELECT instruction FROM tasks WHERE id=task_id)
 WHERE id=? AND task_id=? AND status='queued' AND task_id IN (SELECT id FROM tasks WHERE project_id=? AND enabled)
 RETURNING `+runFields, started, id, task, project))
}

// Finish accepts the first terminal result only. Queued runs can only be cancelled.
func (s *Store) Finish(ctx context.Context, project, task, id int64, status, finished string, answer, failure *string) (Run, error) {
	return scanRun(s.db.QueryRowContext(ctx, `UPDATE runs SET status=?,finished_at=?,final_answer=?,error=?
 WHERE id=? AND task_id=? AND task_id IN (SELECT id FROM tasks WHERE project_id=?)
 AND (status='running' OR (status='queued' AND ?='cancelled')) RETURNING `+runFields, status, finished, answer, failure, id, task, project, status))
}
