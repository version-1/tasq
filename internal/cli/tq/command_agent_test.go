package tq

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const completedTask = `{"id":7,"project_id":4,"agent_id":8,"session":{"id":9,"thread_id":null},"state":"completed","name":"Report","instruction":"one\n  two\n","enabled":true,"started_at":"2026-12-20T09:00:00Z","repeat":false,"scheduled_at":null}`
const successfulRun = `{"id":10,"task_id":7,"trigger":"manual","status":"succeeded","instruction":"one\n  two\n","created_at":"2026-12-20T09:00:00Z","started_at":"2026-12-20T09:00:01Z","finished_at":"2026-12-20T09:00:02Z","final_answer":"done\nok"}`
const taskPath = "/api/v1/projects/4/tasks"

type agentExchange struct {
	method, path string
	body         string
	status       int
	response     string
}

func checkAgentJSON(t *testing.T, got, want string) {
	t.Helper()
	var a, b any
	if json.Unmarshal([]byte(got), &a) != nil || json.Unmarshal([]byte(want), &b) != nil || !reflect.DeepEqual(a, b) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func invokeTask(t *testing.T, format string, args []string, steps ...agentExchange) (int, string, string) {
	t.Helper()
	tracker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/projects" {
			t.Errorf("unexpected tracker request %s %s", r.Method, r.URL)
		}
		fmt.Fprint(w, `{"data":[{"id":2,"key":"other"},{"id":4,"key":"demo"}]}`)
	}))
	defer tracker.Close()
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(steps) == 0 {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			w.WriteHeader(500)
			return
		}
		step := steps[0]
		steps = steps[1:]
		if r.Method != step.method || r.URL.RequestURI() != taskPath+step.path {
			t.Errorf("got %s %s, want %s %s", r.Method, r.URL, step.method, taskPath+step.path)
		}
		body, _ := io.ReadAll(r.Body)
		if step.body != "" {
			if r.Header.Get("Content-Type") != "application/json" {
				t.Error("expected JSON request")
			}
			checkAgentJSON(t, string(body), step.body)
		} else if len(body) != 0 {
			t.Errorf("unexpected body %s", body)
		}
		w.WriteHeader(step.status)
		fmt.Fprint(w, step.response)
	}))
	t.Setenv("TQ_AGENT_URL", agent.URL+"/")
	argv := append([]string{"--api-url", tracker.URL, "--output", format, "agent", "task"}, args...)
	argv = append(argv, "--project", "demo")
	var out, stderr bytes.Buffer
	code := run(t.Context(), argv, strings.NewReader("one\n  two\n"), &out, &stderr)
	agent.Close()
	if len(steps) != 0 {
		t.Errorf("missing requests %+v, stderr %s", steps, stderr.String())
	}
	return code, out.String(), stderr.String()
}

func TestAgentTaskWrites(t *testing.T) {
	get := agentExchange{"GET", "/7", "", 200, completedTask}
	recurring := strings.NewReplacer(`"repeat":false`, `"repeat":true,"cron_formula":"0 9 * * *"`, `"completed"`, `"idle"`, `"scheduled_at":null`, `"scheduled_at":"2026-12-21T09:00:00Z"`).Replace(completedTask)
	for _, tc := range []struct {
		name  string
		args  []string
		steps []agentExchange
	}{
		{"service time", []string{"create", "--name", "Report", "--instruction", "-"}, []agentExchange{
			{"POST", "", `{"name":"Report","instruction":"one\n  two\n","enabled":true,"repeat":false}`, 201, completedTask}}},
		{"explicit time", []string{"create", "--name", "Test", "--instruction", "x\ny", "--enabled=false", "--started-at", "2026-12-21T12:00:00+09:00"}, []agentExchange{
			{"POST", "", `{"name":"Test","instruction":"x\ny","enabled":false,"repeat":false,"started_at":"2026-12-21T12:00:00+09:00"}`, 201, completedTask}}},
		{"completed to recurring", []string{"update", "7", "--repeat", "--cron-formula", "0 9 * * *"}, []agentExchange{
			get, {"PUT", "/7", `{"name":"Report","instruction":"one\n  two\n","enabled":true,"started_at":"2026-12-20T09:00:00Z","repeat":true,"cron_formula":"0 9 * * *"}`, 200, recurring}}},
		{"clear recurrence", []string{"update", "7", "--repeat=false", "--enabled=false"}, []agentExchange{
			{"GET", "/7", "", 200, recurring}, {"PUT", "/7", `{"name":"Report","instruction":"one\n  two\n","enabled":false,"started_at":"2026-12-20T09:00:00Z","repeat":false}`, 200, completedTask}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.steps[len(tc.steps)-1].response
			code, out, stderr := invokeTask(t, "json", tc.args, tc.steps...)
			if code != 0 {
				t.Fatal(stderr)
			}
			checkAgentJSON(t, out, want)
		})
	}
}

