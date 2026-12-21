package store

import (
	"context"
	"database/sql"
)

type Run struct {
	ID, TaskID                              int64
	Trigger, Status, CreatedAt              string
	ScheduledAt, StartedAt, FinishedAt      *string
	Instruction, FinalAnswer, Error, Reason *string
}

const runFields = `id,task_id,trigger,status,created_at,scheduled_at,started_at,finished_at,instruction,final_answer,error,reason`

func scanRun(row *sql.Row) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.TaskID, &r.Trigger, &r.Status, &r.CreatedAt, &r.ScheduledAt, &r.StartedAt, &r.FinishedAt, &r.Instruction, &r.FinalAnswer, &r.Error, &r.Reason)
	return r, err
}

func (s *Store) Run(ctx context.Context, project, task, id int64) (Run, error) {
	return scanRun(s.db.QueryRowContext(ctx, `SELECT `+runFields+` FROM runs WHERE id=? AND task_id=?
 AND task_id IN (SELECT id FROM tasks WHERE project_id=?)`, id, task, project))
}

func (s *Store) Queue(ctx context.Context, project, task int64, created string) (Run, error) {
	return scanRun(s.db.QueryRowContext(ctx, `INSERT INTO runs(task_id,trigger,status,created_at)
 SELECT id,'manual','queued',? FROM tasks WHERE project_id=? AND id=? AND enabled
 RETURNING `+runFields, created, project, task))
}

// Schedule records a due occurrence and advances the matching date together.
// A nil next date consumes a one-shot. Recovery supplies downtime=true.
func (s *Store) Schedule(ctx context.Context, project, task int64, due, created string, next *string, downtime bool) (Run, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Run{}, err
	}
	defer tx.Rollback()
	err = changed(tx.ExecContext(ctx, `UPDATE tasks SET scheduled_at=?,consumed=NOT repeat
 WHERE project_id=? AND id=? AND scheduled_at=? AND enabled`, next, project, task, due))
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
