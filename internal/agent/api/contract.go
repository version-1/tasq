package api

import (
	"encoding/json"
	"io"

	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/agent/task"
)

// Decode exact field names once each. Explicit null is never a default.
func decodeTask(body io.Reader) (task.Input, error) {
	var in task.Input
	var repeat *bool
	fields := map[string]any{
		"name": &in.Name, "instruction": &in.Instruction, "enabled": &in.Enabled,
		"repeat": &repeat, "started_at": &in.StartedAt, "cron_formula": &in.CronFormula,
	}
	if err := decodeFields(body, fields); err != nil || repeat == nil {
		return in, task.ErrInvalid
	}
	in.Repeat = *repeat
	return in, nil
}

func decodeFields(body io.Reader, fields map[string]any) error {
	d := json.NewDecoder(body)
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return task.ErrInvalid
	}
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok || fields[name] == nil {
			return task.ErrInvalid
		}
		var raw json.RawMessage
		if d.Decode(&raw) != nil || string(raw) == "null" || json.Unmarshal(raw, fields[name]) != nil {
			return task.ErrInvalid
		}
		delete(fields, name)
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') {
		return task.ErrInvalid
	}
	if _, err := d.Token(); err != io.EOF {
		return task.ErrInvalid
	}
	return nil
}

type session struct {
	ID       int64   `json:"id"`
	ThreadID *string `json:"thread_id"`
}

type taskResponse struct {
	ID          int64   `json:"id"`
	ProjectID   int64   `json:"project_id"`
	AgentID     int64   `json:"agent_id"`
	Session     session `json:"session"`
	Name        string  `json:"name"`
	Instruction string  `json:"instruction"`
	Enabled     bool    `json:"enabled"`
	Repeat      bool    `json:"repeat"`
	CronFormula *string `json:"cron_formula,omitempty"`
	StartedAt   string  `json:"started_at"`
	ScheduledAt *string `json:"scheduled_at"`
	State       string  `json:"state"`
	ActiveRunID *int64  `json:"active_run_id,omitempty"`
}

func toTask(t store.Task) taskResponse {
	return taskResponse{
		ID: t.ID, ProjectID: t.ProjectID, AgentID: t.AgentID, Session: session{t.SessionID, t.ThreadID},
		Name: t.Name, Instruction: t.Instruction, Enabled: t.Enabled, Repeat: t.Repeat, CronFormula: t.CronFormula,
		StartedAt: t.StartedAt, ScheduledAt: t.ScheduledAt, State: t.State, ActiveRunID: t.ActiveRunID,
	}
}

type runResponse struct {
	ID          int64   `json:"id"`
	TaskID      int64   `json:"task_id"`
	Trigger     string  `json:"trigger"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	ScheduledAt *string `json:"scheduled_at,omitempty"`
	StartedAt   *string `json:"started_at,omitempty"`
	FinishedAt  *string `json:"finished_at,omitempty"`
	Instruction *string `json:"instruction,omitempty"`
	FinalAnswer *string `json:"final_answer,omitempty"`
	Error       *string `json:"error,omitempty"`
	Reason      *string `json:"reason,omitempty"`
}

func toRun(r store.Run) runResponse {
	return runResponse{
		ID: r.ID, TaskID: r.TaskID, Trigger: r.Trigger, Status: r.Status, CreatedAt: r.CreatedAt,
		ScheduledAt: r.ScheduledAt, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt,
		Instruction: r.Instruction, FinalAnswer: r.FinalAnswer, Error: r.Error, Reason: r.Reason,
	}
}
