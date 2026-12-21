package tq

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const agentHelp = `Usage: tq agent task <action> [ids] --project KEY [--agent-url URL] [flags]
  create --name NAME --instruction TEXT   Use - for stdin
  list | get TASK | update TASK [flags] | delete TASK
  run TASK | cancel TASK RUN | reset-session TASK
  runs TASK | get-run TASK RUN

Create and update flags: --name, --instruction, --started-at RFC3339,
  --enabled=true|false, --repeat=true|false, --cron-formula '0 9 * * *'
Creation defaults to enabled, once, at the service's current time.
Set TQ_AGENT_URL or pass --agent-url for the Agent management service.
`

type taskCommand struct {
	action            string
	taskID, runID     int64
	project, endpoint string
	values            taskFields
	changed           map[string]bool
}

func (a app) routeAgent(ctx context.Context, args []string, cfg config) error {
	if len(args) > 0 && args[0] == "task" {
		args = args[1:]
	} else if len(args) > 0 && !agentHelpArg(args[0]) {
		return usageError("expected agent task")
	}
	if len(args) == 0 || agentHelpArg(args[0]) || (len(args) == 2 && agentHelpArg(args[1])) {
		fmt.Fprint(a.stdout, agentHelp)
		return nil
	}
	cmd, err := parseTaskCommand(args)
	if err != nil {
		return err
	}
	client, err := newAgentClient(cmd.endpoint, a.client.httpClient)
	if err != nil {
		return err
	}
	if cmd.values.Instruction == "-" {
		data, err := io.ReadAll(a.stdin)
		if err != nil {
			return err
		}
		cmd.values.Instruction = string(data)
	}
	project, err := a.client.projectByKey(ctx, cmd.project)
	if err != nil {
		return err
	}
	if project.ID <= 0 {
		return fmt.Errorf("invalid project ID for %q", cmd.project)
	}
	path := fmt.Sprintf("/api/v1/projects/%d/tasks", project.ID)
	if cmd.taskID != 0 {
		path += fmt.Sprintf("/%d", cmd.taskID)
	}
	result, err := cmd.execute(ctx, client, path)
	if err != nil {
		return err
	}
	if cfg.output == "json" {
		return writeJSON(a.stdout, result)
	}
	writeAgentText(a.stdout, result)
	return nil
}

func agentHelpArg(s string) bool { return s == "help" || s == "--help" || s == "-help" }

func parseTaskCommand(args []string) (taskCommand, error) {
	cmd := taskCommand{action: args[0], changed: make(map[string]bool)}
	args = args[1:]
	var ids []*int64
	switch cmd.action {
	case "list", "create":
	case "get", "update", "delete", "run", "reset-session", "runs":
		ids = []*int64{&cmd.taskID}
	case "cancel", "get-run":
		ids = []*int64{&cmd.taskID, &cmd.runID}
	default:
		return cmd, usageError("unknown agent task action %q", cmd.action)
	}
	for _, dest := range ids {
		if len(args) == 0 {
			return cmd, usageError("missing ID for agent task %s", cmd.action)
		}
		id, err := parseID(args[0])
		if err != nil {
			return cmd, err
		}
		*dest = id
		args = args[1:]
	}
	fs := newFlagSet("agent task " + cmd.action)
	fs.StringVar(&cmd.project, "project", "", "project key")
	fs.StringVar(&cmd.endpoint, "agent-url", os.Getenv("TQ_AGENT_URL"), "management URL")
	if cmd.action == "create" || cmd.action == "update" {
		v := &cmd.values
		fs.StringVar(&v.Name, "name", "", "task name")
		fs.StringVar(&v.Instruction, "instruction", "", "instructions or - for stdin")
		fs.StringVar(&v.StartedAt, "started-at", "", "RFC3339 start")
		fs.BoolVar(&v.Enabled, "enabled", true, "enable task")
		fs.BoolVar(&v.Repeat, "repeat", false, "repeat task")
		fs.StringVar(&v.Cron, "cron-formula", "", "five-field schedule")
	}
	if err := fs.Parse(args); err != nil {
		return cmd, usageError("%s", err)
	}
	if fs.NArg() != 0 || strings.TrimSpace(cmd.project) == "" {
		return cmd, usageError("expected --project KEY and no extra arguments")
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name != "project" && f.Name != "agent-url" {
			cmd.changed[f.Name] = true
		}
	})
	if cmd.action == "update" && len(cmd.changed) == 0 {
		return cmd, usageError("update requires a task field")
	}
	return cmd, nil
}

