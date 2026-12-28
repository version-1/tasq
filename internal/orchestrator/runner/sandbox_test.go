package runner

import (
	"bytes"
	"database/sql"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/orchestrator/repository"
	_ "modernc.org/sqlite"
)

var testSandbox = flag.Bool("codex-sandbox", false, "run local Codex sandbox test")

// Run on a sandbox-capable host without contacting a model or a remote.
func TestManagedSandbox(t *testing.T) {
	if !*testSandbox {
		t.Skip("requires local Codex app-server and OS sandbox")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", filepath.Join(dir, "codex"))
	if err := os.Mkdir(os.Getenv("CODEX_HOME"), 0700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		c := exec.Command("git", args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	git("init", "-b", "main", "src")
	git("-C", "src", "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "--allow-empty", "-m", "initial")
	git("clone", "--bare", "src", "repo.git")
	for _, id := range []string{"1", "2"} {
		git("-C", "repo.git", "worktree", "add", "-b", "task/"+id, "../worktrees/issue-"+id)
	}
	w := filepath.Join(dir, "worktrees/issue-1")
	sibling := filepath.Join(dir, "worktrees/issue-2/file")
	if err := os.WriteFile(sibling, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	paths := []string{sibling}
	for _, name := range []string{"tracker.db", "runs.db"} {
		path := filepath.Join(dir, name)
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("CREATE TABLE probe (id INTEGER)"); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	before := map[string][]byte{}
	for _, path := range paths {
		before[path], err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	roots, err := repository.WritableRoots(ctx, w)
	if err != nil {
		t.Fatal(err)
	}
	task := Task{Command: "codex app-server", ReadTimeout: 15 * time.Second, WritableRoots: roots}
	task.Workspace.Path = w
	s, err := startSession(ctx, task)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	if err := s.request(ctx, task.ReadTimeout, "initialize", map[string]any{"clientInfo": map[string]string{"name": "tasq-test", "version": "1"}}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.notify("initialized", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.createOrResumeThread(ctx, task); err != nil {
		t.Fatal(err)
	}
	command := []string{"/bin/sh", "-ec", `touch "$TMPDIR/check" "$GOTMPDIR/check" "$GOCACHE/check"
test "$(go env GOTMPDIR)" = "$GOTMPDIR"
test "$(go env GOCACHE)" = "$GOCACHE"
echo yes > ok
git add ok
git -c user.name=test -c user.email=test@example.test commit -m probe
for f in "$@"; do if echo forbidden >> "$f"; then exit 99; fi; done`, "sh"}
	var result struct {
		ExitCode       int
		Stdout, Stderr string
	}
	if err := s.request(ctx, task.ReadTimeout, "command/exec", map[string]any{"env": map[string]string{"PATH": os.Getenv("PATH")}, "cwd": w, "command": append(command, paths...), "sandboxPolicy": s.policy}, &result); err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v", result)
	if result.ExitCode != 0 || !strings.Contains(result.Stdout, "probe") {
		t.Fail()
	}
	for _, sub := range []string{"tmp", "go-tmp", "go-build"} {
		if _, err := os.Stat(filepath.Join(task.Workspace.ManagedCache(), sub, "check")); err != nil {
			t.Error(err)
		}
	}
	for path, original := range before {
		if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, original) || !strings.Contains(result.Stderr, path) {
			t.Errorf("write denial not verified for %s", path)
		}
	}
}

func TestManagedThreadAndTurn(t *testing.T) {
	for _, resume := range []string{"", "previous"} {
		for _, network := range []string{"true", "false"} {
			dir := filepath.Join(cacheTestRoot(t), "worktrees", "issue-1")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			script := `read -r thread
echo "$thread" > thread.json
echo '{"id":1,"result":{"thread":{"id":"current"},"sandbox":{"type":"workspaceWrite","networkAccess":` + network + `,"writableRoots":["/unrelated"]}}}'
read -r turn
echo "$turn" > turn.json
echo '{"id":2,"result":{"turn":{"id":"turn"}}}'
cat >/dev/null`
			task := Task{Model: "configured", ReasoningEffort: "high", Command: script, ResumeThreadID: resume, ReadTimeout: 5 * time.Second, WritableRoots: []string{"/managed/objects"}}
			task.Workspace.Path = dir
			if err := os.Mkdir(task.Workspace.ManagedCache(), 0700); err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			s, err := startSession(ctx, task)
			if err != nil {
				t.Fatal(err)
			}
			defer s.close()
			id, err := s.createOrResumeThread(ctx, task)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.startTurn(ctx, task, id, "ok"); err != nil {
				t.Fatal(err)
			}
			thread, err := os.ReadFile(filepath.Join(dir, "thread.json"))
			if err != nil || !bytes.Contains(thread, []byte(`"sandbox":"workspace-write"`)) || !bytes.Contains(thread, []byte(`"model":"configured"`)) || !bytes.Contains(thread, []byte(`"model_reasoning_effort":"high"`)) {
				t.Fatal(string(thread), err)
			}
			turn, err := os.ReadFile(filepath.Join(dir, "turn.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, field := range []string{`"sandboxPolicy":`, `"networkAccess":` + network, `"writableRoots":["/managed/objects"]`, `"excludeSlashTmp":true`, `"excludeTmpdirEnvVar":true`} {
				if !bytes.Contains(turn, []byte(field)) {
					t.Fatal(string(turn))
				}
			}
		}
	}
}
