// Package scheduler admits Agent runs and assigns persistent execution slots.
package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/version-1/tasq/internal/agent/schedule"
	"github.com/version-1/tasq/internal/agent/store"
)

const DefaultLimit = 10

type Scheduler struct {
	db       *store.Store
	now      func() time.Time
	location *time.Location
	limit    int
}

func New(db *store.Store, now func() time.Time, location *time.Location, limit int) *Scheduler {
	if limit <= 0 {
		limit = DefaultLimit
	}
	return &Scheduler{db, now, location, limit}
}

func (s *Scheduler) Manual(ctx context.Context, project, task int64) (store.Run, error) {
	return s.db.Queue(ctx, project, task, s.now().Format(time.RFC3339Nano))
}

// Claim returns sql.ErrNoRows when full or empty. Workers can claim again
// immediately after persisting a terminal result.
func (s *Scheduler) Claim(ctx context.Context) (store.Run, error) {
	return s.db.ClaimNext(ctx, s.limit, s.now().Format(time.RFC3339Nano))
}

func (s *Scheduler) CancelQueued(ctx context.Context, project, task, id int64) (store.Run, error) {
	return s.db.CancelQueued(ctx, project, task, id, s.now().Format(time.RFC3339Nano))
}

type occurrence struct {
	store.Occurrence
	at time.Time
}

// Tick admits valid occurrences even if another task has an invalid schedule.
// Equal instants retain task ID order.
func (s *Scheduler) Tick(ctx context.Context) ([]store.Run, error) {
	return s.process(ctx, s.now(), s.db.Admit)
}

// Recover runs once before accepting requests. Use the same cutoff for all
// tasks, even if scanning the queue crosses another schedule boundary.
func (s *Scheduler) Recover(ctx context.Context) ([]store.Run, error) {
	now := s.now()
	if err := s.db.InterruptRunning(ctx, now.Format(time.RFC3339Nano)); err != nil {
		return nil, err
	}
	return s.process(ctx, now, s.db.Miss)
}

type admission func(context.Context, store.Occurrence, string, *string) (store.Run, error)

func (s *Scheduler) process(ctx context.Context, now time.Time, admit admission) ([]store.Run, error) {
	tasks, err := s.db.Occurrences(ctx)
	if err != nil {
		return nil, err
	}
	var due []occurrence
	var problems []error
	for _, t := range tasks {
		at, err := time.Parse(time.RFC3339, t.Due)
		if err != nil {
			problems = append(problems, fmt.Errorf("task %d: %w", t.TaskID, err))
		} else if !at.After(now) {
			due = append(due, occurrence{t, at})
		}
	}
	sort.SliceStable(due, func(i, j int) bool { return due[i].at.Before(due[j].at) })
	var runs []store.Run
	for _, o := range due {
		if err := ctx.Err(); err != nil {
			return runs, err
		}
		next, err := o.next(now, s.location)
		if err != nil {
			problems = append(problems, fmt.Errorf("task %d: %w", o.TaskID, err))
			continue
		}
		r, err := admit(ctx, o.Occurrence, now.Format(time.RFC3339Nano), next)
		// Another writer edited, deleted or already admitted this occurrence.
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return runs, err
		}
		runs = append(runs, r)
	}
	return runs, errors.Join(problems...)
}

func (o occurrence) next(now time.Time, location *time.Location) (*string, error) {
	repeat := o.CronFormula != nil
	plan, err := schedule.New(&o.StartedAt, repeat, o.CronFormula, now, location)
	if err != nil {
		return nil, err
	}
	if !repeat {
		if !o.at.Equal(plan.StartedAt) {
			return nil, errors.New("unexpected one-shot date")
		}
		return nil, nil
	}
	match, err := plan.Next(o.at.Add(-time.Nanosecond))
	if err != nil {
		return nil, err
	}
	if !match.Equal(o.at) {
		return nil, errors.New("date does not match cron formula")
	}
	next, err := plan.Next(now)
	if err != nil {
		return nil, err
	}
	date := next.Format(time.RFC3339Nano)
	return &date, nil
}
