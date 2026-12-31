// Package task manages project-scoped Agent tasks and their persistent sessions.
package task

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/version-1/tasq/internal/agent/schedule"
	"github.com/version-1/tasq/internal/agent/store"
)

var ErrInvalid = errors.New("invalid task")

type Service struct {
	db       *store.Store
	now      func() time.Time
	location *time.Location
}

func New(db *store.Store, now func() time.Time, location *time.Location) *Service {
	return &Service{db, now, location}
}

// Input contains only writable fields. Enabled and StartedAt may be omitted on creation.
type Input struct {
	Name, Instruction      string
	Repeat                 bool
	CronFormula, StartedAt *string
	Enabled                *bool
}

func (s *Service) List(ctx context.Context, project int64) ([]store.Task, error) {
	return s.db.Tasks(ctx, project)
}
func (s *Service) Get(ctx context.Context, project, id int64) (store.Task, error) {
	return s.db.Task(ctx, project, id)
}
func (s *Service) ResetSession(ctx context.Context, project, id int64) (store.Task, error) {
	return s.db.ResetSession(ctx, project, id)
}
func (s *Service) Delete(ctx context.Context, project, id int64) error {
	return s.db.DeleteTask(ctx, project, id)
}

func (s *Service) Create(ctx context.Context, project int64, in Input) (store.Task, error) {
	if project <= 0 {
		return store.Task{}, ErrInvalid
	}
	t, err := s.prepare(store.Task{ProjectID: project}, in, s.now())
	if err != nil {
		return store.Task{}, err
	}
	return s.db.CreateTask(ctx, t)
}

func (s *Service) Replace(ctx context.Context, project, id int64, in Input) (store.Task, error) {
	if in.Enabled == nil || in.StartedAt == nil {
		return store.Task{}, ErrInvalid
	}
	now := s.now()
	return s.db.EditTask(ctx, project, id, now.Format(time.RFC3339Nano), func(old store.Task) (store.Task, error) {
		return s.prepare(old, in, now)
	})
}

func (s *Service) prepare(old store.Task, in Input, now time.Time) (store.Task, error) {
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Instruction) == "" {
		return store.Task{}, ErrInvalid
	}
	plan, err := schedule.New(in.StartedAt, in.Repeat, in.CronFormula, now, s.location)
	if err != nil {
		return store.Task{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	t := old
	t.Name, t.Instruction = in.Name, in.Instruction
	t.Enabled = in.Enabled == nil || *in.Enabled
	t.StartedAt = plan.StartedAt.Format(time.RFC3339Nano)
	t.Repeat, t.CronFormula = in.Repeat, in.CronFormula
	previous, _ := time.Parse(time.RFC3339, old.StartedAt)
	same := old.ID != 0 && previous.Equal(plan.StartedAt) && old.Repeat == in.Repeat &&
		(!in.Repeat || *old.CronFormula == *in.CronFormula)
	t.Consumed = same && old.Consumed
	if same && old.Enabled == t.Enabled {
		return t, nil
	}

	// Validate reachability even for a disabled schedule.
	due, err := plan.First()
	if err != nil {
		return store.Task{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	t.ScheduledAt = nil
	if !t.Enabled || t.Consumed {
		return t, nil
	}
	if same && t.Repeat && due.Before(now) {
		next, err := plan.Next(now)
		if err != nil {
			return store.Task{}, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		due = *next
	}
	date := due.Format(time.RFC3339Nano)
	t.ScheduledAt = &date
	return t, nil
}
