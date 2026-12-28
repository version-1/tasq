package api

import (
	"errors"
	"time"

	"github.com/version-1/tasq/internal/agent/schedule"
	"github.com/version-1/tasq/internal/agent/task"
)

var errCron = errors.New("invalid cron formula")

type schedulePreview struct {
	StartedAt        string `json:"started_at"`
	ScheduledAt      string `json:"scheduled_at"`
	TimeZone         string `json:"time_zone"`
	UTCOffsetSeconds int    `json:"utc_offset_seconds"`
}

func (s server) preview(q request) (any, error) {
	var start, formula *string
	var repeat *bool
	fields := map[string]any{"started_at": &start, "repeat": &repeat, "cron_formula": &formula}
	if err := decodeFields(q.body, fields); err != nil || repeat == nil {
		return nil, task.ErrInvalid
	}
	plan, err := schedule.New(start, *repeat, formula, s.now(), s.location)
	if errors.Is(err, schedule.ErrStartedAt) {
		return nil, err
	}
	if err != nil {
		return nil, errCron
	}
	due, err := plan.First()
	if err != nil {
		return nil, errCron
	}
	zone, offset := due.In(s.location).Zone()
	if name := s.location.String(); name != "Local" && name != "" {
		zone = name
	}
	return schedulePreview{
		StartedAt:   plan.StartedAt.Format(time.RFC3339Nano),
		ScheduledAt: due.Format(time.RFC3339Nano),
		TimeZone:    zone, UTCOffsetSeconds: offset,
	}, nil
}