func (cmd taskCommand) fields(current taskFields) (taskFields, error) {
	v := cmd.values
	if cmd.action == "update" {
		if !cmd.changed["name"] {
			v.Name = current.Name
		}
		if !cmd.changed["instruction"] {
			v.Instruction = current.Instruction
		}
		if !cmd.changed["enabled"] {
			v.Enabled = current.Enabled
		}
		if !cmd.changed["started-at"] {
			v.StartedAt = current.StartedAt
		}
		if !cmd.changed["repeat"] {
			v.Repeat = current.Repeat
		}
		if v.Repeat && !cmd.changed["cron-formula"] {
			v.Cron = current.Cron
		}
	}
	if strings.TrimSpace(v.Name) == "" || strings.TrimSpace(v.Instruction) == "" {
		return v, usageError("name and instruction must contain text")
	}
	if cmd.changed["started-at"] || cmd.action == "update" {
		if _, err := time.Parse(time.RFC3339, v.StartedAt); err != nil {
			return v, usageError("--started-at must be RFC3339")
		}
	}
	if v.Repeat && len(strings.Fields(v.Cron)) != 5 || !v.Repeat && cmd.changed["cron-formula"] {
		return v, usageError("use a five-field --cron-formula only with repeat enabled")
	}
	return v, nil
}

func (cmd taskCommand) execute(ctx context.Context, c agentClient, path string) (any, error) {
	var task agentTask
	var run agentRun
	switch cmd.action {
	case "create", "update":
		method, status := "POST", 201
		if cmd.action == "update" {
			if err := c.request(ctx, "GET", path, nil, 200, &task); err != nil {
				return nil, err
			}
			method, status = "PUT", 200
		}
		fields, err := cmd.fields(task.taskFields)
		if err != nil {
			return nil, err
		}
		var saved agentTask
		err = c.request(ctx, method, path, &fields, status, &saved)
		return saved, err
	case "list":
		var tasks []agentTask
		err := c.request(ctx, "GET", path, nil, 200, &tasks)
		return tasks, err
	case "get":
		err := c.request(ctx, "GET", path, nil, 200, &task)
		return task, err
	case "delete":
		err := c.request(ctx, "DELETE", path, nil, 204, nil)
		return map[string]int64{"deleted": cmd.taskID}, err
	case "reset-session":
		err := c.request(ctx, "POST", path+"/session/reset", nil, 200, &task)
		return task, err
	case "runs":
		var runs []agentRun
		err := c.request(ctx, "GET", path+"/runs", nil, 200, &runs)
		return runs, err
	case "run":
		err := c.request(ctx, "POST", path+"/runs", nil, 202, &run)
		return run, err
	case "get-run", "cancel":
		path += fmt.Sprintf("/runs/%d", cmd.runID)
		method := "GET"
		if cmd.action == "cancel" {
			method = "POST"
			path += "/cancel"
		}
		err := c.request(ctx, method, path, nil, 200, &run)
		return run, err
	}
	return nil, usageError("unknown task action")
}

func writeAgentText(w io.Writer, result any) {
	switch v := result.(type) {
	case []agentTask:
		for _, item := range v {
			writeAgentText(w, item)
		}
	case []agentRun:
		for _, item := range v {
			writeAgentText(w, item)
		}
	case map[string]int64:
		fmt.Fprintf(w, "Deleted task %d\n", v["deleted"])
	case agentTask:
		fmt.Fprintf(w, "Task: %d  %s\nState: %s\nEnabled: %t\nStarted at: %s\nRepeat: %t\n", v.ID, v.Name, v.State, v.Enabled, v.StartedAt, v.Repeat)
		if v.Repeat {
			fmt.Fprintln(w, "Cron:", v.Cron)
		}
		next := "-"
		if v.ScheduledAt != nil {
			next = *v.ScheduledAt
		}
		fmt.Fprintln(w, "Scheduled at:", next)
		if v.ActiveRunID != 0 {
			fmt.Fprintln(w, "Active run:", v.ActiveRunID)
		}
		fmt.Fprintln(w, "Session:", v.Session.ID)
		if v.Session.ThreadID != nil {
			fmt.Fprintln(w, "Thread:", *v.Session.ThreadID)
		}
		fmt.Fprintln(w, "Instruction:", v.Instruction)
	case agentRun:
		fmt.Fprintf(w, "Run: %d  Task: %d  %s  %s\nCreated at: %s\n", v.ID, v.TaskID, v.Trigger, v.Status, v.CreatedAt)
		for _, field := range [][2]string{{"Scheduled at:", v.ScheduledAt}, {"Started at:", v.StartedAt}, {"Finished at:", v.FinishedAt}, {"Instruction:", v.Instruction}, {"Error:", v.Error}, {"Reason:", v.Reason}} {
			if field[1] != "" {
				fmt.Fprintln(w, field[0], field[1])
			}
		}
		if v.FinalAnswer != nil {
			fmt.Fprintln(w, "Final answer:", *v.FinalAnswer)
		}
	}
}
