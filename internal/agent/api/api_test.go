package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/agent/scheduler"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/agent/task"
	"github.com/version-1/tasq/internal/migration"
)

const (
	stamp  = "2026-12-20T09:00:00Z"
	create = `{"name":"Report","instruction":"Summarize issues","repeat":false}`
	edit   = `{"name":"Report","instruction":"next\nline","repeat":false,"enabled":true,"started_at":"2026-12-20T09:00:00Z"}`
)

type fixture struct {
	t       *testing.T
	db      *store.Store
	queue   *scheduler.Scheduler
	handler http.Handler
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) *fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.db")
	db, err := sql.Open("sqlite", path)
	check(t, err)
	_, err = migration.NewManager(db, migrations.Files, "agent").Apply(t.Context())
	check(t, err)
	check(t, db.Close())
	st, err := store.Open(t.Context(), path)
	check(t, err)
	t.Cleanup(func() { st.Close() })
	instant, err := time.Parse(time.RFC3339, stamp)
	check(t, err)
	now := func() time.Time { return instant }
	projects := func(_ context.Context, id int64) error {
		if id > 2 {
			return sql.ErrNoRows
		}
		return nil
	}
	cancel := func(ctx context.Context, p, id, r int64) (store.Run, error) {
		return st.Finish(ctx, p, id, r, "cancelled", stamp, nil, nil)
	}
	queue := scheduler.New(st, now, time.UTC, 1)
	return &fixture{t, st, queue, New(projects, task.New(st, now, time.UTC), st, queue, cancel)}
}

type object = map[string]any

func (f *fixture) request(method, path, body string, status int) any {
	f.t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/api/v1/projects/"+path, strings.NewReader(body))
	f.handler.ServeHTTP(rec, req)
	if rec.Code != status {
		f.t.Fatalf("%s %s got %d %s, want %d", method, path, rec.Code, rec.Body, status)
	}
	if status == 204 {
		if rec.Body.Len() != 0 {
			f.t.Fatal("unexpected deletion body")
		}
		return nil
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		f.t.Fatal(rec.Header())
	}
	var result any
	check(f.t, json.Unmarshal(rec.Body.Bytes(), &result))
	return result
}

func (f *fixture) call(method, suffix, body string, status int) any {
	f.t.Helper()
	return f.request(method, "1/tasks"+suffix, body, status)
}

func equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func (f *fixture) conflict(method, path, code string) {
	f.t.Helper()
	result := f.call(method, path, "", 409).(object)
	equal(f.t, result["code"], code)
}

// Compare entire JSON objects, substituting only SQLite-assigned identities.
func TestOpenAPIExamples(t *testing.T) {
	data, err := os.ReadFile("../../../docs/openapi/agent.yml")
	check(t, err)
	// Only decode object examples, since the list examples are arrays.
	var doc struct {
		Components struct{ Schemas map[string]yaml.Node }
	}
	check(t, yaml.Unmarshal(data, &doc))
	examples := func(name string) []object {
		var schema struct{ Examples []object }
		node := doc.Components.Schemas[name]
		check(t, node.Decode(&schema))
		return schema.Examples
	}
	f := setup(t)
	equal(t, f.call("GET", "", "", 200), []any{})
	taskExample := examples("Task")[0]
	for _, key := range []string{"id", "agent_id", "project_id"} {
		taskExample[key] = float64(1)
	}
	taskExample["session"].(object)["id"] = float64(1)
	equal(t, f.call("POST", "", create, 201), taskExample)
	equal(t, f.call("GET", "/1", "", 200), taskExample)
	equal(t, f.call("GET", "", "", 200), []any{taskExample})
	equal(t, f.call("GET", "/1/runs", "", 200), []any{})
	runs := examples("Run")
	for _, r := range runs {
		r["id"] = float64(1)
		r["task_id"] = float64(1)
	}
	equal(t, f.call("POST", "/1/runs", "", 202), runs[0])
	_, err = f.db.Claim(t.Context(), 1, 1, 1, "2026-12-20T09:00:01Z")
	check(t, err)
	equal(t, f.call("GET", "/1/runs/1", "", 200), runs[1])
	check(t, f.db.BindThread(t.Context(), 1, 1, nil, "thread-1"))
	f.call("PUT", "/1", edit, 200)
	_, err = f.db.Finish(t.Context(), 1, 1, 1, "succeeded", "2026-12-20T09:00:02Z", new("Two issues open."), nil)
	check(t, err)
	reset := f.call("POST", "/1/session/reset", "", 200).(object)
	equal(t, reset["session"], taskExample["session"])
	equal(t, f.call("GET", "/1/runs/1", "", 200), runs[2])
	second := f.call("POST", "/1/runs", "", 202)
	equal(t, f.call("GET", "/1/runs", "", 200), []any{second, runs[2]})
	f.call("DELETE", "/1", "", 204)
	f.call("GET", "/1/runs", "", 404)
	f.call("GET", "/1/runs/1", "", 404)
}

