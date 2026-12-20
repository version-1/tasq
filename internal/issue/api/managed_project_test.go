package api

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/issue/store"
)

func TestManagedProjectLifecycle(t *testing.T) {
	server := newTestServer(t)
	handler := server.Handler()
	request := func(method, path, body string, want int) entity.Project {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, "/api/v1/projects"+path, strings.NewReader(body)))
		if rec.Code != want {
			t.Fatalf("%s %s %s: got %d want %d: %s", method, path, body, rec.Code, want, rec.Body)
		}
		var result struct {
			Data entity.Project `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Data
	}
	const registration = `{"key":"demo","name":"Demo","remote":"git@example.org:org/demo.git","base":"release/v1"}`
	p := request("POST", "", registration, 201)
	if p.Status != "pending" || p.Operation != "clone" || p.Base != "release/v1" || p.Remote != "git@example.org:org/demo.git" {
		t.Fatal(p)
	}
	path := "/" + stringID(p.ID)
	request("PATCH", path, `{"key":"changed"}`, 400)
	request("PATCH", path, `{"status":"ready"}`, 400)
	request("DELETE", path, "", 409)
	issue, err := server.store.CreateIssue(t.Context(), entity.CreateIssueInput{ProjectID: p.ID, Title: "Run", Status: entity.StatusReady})
	if err != nil {
		t.Fatal(err)
	}
	checkQueue := func() {
		t.Helper()
		q, err := server.store.Queue(t.Context(), store.IssueFilter{})
		if err != nil {
			t.Fatal(err)
		}
		if p.Status == "ready" {
			if len(q.Queued) != 1 || q.Queued[0].Issue.ID != issue.ID {
				t.Fatal(q)
			}
		} else if len(q.Queued) != 0 {
			t.Fatalf("%s dispatched: %+v", p.Status, q)
		}
	}
	checkQueue()
	action := func(name string, want entity.ProjectStatus) {
		t.Helper()
		body := fmt.Sprintf(`{"action":%q,"revision":%d}`, name, p.Revision)
		if name == "fail" {
			body = strings.TrimSuffix(body, "}") + `,"failureReason":"fetch failed https://user:secret@example.org/repo"}`
		}
		if want == "" {
			request("POST", path+"/operations", body, 409)
			return
		}
		prev := p
		p = request("POST", path+"/operations", body, 200)
		if p.Status != want || p.Revision != prev.Revision+1 || (name == "fail") != (p.FailureReason == "fetch failed [remote]") {
			t.Fatalf("%s: %+v", name, p)
		}
		request("POST", path+"/operations", body, 409)
		checkQueue()
	}
	action("complete", "")
	action("paused", "")
	action("claim", "cloning")
	action("claim", "")
	request("POST", path+"/operations", `{"action":"fail","revision":2}`, 409)
	action("fail", "failed")
	action("sync", "")
	action("retry", "pending")
	action("claim", "cloning")
	action("complete", "ready")
	action("retry", "")
	action("sync", "ready")
	action("claim", "ready")
	action("complete", "ready")
	action("purge", "")
	action("archive", "archived")
	if items, err := server.store.Projects(t.Context()); err != nil || len(items) != 0 {
		t.Fatal(items, err)
	}
	if items, err := server.store.ListProjects(t.Context(), true); err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	request("POST", "", registration, 400)
	request("POST", "", strings.Replace(registration, "demo", "other", 1), 201)
	action("restore", "pending")
	action("archive", "archived")
	action("purge", "archived")
	action("restore", "")
	action("claim", "deleting")
	action("fail", "archived")
	action("purge", "archived")
	action("claim", "deleting")
	request("POST", path+"/operations", fmt.Sprintf(`{"action":"complete","revision":%d}`, p.Revision-1), 409)
	request("POST", path+"/operations", fmt.Sprintf(`{"action":"complete","revision":%d}`, p.Revision), 200)
	request("GET", path, "", 404)
}

func TestRejectInvalidManagedRemote(t *testing.T) {
	for _, remote := range []string{"file:///tmp/repo", "ext::command", "https://token@example.org/repo", "ssh://user:secret@host/repo", "https://host/repo?token=x"} {
		if _, err := entity.NormalizeCreateProject(entity.CreateProjectInput{Key: "demo", Name: "demo", Remote: remote}); err == nil {
			t.Errorf("accepted %s", remote)
		}
	}
}
