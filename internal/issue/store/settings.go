package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"

	"github.com/version-1/tasq/internal/config"
	"github.com/version-1/tasq/internal/issue/domain/entity"
)

// Settings reads both layers in one snapshot. Zero selects the global layer.
// A nil patch is read-only.
func (s *Store) Settings(ctx context.Context, id int64, patch entity.Settings) (entity.SettingsView, error) {
	var view entity.SettingsView
	home, err := config.Home()
	if err != nil {
		return view, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return view, err
	}
	defer tx.Rollback()
	var data string
	if err = tx.QueryRowContext(ctx, "SELECT settings FROM global_settings WHERE id=1").Scan(&data); err != nil {
		return view, err
	}
	var global entity.Settings
	if err = json.Unmarshal([]byte(data), &global); err != nil {
		return view, err
	}
	view.Overrides = global
	if id != 0 {
		view.Overrides, err = projectSettings(ctx, tx, id)
		if err != nil {
			return view, err
		}
	}
	if patch != nil {
		if err = patch.Apply(view.Overrides, id == 0); err != nil {
			return view, err
		}
		if err = saveSettings(ctx, tx, id, view.Overrides); err != nil {
			return view, err
		}
	}
	view.Effective = entity.DefaultSettings(home)
	maps.Copy(view.Effective, global)
	maps.Copy(view.Effective, view.Overrides)
	return view, tx.Commit()
}

func projectSettings(ctx context.Context, tx *sql.Tx, id int64) (entity.Settings, error) {
	var data, base string
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(s.settings,'{}'),p.base FROM projects p
 LEFT JOIN project_settings s ON s.project_id=p.id WHERE p.id=?`, id).Scan(&data, &base)
	if err != nil {
		return nil, err
	}
	var settings entity.Settings
	if err = json.Unmarshal([]byte(data), &settings); err != nil {
		return nil, err
	}
	if base != "" {
		settings["base"], _ = json.Marshal(base)
	}
	return settings, nil
}

func saveSettings(ctx context.Context, tx *sql.Tx, id int64, settings entity.Settings) error {
	if id == 0 {
		data, err := json.Marshal(settings)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE global_settings SET settings=? WHERE id=1", string(data))
		return err
	}
	// Registration and the project API share the same base column.
	var base string
	if raw, ok := settings["base"]; ok {
		if err := json.Unmarshal(raw, &base); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, "UPDATE projects SET base=?,updated_at=? WHERE id=? AND (remote<>'' OR ?='')", base, nowString(), id, base)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil {
		return err
	} else if count == 0 {
		return errors.New("base requires remote")
	}
	fields := maps.Clone(settings)
	delete(fields, "base")
	data, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO project_settings(project_id,settings) VALUES (?,?)
 ON CONFLICT(project_id) DO UPDATE SET settings=excluded.settings`, id, string(data))
	return err
}
