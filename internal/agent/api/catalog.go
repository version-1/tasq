package api

import (
	"context"
	"errors"
	"strings"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

type Project struct {
	ID   int64  `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type ProjectList func(context.Context) ([]Project, error)

var (
	errTracker = errors.New("invalid tracker response")
	errOwner   = errors.New("unknown task owner")
)

type result struct {
	ID         int64  `json:"id"`
	Status     string `json:"status"`
	FinishedAt string `json:"finished_at"`
}

type overview struct {
	ID           int64   `json:"id"`
	Project      Project `json:"project"`
	Name         string  `json:"name"`
	Enabled      bool    `json:"enabled"`
	Repeat       bool    `json:"repeat"`
	CronFormula  *string `json:"cron_formula,omitempty"`
	StartedAt    string  `json:"started_at"`
	ScheduledAt  *string `json:"scheduled_at"`
	State        string  `json:"state"`
	ActiveRunID  *int64  `json:"active_run_id,omitempty"`
	LatestResult *result `json:"latest_result"`
}

func (s server) catalog(ctx context.Context) ([]Project, map[int64]Project, error) {
	list, err := s.listProjects(ctx)
	if err != nil || list == nil {
		return nil, nil, errTracker
	}
	owners := make(map[int64]Project, len(list))
	keys := make(map[string]bool, len(list))
	for _, p := range list {
		_, err := entity.NormalizeUpdateProject(entity.UpdateProjectInput{Key: &p.Key})
		if err != nil || p.Key != strings.TrimSpace(p.Key) || p.ID <= 0 || owners[p.ID].ID != 0 || keys[p.Key] || strings.TrimSpace(p.Name) == "" {
			return nil, nil, errTracker
		}
		owners[p.ID] = p
		keys[p.Key] = true
	}
	return list, owners, nil
}

func (s server) projectsIndex(q request) (any, error) {
	list, _, err := s.catalog(q.ctx)
	return list, err
}

func (s server) tasksIndex(q request) (any, error) {
	_, owners, err := s.catalog(q.ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.TaskOverviews(q.ctx)
	if err != nil {
		return nil, err
	}
	out := make([]overview, len(rows))
	for i, row := range rows {
		p, ok := owners[row.ProjectID]
		if !ok {
			return nil, errOwner
		}
		out[i] = overview{
			ID: row.ID, Project: p, Name: row.Name, Enabled: row.Enabled, Repeat: row.Repeat,
			CronFormula: row.CronFormula, StartedAt: row.StartedAt, ScheduledAt: row.ScheduledAt,
			State: row.State, ActiveRunID: row.ActiveRunID,
		}
		if r := row.Latest; r != nil {
			out[i].LatestResult = &result{r.ID, r.Status, r.FinishedAt}
		}
	}
	return out, nil
}
