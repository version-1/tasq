package tools

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/version-1/tasq/internal/issue/api"
	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/issue/store"
)

var tqdevDir = flag.String("tqdev-dir", "", "absolute directory containing tqdev for loopback tests")

// Opt in because a development CLI and a loopback listener are required.
func TestTwoProjects(t *testing.T) {
	dir := *tqdevDir
	if dir == "" {
		t.Skip("set -tqdev-dir to the directory containing tqdev")
	}
	ctx := t.Context()
	home := t.TempDir()
	db, err := store.OpenMigrated(ctx, filepath.Join(home, "tracker.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	seed := func(key string) entity.Issue {
		p, err := db.CreateProject(ctx, entity.CreateProjectInput{Key: key, Name: key, Location: filepath.Join(home, key)})
		if err != nil {
			t.Fatal(err)
		}
		issue, err := db.CreateIssue(ctx, entity.CreateIssueInput{ProjectID: p.ID, Title: key})
		if err != nil {
			t.Fatal(err)
		}
		return issue
	}
	own, other := seed("alpha"), seed("private-beta")
	handler := api.NewServerWithAttachmentStorage(db, store.NewAttachmentStorage(home)).Handler()
	var writes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writes.Add(1)
		}
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	e, err := New(own.ProjectID, dir, server.URL, true)
	if err != nil {
		t.Fatal(err)
	}
	run := func(input string) json.RawMessage {
		t.Helper()
		out, err := e.Execute(ctx, []byte(input))
		if err != nil || bytes.Contains(out, []byte("private-beta")) {
			t.Fatalf("%s: %s %v", input, out, err)
		}
		return out
	}
	run(`{"operation":"project.get"}`)
	run(`{"operation":"issue.list"}`)
	run(fmt.Sprintf(`{"operation":"issue.get","issueId":%d}`, own.ID))
	result := run(fmt.Sprintf(`{"operation":"issue.create","title":"--api-url=http://invalid","dependency_ids":[%d]}`, own.ID))
	var created entity.Issue
	if json.Unmarshal(result, &created) != nil || created.ProjectID != own.ProjectID || created.Title != "--api-url=http://invalid" || len(created.DependencyIDs) != 1 || created.DependencyIDs[0] != own.ID {
		t.Fatalf("created: %s", result)
	}
	run(fmt.Sprintf(`{"operation":"issue.update","issueId":%d,"title":"edited","dependency_ids":[]}`, created.ID))
	run(fmt.Sprintf(`{"operation":"comment.add","issueId":%d,"body":"hello"}`, created.ID))
	comments := run(fmt.Sprintf(`{"operation":"comment.list","issueId":%d}`, created.ID))
	if !bytes.Contains(comments, []byte("hello")) || writes.Load() != 3 {
		t.Fatalf("comments %s, writes %d", comments, writes.Load())
	}
	for _, input := range []string{
		fmt.Sprintf(`{"operation":"issue.get","issueId":%d}`, other.ID),
		fmt.Sprintf(`{"operation":"issue.update","issueId":%d,"title":"blocked"}`, other.ID),
		fmt.Sprintf(`{"operation":"comment.list","issueId":%d}`, other.ID),
		fmt.Sprintf(`{"operation":"comment.add","issueId":%d,"body":"blocked"}`, other.ID),
		fmt.Sprintf(`{"operation":"issue.create","title":"blocked","dependency_ids":[%d]}`, other.ID),
		fmt.Sprintf(`{"operation":"issue.update","issueId":%d,"dependency_ids":[%d]}`, own.ID, other.ID),
	} {
		if out, err := e.Execute(ctx, []byte(input)); err != ErrDenied || out != nil || writes.Load() != 3 {
			t.Fatalf("%s: %s %v, writes %d", input, out, err, writes.Load())
		}
	}
}
