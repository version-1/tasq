// Package projectsync drains managed project requests independently of issue dispatch.
package projectsync

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/orchestrator/repository"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
)

type Tracker interface {
	repository.SettingsReader
	ProjectIssues(context.Context, int64) ([]entity.Issue, error)
	AllProjects(context.Context) ([]entity.Project, error)
	ProjectAction(context.Context, int64, entity.ProjectAction) (entity.Project, error)
	ManagedRoot(context.Context) (string, error)
}

type Worker struct {
	Tracker     Tracker
	Store       *runstore.Store
	StopProject func(context.Context, entity.Project, []int64) (bool, error)

	Home    string
	reports map[int64]pendingReport
}

type pendingReport struct {
	action entity.ProjectAction
	lock   *os.File
}

func (w *Worker) Run(ctx context.Context, interval time.Duration) {
	w.reports = make(map[int64]pendingReport)
	defer func() {
		for _, r := range w.reports {
			r.lock.Close()
		}
	}()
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
	for id, r := range w.reports {
		if ctx.Err() != nil {
			return
		}
		w.report(ctx, id, r)
	}
	listCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	projects, err := w.Tracker.AllProjects(listCtx)
	cancel()
	if err != nil {
		log.Printf("list project requests: %v", err)
		return
	}
	for _, p := range projects {
		if ctx.Err() != nil {
			return
		}
		if p.Operation == "" && p.Status != entity.ProjectArchived {
			continue
		}
		w.process(ctx, p)
	}
}

func (w *Worker) process(ctx context.Context, p entity.Project) {
	// The lock lives outside managed_root so changing settings cannot orphan
	// a running operation. Closing the descriptor on process exit releases it.
	path := filepath.Join(w.Home, fmt.Sprintf("project-%d.lock", p.ID))
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		log.Printf("open project lock: %v", err)
		return
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			log.Printf("lock project %d: %v", p.ID, err)
		}
		return
	}
	action := w.execute(ctx, p)
	if action.Action == "" {
		lock.Close()
		return
	}
	w.report(ctx, p.ID, pendingReport{action: action, lock: lock})
}

func (w *Worker) execute(ctx context.Context, p entity.Project) entity.ProjectAction {
	var ids []int64
	// A restore can arrive between polls, before archive was observed.
	if p.Status == entity.ProjectArchived || p.Operation == entity.OpPurge || (p.Operation == entity.OpClone && w.StopProject != nil) {
		if w.StopProject == nil || w.Store == nil {
			return entity.ProjectAction{}
		}
		stopCtx, stopCancel := context.WithTimeout(ctx, 10*time.Second)
		defer stopCancel()
		issues, err := w.Tracker.ProjectIssues(stopCtx, p.ID)
		if err != nil {
			log.Printf("list project issues: %v", err)
			return entity.ProjectAction{}
		}
		for _, i := range issues {
			if i.ProjectID == p.ID {
				ids = append(ids, i.ID)
			}
		}
		stopped, err := w.StopProject(stopCtx, p, ids)
		if err != nil {
			log.Printf("stop project %d: %v", p.ID, err)
		}
		if err != nil || !stopped || p.Operation == "" {
			return entity.ProjectAction{}
		}
	}
	// A claimed revision with no lock holder was interrupted. The tracker
	// rejects this report if another worker already finished that revision.
	if p.Claimed {
		return entity.ProjectAction{Action: "fail", Revision: p.Revision, FailureReason: "Project operation interrupted; retry the request"}
	}
	settingsCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	root, err := w.Tracker.ManagedRoot(settingsCtx)
	cancel()
	if err != nil {
		log.Printf("project %d settings: %v", p.ID, err)
		return entity.ProjectAction{}
	}
	if ctx.Err() != nil {
		return entity.ProjectAction{}
	}
	manager := repository.Manager{Root: root, Settings: w.Tracker}
	var trees []runstore.Worktree
	if p.Operation == entity.OpPurge {
		trees, err = w.Store.Worktrees(ctx)
		if err == nil {
			checkCtx, finish := context.WithTimeout(ctx, 2*time.Minute)
			err = manager.CheckPurge(checkCtx, p, trees)
			finish()
		}
		if err != nil {
			return entity.ProjectAction{Action: "fail", Revision: p.Revision, FailureReason: err.Error()}
		}
	}
	// Finish receiving the claim even during shutdown so we can report cancellation.
	claimCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	claimed, err := w.Tracker.ProjectAction(claimCtx, p.ID, entity.ProjectAction{Action: "claim", Revision: p.Revision})
	cancel()
	if errors.Is(err, entity.ErrProjectTransition) {
		if p.Operation == entity.OpPurge {
			return entity.ProjectAction{Action: "fail", Revision: p.Revision, FailureReason: "Purge conflict: check external document links"}
		}
		return entity.ProjectAction{}
	}
	if err != nil {
		log.Printf("claim project %d: %v", p.ID, err)
		return entity.ProjectAction{}
	}
	gitCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	if claimed.Operation == entity.OpPurge {
		err = manager.Purge(gitCtx, claimed, trees)
		if err == nil {
			err = w.Store.DeleteProjectIssueData(gitCtx, ids)
		}
	} else {
		_, err = manager.Sync(gitCtx, claimed.Key, claimed.Remote)
	}
	cancel()
	action := entity.ProjectAction{Action: "complete", Revision: claimed.Revision}
	if err != nil {
		action.Action = "fail"
		action.FailureReason = err.Error()
	}
	return action
}

// Retry only the revision-guarded result if the tracker was unavailable.
func (w *Worker) report(ctx context.Context, id int64, r pendingReport) {
	reportCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, err := w.Tracker.ProjectAction(reportCtx, id, r.action)
	if err != nil && !errors.Is(err, entity.ErrProjectTransition) {
		log.Printf("report project %d: %v", id, err)
		w.reports[id] = r
		return
	}
	r.lock.Close()
	delete(w.reports, id)
}
