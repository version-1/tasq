package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

// MigrateProject publishes the clone request and converted overrides atomically.
func (s *Store) MigrateProject(ctx context.Context, id int64, in entity.MigrationRequest) (entity.MigrationReport, error) {
	var report entity.MigrationReport
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return report, err
	}
	defer tx.Rollback()
	var location, remote string
	if err = tx.QueryRowContext(ctx, "SELECT location,remote FROM projects WHERE id=?", id).Scan(&location, &remote); err != nil {
		return report, err
	}
	if remote != "" || location != in.Location || location == "" {
		return report, entity.ErrProjectTransition
	}
	settings, err := projectSettings(ctx, tx, id)
	if err != nil {
		return report, err
	}
	var front entity.Settings
	var data, body string
	err = tx.QueryRowContext(ctx, "SELECT frontmatter_json,body FROM project_workflows WHERE project_id=?", id).Scan(&data, &body)
	if err == nil {
		if err = json.Unmarshal([]byte(data), &front); err != nil {
			return report, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return report, err
	}
	report = settings.ImportWorkflow(front, body)
	if in.DryRun {
		return report, nil
	}
	if in.Remote == "" {
		// No usable origin. Keep the location and DB workflow for the next attempt.
		_, err = tx.ExecContext(ctx, `UPDATE projects SET status='failed',failure_reason='Cannot resolve a supported origin',revision=revision+1,updated_at=? WHERE id=? AND remote='' AND status<>'failed'`, nowString(), id)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE projects SET location='',remote=?,status='pending',operation='clone',failure_reason='',revision=revision+1,updated_at=? WHERE id=? AND remote=''`, in.Remote, nowString(), id)
		if err == nil {
			err = saveSettings(ctx, tx, id, settings)
		}
	}
	if err != nil {
		return report, err
	}
	return report, tx.Commit()
}
