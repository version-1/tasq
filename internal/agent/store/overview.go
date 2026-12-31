package store

import "context"

// TaskOverview omits session data, instructions and potentially large run output.
type TaskOverview struct {
	ID, ProjectID            int64
	Name, StartedAt, State   string
	Enabled, Repeat          bool
	CronFormula, ScheduledAt *string
	ActiveRunID              *int64
	Latest                   *RunResult
}

type RunResult struct {
	ID                 int64
	Status, FinishedAt string
}

// TaskOverviews reads active state and the most recent terminal run in one
// snapshot. runs_history orders results like Runs, even for equal timestamps.
func (s *Store) TaskOverviews(ctx context.Context) ([]TaskOverview, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT t.id,t.project_id,t.name,t.enabled,t.repeat,
 t.cron_formula,t.started_at,t.scheduled_at,
 coalesce(a.status,CASE WHEN t.consumed THEN 'completed' ELSE 'idle' END),a.id,
 last.id,last.status,last.finished_at
 FROM tasks t
 LEFT JOIN runs a ON a.task_id=t.id AND a.status IN ('queued','running')
 LEFT JOIN runs last ON last.id=(
   SELECT id FROM runs WHERE task_id=t.id AND finished_at IS NOT NULL ORDER BY id DESC LIMIT 1
 )
 ORDER BY t.project_id,t.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TaskOverview
	for rows.Next() {
		var t TaskOverview
		var id *int64
		var status, finished *string
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Name, &t.Enabled, &t.Repeat,
			&t.CronFormula, &t.StartedAt, &t.ScheduledAt, &t.State, &t.ActiveRunID,
			&id, &status, &finished); err != nil {
			return nil, err
		}
		if id != nil {
			t.Latest = &RunResult{ID: *id, Status: *status, FinishedAt: *finished}
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
