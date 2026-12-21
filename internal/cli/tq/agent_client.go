package tq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type taskFields struct {
	Name        string `json:"name"`
	Instruction string `json:"instruction"`
	Enabled     bool   `json:"enabled"`
	StartedAt   string `json:"started_at,omitempty"`
	Repeat      bool   `json:"repeat"`
	Cron        string `json:"cron_formula,omitempty"`
}

type agentTask struct {
	taskFields
	ID        int64 `json:"id"`
	ProjectID int64 `json:"project_id"`
	AgentID   int64 `json:"agent_id"`
	Session   struct {
		ID       int64   `json:"id"`
		ThreadID *string `json:"thread_id"`
	} `json:"session"`
	ScheduledAt *string `json:"scheduled_at"`
	State       string  `json:"state"`
	ActiveRunID int64   `json:"active_run_id,omitempty"`
}

type agentRun struct {
	ID          int64   `json:"id"`
	TaskID      int64   `json:"task_id"`
	Trigger     string  `json:"trigger"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	ScheduledAt string  `json:"scheduled_at,omitempty"`
	StartedAt   string  `json:"started_at,omitempty"`
	FinishedAt  string  `json:"finished_at,omitempty"`
	Instruction string  `json:"instruction,omitempty"`
	FinalAnswer *string `json:"final_answer,omitempty"`
	Reason      string  `json:"reason,omitempty"`
	Error       string  `json:"error,omitempty"`
}

type agentClient struct {
	base       string
	httpClient *http.Client
}

func newAgentClient(endpoint string, client *http.Client) (agentClient, error) {
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return agentClient{}, usageError("provide an HTTP(S) base URL with --agent-url or TQ_AGENT_URL")
	}
	return agentClient{strings.TrimRight(endpoint, "/"), client}, nil
}

// Agent returns direct JSON, unlike the issue tracker's data envelope.
func (c agentClient) request(ctx context.Context, method, path string, input *taskFields, status int, out any) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("agent: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != status {
		var problem struct{ Code, Message string }
		if json.NewDecoder(res.Body).Decode(&problem) == nil && problem.Message != "" {
			return fmt.Errorf("agent %s %s: %s", res.Status, problem.Code, problem.Message)
		}
		return fmt.Errorf("agent %s returned %s", path, res.Status)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return fmt.Errorf("decode agent response: %w", err)
	}
	return nil
}
