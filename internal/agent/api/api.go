// Package api serves the Agent management OpenAPI contract.
package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/version-1/tasq/internal/agent/schedule"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/agent/task"
)

// ProjectLookup checks the owning tracker. Missing projects return sql.ErrNoRows.
type ProjectLookup func(context.Context, int64) error

type Queue interface {
	Manual(context.Context, int64, int64) (store.Run, error)
	CancelQueued(context.Context, int64, int64, int64) (store.Run, error)
}

// CancelRunning stops the specified turn and returns its committed cancellation.
// Return sql.ErrNoRows if another terminal transition won.
type CancelRunning func(ctx context.Context, project, task, run int64) (store.Run, error)

type server struct {
	now          func() time.Time
	location     *time.Location
	projects     ProjectLookup
	listProjects ProjectList
	tasks        *task.Service
	db           *store.Store
	queue        Queue
	cancel       CancelRunning
}

func New(projects ProjectLookup, listProjects ProjectList, db *store.Store, now func() time.Time, location *time.Location, queue Queue, cancel CancelRunning) http.Handler {
	s := server{
		now: now, location: location, projects: projects, listProjects: listProjects,
		tasks: task.New(db, now, location), db: db, queue: queue, cancel: cancel,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/projects", s.handle(200, s.projectsIndex))
	mux.HandleFunc("GET /api/v1/tasks", s.handle(200, s.tasksIndex))
	const collection = "/api/v1/projects/{project_id}/tasks"
	const item = collection + "/{task_id}"
	const runs = item + "/runs"
	const run = runs + "/{run_id}"
	mux.HandleFunc("POST "+collection+"/schedule-preview", s.handle(200, s.preview))
	mux.HandleFunc("GET "+collection, s.handle(200, s.listTasks))
	mux.HandleFunc("POST "+collection, s.handle(201, s.create))
	mux.HandleFunc("GET "+item, s.handle(200, s.get))
	mux.HandleFunc("PUT "+item, s.handle(200, s.replace))
	mux.HandleFunc("DELETE "+item, s.handle(204, s.delete))
	mux.HandleFunc("POST "+item+"/session/reset", s.handle(200, s.reset))
	mux.HandleFunc("GET "+runs, s.handle(200, s.listRuns))
	mux.HandleFunc("POST "+runs, s.handle(202, s.manual))
	mux.HandleFunc("GET "+run, s.handle(200, s.getRun))
	mux.HandleFunc("POST "+run+"/cancel", s.handle(200, s.cancelRun))
	return mux
}

type request struct {
	ctx                context.Context
	project, task, run int64
	body               io.Reader
}

func (s server) handle(status int, action func(request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := request{ctx: r.Context(), body: r.Body}
		for name, dest := range map[string]*int64{"project_id": &q.project, "task_id": &q.task, "run_id": &q.run} {
			if raw := r.PathValue(name); raw != "" {
				id, err := strconv.ParseUint(raw, 10, 63)
				if err != nil || id == 0 {
					writeError(w, task.ErrInvalid)
					return
				}
				*dest = int64(id)
			}
		}
		if r.Method != http.MethodPut && !(r.Method == http.MethodPost && q.task == 0) {
			if _, err := io.ReadFull(r.Body, make([]byte, 1)); err != io.EOF {
				writeError(w, task.ErrInvalid)
				return
			}
		}
		if q.project != 0 {
			if err := s.projects(q.ctx, q.project); err != nil {
				writeError(w, err)
				return
			}
		}
		result, err := action(q)
		if err != nil {
			writeError(w, err)
			return
		}
		if status == 204 {
			w.WriteHeader(status)
			return
		}
		respond(w, status, result)
	}
}

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

var errFinished = errors.New("run finished")

func writeError(w http.ResponseWriter, err error) {
	for _, e := range []struct {
		cause         error
		status        int
		code, message string
	}{
		{errTracker, 502, "tracker_unavailable", "Cannot verify Tracker projects."},
		{errOwner, 409, "unknown_project", "Task owner missing from Tracker projects."},
		{schedule.ErrStartedAt, 400, "invalid_started_at", schedule.ErrStartedAt.Error()},
		{errCron, 400, "invalid_cron_formula", "Invalid or unreachable cron_formula for repeat."},
		{task.ErrInvalid, 400, "invalid_input", "Invalid identifier or body or schedule."},
		{sql.ErrNoRows, 404, "not_found", "Resource missing or outside the parent scope."},
		{store.ErrBusy, 409, "agent_busy", "Run already queued or running."},
		{store.ErrDisabled, 409, "task_disabled", "Enable Task before manual execution."},
		{errFinished, 409, "run_finished", "Run already ended."},
		{store.ErrRunning, 409, "agent_running", "Cannot delete or reset during execution."},
	} {
		if errors.Is(err, e.cause) {
			respond(w, e.status, map[string]string{"code": e.code, "message": e.message})
			return
		}
	}
	respond(w, 500, map[string]string{"code": "internal_error", "message": "Agent operation failed."})
}

func (s server) listTasks(q request) (any, error) {
	tasks, err := s.tasks.List(q.ctx, q.project)
	out := make([]taskResponse, len(tasks))
	for i, t := range tasks {
		out[i] = toTask(t)
	}
	return out, err
}

func (s server) create(q request) (any, error) {
	in, err := decodeTask(q.body)
	if err != nil {
		return nil, err
	}
	t, err := s.tasks.Create(q.ctx, q.project, in)
	return toTask(t), err
}

func (s server) replace(q request) (any, error) {
	in, err := decodeTask(q.body)
	if err != nil {
		return nil, err
	}
	t, err := s.tasks.Replace(q.ctx, q.project, q.task, in)
	return toTask(t), err
}

func (s server) get(q request) (any, error) {
	t, err := s.tasks.Get(q.ctx, q.project, q.task)
	return toTask(t), err
}

func (s server) reset(q request) (any, error) {
	t, err := s.tasks.ResetSession(q.ctx, q.project, q.task)
	return toTask(t), err
}

func (s server) delete(q request) (any, error) {
	return nil, s.tasks.Delete(q.ctx, q.project, q.task)
}

func (s server) listRuns(q request) (any, error) {
	runs, err := s.db.Runs(q.ctx, q.project, q.task)
	out := make([]runResponse, len(runs))
	for i, r := range runs {
		out[i] = toRun(r)
	}
	return out, err
}

func (s server) getRun(q request) (any, error) {
	r, err := s.db.Run(q.ctx, q.project, q.task, q.run)
	return toRun(r), err
}

func (s server) manual(q request) (any, error) {
	r, err := s.queue.Manual(q.ctx, q.project, q.task)
	return toRun(r), err
}

func (s server) cancelRun(q request) (any, error) {
	r, err := s.queue.CancelQueued(q.ctx, q.project, q.task, q.run)
	if !errors.Is(err, sql.ErrNoRows) {
		return toRun(r), err
	}
	// A worker may have claimed the run while the request was in flight.
	r, err = s.db.Run(q.ctx, q.project, q.task, q.run)
	if err != nil {
		return nil, err
	}
	if r.Status != "running" {
		return nil, errFinished
	}
	r, err = s.cancel(q.ctx, q.project, q.task, q.run)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errFinished
	}
	return toRun(r), err
}