func TestActiveOperations(t *testing.T) {
	for _, state := range []string{"queued", "running"} {
		t.Run(state, func(t *testing.T) {
			f := setup(t)
			f.call("POST", "", create, 201)
			f.call("POST", "/1/runs", "", 202)
			if state == "running" {
				_, err := f.queue.Claim(t.Context())
				check(t, err)
				f.conflict("DELETE", "/1", "agent_running")
				f.conflict("POST", "/1/session/reset", "agent_running")
			} else {
				f.call("POST", "/1/session/reset", "", 200)
			}
			f.conflict("POST", "/1/runs", "agent_busy")
			updated := f.call("PUT", "/1", edit, 200).(object)
			equal(t, updated["state"], state)
			equal(t, updated["active_run_id"], float64(1))
			if state == "queued" {
				r, err := f.queue.Claim(t.Context())
				check(t, err)
				equal(t, *r.Instruction, "next\nline")
			} else {
				disabled := strings.Replace(edit, "true", "false", 1)
				equal(t, f.call("PUT", "/1", disabled, 200).(object)["state"], "running")
			}
			r := f.call("POST", "/1/runs/1/cancel", "", 200).(object)
			equal(t, r["status"], "cancelled")
			equal(t, r["instruction"], map[string]string{"running": "Summarize issues", "queued": "next\nline"}[state])
			f.conflict("POST", "/1/runs/1/cancel", "run_finished")
		})
	}
}

func TestQueuedCancellationAndDisable(t *testing.T) {
	f := setup(t)
	f.call("POST", "", create, 201)
	f.call("POST", "/1/runs", "", 202)
	r := f.call("POST", "/1/runs/1/cancel", "", 200).(object)
	equal(t, r["status"], "cancelled")
	for _, key := range []string{"instruction", "started_at", "final_answer"} {
		if _, ok := r[key]; ok {
			t.Fatal(key)
		}
	}
	f.call("POST", "/1/runs", "", 202)
	disabled := strings.Replace(edit, "true", "false", 1)
	equal(t, f.call("PUT", "/1", disabled, 200).(object)["state"], "idle")
	equal(t, f.call("GET", "/1/runs/2", "", 200).(object)["status"], "cancelled")
	f.conflict("POST", "/1/runs", "task_disabled")
}

func TestRecurringSchedule(t *testing.T) {
	f := setup(t)
	const daily = `{"name":"Daily","instruction":"Summarize issues","repeat":true,"cron_formula":"0 9 * * *","started_at":"2026-12-20T14:30:00Z"}`
	f.call("POST", "", strings.Replace(daily, "0 9", "60 9", 1), 400)
	result := f.call("POST", "", daily, 201).(object)
	equal(t, result["scheduled_at"], "2026-12-21T09:00:00Z")
	equal(t, result["cron_formula"], "0 9 * * *")
}

func TestCompletionWinsCancellation(t *testing.T) {
	f := setup(t)
	f.call("POST", "", create, 201)
	f.call("POST", "/1/runs", "", 202)
	_, err := f.queue.Claim(t.Context())
	check(t, err)
	f.handler = New(func(context.Context, int64) error { return nil },
		task.New(f.db, time.Now, time.UTC), f.db, f.queue,
		func(ctx context.Context, p, id, r int64) (store.Run, error) {
			_, err := f.db.Finish(ctx, p, id, r, "succeeded", stamp, new(""), nil)
			check(t, err)
			return f.db.Finish(ctx, p, id, r, "cancelled", stamp, nil, nil)
		})
	f.conflict("POST", "/1/runs/1/cancel", "run_finished")
	result := f.call("GET", "/1/runs/1", "", 200).(object)
	equal(t, result["status"], "succeeded")
	equal(t, result["final_answer"], "")
}

func TestScope(t *testing.T) {
	f := setup(t)
	f.call("POST", "", create, 201)
	f.call("POST", "", create, 201)
	original := f.call("POST", "/1/runs", "", 202)
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "3/tasks", ""}, {"POST", "3/tasks", create},
		{"GET", "2/tasks/1", ""}, {"PUT", "2/tasks/1", edit}, {"DELETE", "2/tasks/1", ""},
		{"POST", "2/tasks/1/session/reset", ""}, {"POST", "2/tasks/1/runs", ""},
		{"GET", "2/tasks/1/runs", ""}, {"GET", "2/tasks/1/runs/1", ""},
		{"POST", "2/tasks/1/runs/1/cancel", ""}, {"GET", "1/tasks/2/runs/1", ""},
		{"POST", "1/tasks/2/runs/1/cancel", ""}, {"GET", "1/tasks/99/runs", ""},
	} {
		equal(t, f.request(tc.method, tc.path, tc.body, 404).(object)["code"], "not_found")
	}
	equal(t, f.call("GET", "/1/runs/1", "", 200), original)
	equal(t, f.request("GET", "2/tasks", "", 200), []any{})
}

func TestInvalidInput(t *testing.T) {
	f := setup(t)
	for _, body := range []string{"", "null", "[]", create + "{}", `{"name":"x","instruction":"y"}`,
		strings.Replace(create, "false", "true", 1), strings.Replace(create, "Report", " ", 1),
		strings.Replace(create, "name", "Name", 1), strings.Replace(create, "false", "0", 1),
	} {
		equal(t, f.call("POST", "", body, 400).(object)["code"], "invalid_input")
	}
	for _, extra := range []string{`"enabled":null`, `"started_at":"now"`, `"cron_formula":null`, `"repeat":false`, `"project_id":2`, `"scheduled_at":null`, `"cron_formula":"* * * * *"`} {
		f.call("POST", "", strings.TrimSuffix(create, "}")+","+extra+"}", 400)
	}
	for _, path := range []string{"0/tasks", "1/tasks/-1", "1/tasks/1/runs/abc", "1/tasks/9223372036854775808"} {
		f.request("GET", path, "", 400)
	}
	equal(t, f.call("GET", "", "", 200), []any{})
	f.call("POST", "", create, 201)
	f.call("PUT", "/1", create, 400)
	f.call("POST", "/1/runs", "{}", 400)
	equal(t, f.call("GET", "/1/runs", "", 200), []any{})
}
