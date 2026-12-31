package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cacheTestRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func cacheTask(t *testing.T, root, issue string) Task {
	t.Helper()
	task := Task{Command: `sh -ec 'printf "%s\n" "$TMPDIR" "$GOTMPDIR" "$GOCACHE" "$GOENV_DISABLE_GOCACHE" "$GOMODCACHE" > env
touch "$TMPDIR/probe" "$GOTMPDIR/probe" "$GOCACHE/probe"
echo "{}"
cat >/dev/null'`}
	task.Workspace.Path = filepath.Join(root, "worktrees", issue)
	task.WritableRoots = []string{task.Workspace.ManagedCache()}
	for _, dir := range []string{task.Workspace.Path, task.Workspace.ManagedCache()} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	return task
}

func TestIssueEnvironment(t *testing.T) {
	root := cacheTestRoot(t)
	keys := []string{"TMPDIR", "GOTMPDIR", "GOCACHE", "GOENV_DISABLE_GOCACHE", "GOMODCACHE"}
	parent := []string{root, root, root, "0", filepath.Join(root, "modules")}
	for i, k := range keys {
		t.Setenv(k, parent[i])
	}
	t.Run("sessions", func(t *testing.T) {
		for _, name := range []string{"start", "resume", "unmanaged"} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				task := cacheTask(t, root, name)
				cache := task.Workspace.ManagedCache()
				want := []string{filepath.Join(cache, "tmp"), filepath.Join(cache, "go-tmp"), filepath.Join(cache, "go-build"), "1", parent[4]}
				if name == "resume" {
					task.ResumeThreadID = "previous"
				}
				if name == "unmanaged" {
					task.WritableRoots = nil
					want = parent
				}
				s, err := startSession(t.Context(), task)
				if err != nil {
					t.Fatal(err)
				}
				defer s.close()
				if _, ok := <-s.messages; !ok {
					t.Fatal("child failed")
				}
				b, err := os.ReadFile(filepath.Join(task.Workspace.Path, "env"))
				if err != nil || string(b) != strings.Join(want, "\n")+"\n" {
					t.Fatalf("env %q, want %q: %v", b, want, err)
				}
				for _, dir := range want[:3] {
					if _, err := os.Stat(filepath.Join(dir, "probe")); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	})
	for i, k := range keys {
		if os.Getenv(k) != parent[i] {
			t.Errorf("parent %s changed", k)
		}
	}
}

func TestIssueCacheFailure(t *testing.T) {
	task := cacheTask(t, cacheTestRoot(t), "issue-1")
	path := filepath.Join(task.Workspace.ManagedCache(), "go-build")
	if err := os.Symlink(cacheTestRoot(t), path); err != nil {
		t.Fatal(err)
	}
	s, err := startSession(t.Context(), task)
	if err == nil {
		s.close()
		t.Fatal("started with redirected cache")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatal(err)
	}
}
