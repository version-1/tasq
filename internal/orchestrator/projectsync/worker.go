// Package projectsync drains managed project requests independently of issue dispatch.
package projectsync

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/repository"
)

type Tracker interface {
	Projects(context.Context) ([]entity.Project, error)
	ProjectAction(context.Context, int64, entity.ProjectAction) (entity.Project, error)
	ManagedRoot(context.Context) (string, error)
}

type Worker struct {
	Tracker Tracker

	reports map[int64]entity.ProjectAction
}

func (w *Worker) Run(ctx context.Context, interval time.Duration) {
	w.reports = make(map[int64]entity.ProjectAction)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		w.poll(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) poll(ctx context.Context) {
	for id, action := range w.reports {
		if ctx.Err() != nil {
			return
		}
		w.report(ctx, id, action)
	}
	listCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	projects, err := w.Tracker.Projects(listCtx)
	cancel()
	if err != nil {
		log.Printf("list project requests: %v", err)
		return
	}
	for _, p := range projects {
		if ctx.Err() != nil {
			return
		}
		if p.Claimed || (p.Operation != entity.OpClone && p.Operation != entity.OpSync) {
			continue
		}
		w.process(ctx, p)
	}
}

func (w *Worker) process(ctx context.Context, p entity.Project) {
	settingsCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	root, err := w.Tracker.ManagedRoot(settingsCtx)
	cancel()
	if err != nil {
		log.Printf("project %d settings: %v", p.ID, err)
		return
	}
	if ctx.Err() != nil {
		return
	}
	// Finish receiving the claim even during shutdown so we can report cancellation.
	claimCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	claimed, err := w.Tracker.ProjectAction(claimCtx, p.ID, entity.ProjectAction{Action: "claim", Revision: p.Revision})
	cancel()
	if errors.Is(err, entity.ErrProjectTransition) {
		return
	}
	if err != nil {
		log.Printf("claim project %d: %v", p.ID, err)
		return
	}
	gitCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	_, err = (repository.Manager{Root: root}).Sync(gitCtx, claimed.Key, claimed.Remote)
	cancel()
	action := entity.ProjectAction{Action: "complete", Revision: claimed.Revision}
	if err != nil {
		action.Action = "fail"
		action.FailureReason = err.Error()
	}
	w.report(ctx, p.ID, action)
}

// Retry only the revision-guarded result if the tracker was unavailable.
func (w *Worker) report(ctx context.Context, id int64, action entity.ProjectAction) {
	reportCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, err := w.Tracker.ProjectAction(reportCtx, id, action)
	if err != nil && !errors.Is(err, entity.ErrProjectTransition) {
		log.Printf("report project %d: %v", id, err)
		w.reports[id] = action
		return
	}
	delete(w.reports, id)
}
