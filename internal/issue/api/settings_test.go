package api

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

func TestSettingsInheritance(t *testing.T) {
	home := filepath.Join(t.TempDir(), ".tasq-dev")
	t.Setenv("TQ_HOME", home)
	server := newTestServer(t)
	p, err := server.store.CreateProject(t.Context(), entity.CreateProjectInput{Key: "demo", Name: "Demo", Remote: "git@example.org:team/demo.git", Base: "release"})
	if err != nil {
		t.Fatal(err)
	}
	h := server.Handler()
	const global = "/api/v1/settings"
	project := "/api/v1/projects/" + stringID(p.ID) + "/settings"
	request := func(path, body string, status int) entity.SettingsView {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "PATCH"
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s got %d %s", path, body, w.Code, w.Body)
		}
		var response struct {
			Data entity.SettingsView `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response.Data
	}
	check := func(view entity.SettingsView, want string) {
		t.Helper()
		var expected entity.Settings
		if err := json.Unmarshal([]byte(want), &expected); err != nil {
			t.Fatal(err)
		}
		for k, v := range expected {
			if string(view.Effective[k]) != string(v) {
				t.Errorf("%s got %s want %s", k, view.Effective[k], v)
			}
		}
	}
	defaults := request(global, "", 200)
	check(defaults, `{"retention_days":7,"branch_template":"tasq/{project_slug}/issue-{issue_id}","base":"","max_concurrent_agents":10}`)
	if string(defaults.Effective["managed_root"]) != `"`+filepath.Join(home, "projects")+`"` {
		t.Fatal(defaults)
	}
	request(global, `{"model":"global","reasoning_effort":"medium","before_run":"prepare","after_create":"init","max_concurrent_agents":4,"base":"main","retention_days":0,"turn_timeout_ms":9000}`, 200)
	check(request(project, "", 200), `{"base":"release","model":"global","retention_days":0}`)
	request(project, `{"model":"local","before_run":"","prompt":"run","base":null,"read_timeout_ms":3000}`, 200)
	request(global, `{"model":"changed","after_create":"new"}`, 200)
	check(request(project, "", 200), `{"base":"main","model":"local","before_run":"","after_create":"new","prompt":"run","reasoning_effort":"medium","read_timeout_ms":3000,"turn_timeout_ms":9000,"max_concurrent_agents":4}`)
	for _, bad := range []string{`{"branch_template":"demo"}`, `{"managed_root":"relative"}`, `{"max_concurrent_agents":0}`, `{"base":".."}`, `{"retention_days":-1}`, `{"model":4}`, `{"unknown":null}`, `null`} {
		request(global, bad, 400)
	}
	for _, bad := range []string{`{"model":"lost","retention_days":1}`, `{"managed_root":null}`, `{"branch_template":"{issue_id}"}`} {
		request(project, bad, 400)
	}
	check(request(project, "", 200), `{"model":"local"}`)
	v := request(project, `{"model":null,"before_run":null,"base":"next"}`, 200)
	check(v, `{"model":"changed","before_run":"prepare","base":"next","prompt":"run"}`)
	if _, ok := v.Overrides["model"]; ok {
		t.Fatal("model override retained")
	}
	if item, err := server.store.Project(t.Context(), p.ID); err != nil || item.Base != "next" {
		t.Fatal(item, err)
	}
	request(global, `{"model":null,"retention_days":null}`, 200)
	check(request(project, "", 200), `{"model":"","retention_days":7}`)
	request(global, `{"stall_timeout_ms":-1}`, 200)
	check(request(project, `{"stall_timeout_ms":0}`, 200), `{"stall_timeout_ms":0}`)
	check(request(project, `{"stall_timeout_ms":null}`, 200), `{"stall_timeout_ms":-1}`)
	request("/api/v1/projects/999/settings", "", 404)
}
