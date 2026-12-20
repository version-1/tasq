package tq

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/version-1/tasq/internal/issue/api"
	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/issue/store"
)

func TestProjectMigrate(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.OpenMigrated(ctx, filepath.Join(t.TempDir(), "test.db"))
	check(err)
	defer db.Close()
	server := httptest.NewServer(api.NewServer(db).Handler())
	defer server.Close()
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	git("init")
	git("commit", "--allow-empty", "-m", "local")
	worktree := filepath.Join(t.TempDir(), "other checkout")
	git("worktree", "add", "--detach", worktree)
	local := filepath.Join(worktree, "local.txt")
	check(os.WriteFile(local, []byte("local"), 0600))
	check(os.Mkdir(filepath.Join(dir, "WORKFLOW.md"), 0700))
	p, err := db.CreateProject(ctx, entity.CreateProjectInput{Key: "OLD", Name: "Old", Location: dir})
	check(err)
	issue, err := db.CreateIssue(ctx, entity.CreateIssueInput{Title: "keep", ProjectID: p.ID})
	check(err)
	comment, err := db.CreateComment(ctx, entity.CreateCommentInput{IssueID: issue.ID, Author: "a", Body: "history", Type: "progress"})
	check(err)
	workflow, err := db.UpsertProjectWorkflow(ctx, entity.UpsertProjectWorkflowInput{
		ProjectID: p.ID, Checksum: strings.Repeat("a", 64), Body: "stored prompt",
		FrontmatterJSON: `{"codex":{"model":"old","command":"private-command-value","read_timeout_ms":-1},"hooks":{"timeout_ms":100,"before_run":"echo hi"},"agent":{"max_concurrent_agents":3}}`})
	check(err)
	_, err = db.Settings(ctx, p.ID, entity.Settings{"model": []byte(`"current"`)})
	check(err)
	project := func() entity.Project { v, err := db.Project(ctx, p.ID); check(err); return v }
	settings := func() entity.Settings { v, err := db.Settings(ctx, p.ID, nil); check(err); return v.Overrides }
	run := func(wantSuccess bool, args ...string) string {
		t.Helper()
		out, stderr, code := runCLI(t, append([]string{"--api-url", server.URL, "project", "migrate"}, args...))
		if (code == 0) != wantSuccess {
			t.Fatalf("code=%d %s %s", code, out, stderr)
		}
		return out + stderr
	}
	before := project()
	run(false, "--dry-run")
	if project() != before {
		t.Fatal("dry run changed project")
	}
	run(false)
	if failed := project(); failed.Status != entity.ProjectFailed || failed.Location != dir || len(settings()) != 1 {
		t.Fatalf("failed migration: %+v", failed)
	}
	const remote = "https://example.com/team/test.git"
	git("remote", "add", "origin", remote)
	t.Setenv("GIT_DIR", t.TempDir())
	before = project()
	out := run(true, "--dry-run", "--project", "OLD")
	for _, expected := range []string{remote, "uncommitted", "unpushed", "codex.command", "codex.read_timeout_ms", "codex.model", "body -> prompt", "hooks.timeout_ms -> hook_timeout_ms"} {
		if !strings.Contains(out, expected) {
			t.Errorf("missing %q in %s", expected, out)
		}
	}
	if project() != before || len(settings()) != 1 || strings.Contains(out, "private-command-value") {
		t.Fatal(out)
	}
	run(true)
	after := project()
	if after.Remote != remote || after.Location != "" || after.Status != entity.ProjectPending || after.Operation != entity.OpClone || after.FailureReason != "" {
		t.Fatal(after)
	}
	got := settings()
	if string(got["prompt"]) != `"stored prompt"` || string(got["model"]) != `"current"` || string(got["max_concurrent_agents"]) != "3" || string(got["before_run"]) != `"echo hi"` || string(got["hook_timeout_ms"]) != "100" || len(got) != 5 {
		t.Fatal(got)
	}
	run(true)
	projects, err := db.Projects(ctx)
	check(err)
	if len(projects) != 1 || project() != after {
		t.Fatal(projects)
	}
	saved, err := db.ProjectWorkflow(ctx, p.ID)
	check(err)
	kept, err := db.Issue(ctx, issue.ID)
	check(err)
	comments, err := db.CommentsByIssueID(ctx, issue.ID, 0, 10)
	check(err)
	if !reflect.DeepEqual(saved, workflow) || kept.ProjectID != p.ID || len(comments) != 1 || comments[0].ID != comment.ID || comments[0].Body != comment.Body {
		t.Fatal("lost project data")
	}
	data, err := os.ReadFile(local)
	check(err)
	if string(data) != "local" {
		t.Fatal("worktree changed")
	}
}
