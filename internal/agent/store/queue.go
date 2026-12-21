package store

import "context"

type Occurrence struct {
	ProjectID, TaskID int64
	StartedAt, Due    string
	CronFormula       *string
}

func (s *Store) Occurrences(ctx context.Context) ([]Occurrence, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT project_id,id,started_at,scheduled_at,cron_formula
 FROM tasks WHERE enabled AND scheduled_at IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Occurrence
	for rows.Next() {
		var o Occurrence
		if err := rows.Scan(&o.ProjectID, &o.TaskID, &o.StartedAt, &o.Due, &o.CronFormula); err != nil {
			return nil, err
		}
		result = append(result, o)
	}
	return result, rows.Err()
}

func (s *Store) Admit(ctx context.Context, o Occurrence, created string, next *string) (Run, error) {
	return s.schedule(ctx, o.ProjectID, o.TaskID, o.Due, created, next, false, &o)
}

func (s *Store) Miss(ctx context.Context, o Occurrence, created string, next *string) (Run, error) {
	return s.schedule(ctx, o.ProjectID, o.TaskID, o.Due, created, next, true, &o)
}

// InterruptRunning is only called during exclusive startup, before claims.
func (s *Store) InterruptRunning(ctx context.Context, finished string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE runs SET status='interrupted',
 finished_at=?,error='agent restarted' WHERE status='running'`, finished)
	return err
}

func (s *Store) RunningTask(ctx context.Context, run int64) (Task, error) {
	return scanTask(s.db.QueryRowContext(ctx, taskFields+
		" WHERE r.id=? AND r.status='running'", run))
}

// ClaimNext reserves a global slot and snapshots the instruction in one write.
// Run IDs preserve insertion order even with tied clocks.
func (s *Store) ClaimNext(ctx context.Context, limit int, started string) (Run, error) {
	// Match the runs_active partial index so history does not grow the scan.
	return scanRun(s.db.QueryRowContext(ctx, `WITH active AS MATERIALIZED (
 SELECT id, task_id, status FROM runs WHERE status IN ('queued','running'))
 UPDATE runs SET status='running',started_at=?,
 instruction=(SELECT instruction FROM tasks WHERE id=task_id)
 WHERE id=(SELECT r.id FROM active r JOIN tasks t ON t.id=r.task_id
 WHERE r.status='queued' AND t.enabled ORDER BY r.id LIMIT 1)
 AND (SELECT count(*) FROM active WHERE status='running') < ?
 RETURNING `+runFields, started, limit))
}

// CancelQueued cannot terminate a turn that won the race to start.
func (s *Store) CancelQueued(ctx context.Context, project, task, id int64, finished string) (Run, error) {
	return scanRun(s.db.QueryRowContext(ctx, `UPDATE runs SET status='cancelled',finished_at=?
 WHERE id=? AND task_id=? AND status='queued' AND task_id IN (SELECT id FROM tasks WHERE project_id=?)
 RETURNING `+runFields, finished, id, task, project))
}
