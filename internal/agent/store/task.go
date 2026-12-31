package store

import (
	"context"
	"database/sql"
)

func (s *Store) Tasks(ctx context.Context, project int64) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx, selectTask+" ORDER BY t.id", project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func readTask(ctx context.Context, tx *sql.Tx, project, id int64) (Task, error) {
	return scanTask(tx.QueryRowContext(ctx, selectTask+" AND t.id=?", project, id))
}

func commitTask(ctx context.Context, tx *sql.Tx, project, id int64) (Task, error) {
	t, err := readTask(ctx, tx, project, id)
	if err != nil {
		return Task{}, err
	}
	if err = tx.Commit(); err != nil {
		return Task{}, err
	}
	return t, nil
}

// EditTask computes the replacement inside an immediate transaction.
// The callback must not call Store. Identity and Session remain unchanged.
func (s *Store) EditTask(ctx context.Context, project, id int64, finished string, edit func(Task) (Task, error)) (Task, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	old, err := readTask(ctx, tx, project, id)
	if err != nil {
		return Task{}, err
	}
	t, err := edit(old)
	if err != nil {
		return Task{}, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE tasks SET name=?,instruction=?,enabled=?,repeat=?,cron_formula=?,
 started_at=?,scheduled_at=?,consumed=? WHERE project_id=? AND id=?`,
		t.Name, t.Instruction, t.Enabled, t.Repeat, t.CronFormula, t.StartedAt, t.ScheduledAt, t.Consumed, project, id)
	if err != nil {
		return Task{}, err
	}
	if !t.Enabled && old.State == "queued" {
		if err = changed(tx.ExecContext(ctx, `UPDATE runs SET status='cancelled',finished_at=? WHERE id=? AND status='queued'`, finished, old.ActiveRunID)); err != nil {
			return Task{}, err
		}
	}
	return commitTask(ctx, tx, project, id)
}

func checkStopped(ctx context.Context, tx *sql.Tx, project, id int64) (Task, error) {
	t, err := readTask(ctx, tx, project, id)
	if err == nil && t.State == "running" {
		return Task{}, ErrRunning
	}
	return t, err
}

func (s *Store) ResetSession(ctx context.Context, project, id int64) (Task, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	t, err := checkStopped(ctx, tx, project, id)
	if err != nil {
		return Task{}, err
	}
	if t.ThreadID != nil {
		if _, err = tx.ExecContext(ctx, "INSERT INTO pending_thread_disposals(thread_id) VALUES(?)", t.ThreadID); err != nil {
			return Task{}, err
		}
		if err = changed(tx.ExecContext(ctx, "UPDATE sessions SET thread_id=NULL WHERE id=?", id)); err != nil {
			return Task{}, err
		}
	}
	return commitTask(ctx, tx, project, id)
}

func (s *Store) DeleteTask(ctx context.Context, project, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = checkStopped(ctx, tx, project, id); err != nil {
		return err
	}
	// Cascading Session deletion triggers durable thread disposal.
	if err = changed(tx.ExecContext(ctx, "DELETE FROM tasks WHERE id=? AND project_id=?", id, project)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) PendingThreads(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT thread_id FROM pending_thread_disposals ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// CompleteDisposal acknowledges successful archival by the disposal worker.
func (s *Store) CompleteDisposal(ctx context.Context, thread string) error {
	return changed(s.db.ExecContext(ctx, "DELETE FROM pending_thread_disposals WHERE thread_id=?", thread))
}