func TestAgentTaskActions(t *testing.T) {
	for _, tc := range []struct {
		args string
		step agentExchange
		text string
	}{
		{"list", agentExchange{"GET", "", "", 200, "[" + completedTask + "]"}, "Scheduled at: -"},
		{"get 7", agentExchange{"GET", "/7", "", 200, completedTask}, "one\n  two\n"},
		{"run 7", agentExchange{"POST", "/7/runs", "", 202, `{"id":10,"task_id":7,"trigger":"manual","status":"queued","created_at":"2026-12-21T09:00:00Z"}`}, "queued"},
		{"cancel 7 10", agentExchange{"POST", "/7/runs/10/cancel", "", 200, `{"id":10,"task_id":7,"trigger":"manual","status":"cancelled","created_at":"2026-12-21T09:00:00Z","finished_at":"2026-12-21T09:00:01Z"}`}, "cancelled"},
		{"reset-session 7", agentExchange{"POST", "/7/session/reset", "", 200, completedTask}, "Session: 9"},
		{"runs 7", agentExchange{"GET", "/7/runs", "", 200, "[" + successfulRun + "]"}, "done\nok"},
		{"get-run 7 10", agentExchange{"GET", "/7/runs/10", "", 200, successfulRun}, "succeeded"},
		{"delete 7", agentExchange{"DELETE", "/7", "", 204, ""}, "Deleted task 7"},
	} {
		t.Run(tc.args, func(t *testing.T) {
			args := strings.Fields(tc.args)
			code, out, stderr := invokeTask(t, "text", args, tc.step)
			if code != 0 || !strings.Contains(out, tc.text) {
				t.Errorf("%d %s %s", code, out, stderr)
			}
			code, out, stderr = invokeTask(t, "json", args, tc.step)
			if code != 0 {
				t.Fatal(stderr)
			}
			want := tc.step.response
			if want == "" {
				want = `{"deleted":7}`
			}
			checkAgentJSON(t, out, want)
		})
	}
}

func TestAgentSchedule(t *testing.T) {
	const next = "2026-12-21T09:00:00Z"
	scheduled := strings.NewReplacer(`"scheduled_at":null`, `"scheduled_at":"`+next+`"`, `"completed"`, `"idle"`, `"repeat":false`, `"repeat":true,"cron_formula":"0 9 * * *"`).Replace(completedTask)
	code, out, stderr := invokeTask(t, "text", []string{"get", "7"}, agentExchange{"GET", "/7", "", 200, scheduled})
	if code != 0 || !strings.Contains(out, "Scheduled at: "+next) || !strings.Contains(out, "Cron: 0 9 * * *") {
		t.Errorf("%d %s %s", code, out, stderr)
	}
	// The management service owns cron range and step validation.
	code, out, stderr = invokeTask(t, "text", []string{"create", "--name", "X", "--instruction", "Y", "--repeat", "--cron-formula", "60 9 * * *"},
		agentExchange{"POST", "", `{"name":"X","instruction":"Y","repeat":true,"enabled":true,"cron_formula":"60 9 * * *"}`, 400, `{"code":"invalid_input","message":"Minute out of range"}`})
	if code != 1 || out != "" || !strings.Contains(stderr, "Minute out of range") {
		t.Errorf("%d %s %s", code, out, stderr)
	}
}

func TestAgentTaskErrors(t *testing.T) {
	for _, args := range []string{"get 0", "cancel 7 -1", "update 7", "list --enabled", "create --name X", "create --name X --instruction Y --started-at now", "create --name X --instruction Y --repeat", "create --name X --instruction Y --cron-formula bad"} {
		code, out, stderr := invokeTask(t, "text", strings.Fields(args))
		if code != 2 || out != "" || stderr == "" {
			t.Errorf("%s: %d %q %q", args, code, out, stderr)
		}
	}
	code, out, stderr := invokeTask(t, "json", []string{"run", "7"}, agentExchange{"POST", "/7/runs", "", 409, `{"code":"agent_busy","message":"Already running"}`})
	if code != 1 || out != "" || !json.Valid([]byte(stderr)) || !strings.Contains(stderr, "agent_busy") {
		t.Errorf("%d %q %q", code, out, stderr)
	}
	closed := httptest.NewServer(nil)
	closed.Close()
	code, out, stderr = invokeTask(t, "text", []string{"list", "--agent-url", closed.URL})
	if code != 1 || out != "" || !strings.Contains(stderr, "agent:") {
		t.Errorf("%d %q %q", code, out, stderr)
	}
}
