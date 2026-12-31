// Package schedule calculates Agent task occurrences without tracking consumption.
package schedule

import (
	"errors"
	"regexp"
	"time"
)

type Schedule struct {
	StartedAt time.Time
	cron      *expression
	location  *time.Location
}

var ErrStartedAt = errors.New("started_at must be an RFC 3339 timestamp")

var timestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

// New accepts nil for omitted API fields. Pass time.Local for the service zone.
func New(startedAt *string, repeat bool, formula *string, now time.Time, location *time.Location) (Schedule, error) {
	if location == nil {
		return Schedule{}, errors.New("missing service location")
	}
	if repeat != (formula != nil) {
		return Schedule{}, errors.New("cron_formula must be present exactly when repeat is true")
	}
	s := Schedule{StartedAt: now, location: location}
	if startedAt != nil {
		start, err := time.Parse(time.RFC3339, *startedAt)
		if err != nil || !timestamp.MatchString(*startedAt) {
			return Schedule{}, ErrStartedAt
		}
		s.StartedAt = start
	}
	if repeat {
		expr, err := parse(*formula)
		if err != nil {
			return Schedule{}, err
		}
		s.cron = expr
	}
	return s, nil
}

// First includes the start instant when it is itself a match.
func (s Schedule) First() (time.Time, error) {
	if s.cron == nil {
		return s.StartedAt, nil
	}
	return s.cron.matchFrom(s.StartedAt.In(s.location))
}

// Next returns nil after a one-shot is consumed. Missed runs are not replayed.
func (s Schedule) Next(now time.Time) (*time.Time, error) {
	if s.cron == nil {
		return nil, nil
	}
	start := s.StartedAt
	if !now.Before(start) {
		start = now.Add(time.Nanosecond)
	}
	next, err := s.cron.matchFrom(start.In(s.location))
	if err != nil {
		return nil, err
	}
	return &next, nil
}
