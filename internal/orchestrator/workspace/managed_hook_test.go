package workspace

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRemovalHookSandbox(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "issue-1")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" {
		if err := RunRemovalHook(t.Context(), "true", path, 5*time.Second); err != nil {
			t.Skipf("bubblewrap unavailable: %v", err)
		}
	}
	t.Setenv("TASQ_TEST_SECRET", "sensitive")
	if err := RunRemovalHook(t.Context(), `test -z "$TASQ_TEST_SECRET" && touch local && ! touch ../other`, path, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(path, "local")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "other")); !os.IsNotExist(err) {
		t.Fatalf("outside write: %v", err)
	}
	cache := filepath.Join(root, "cache")
	if err := os.Mkdir(cache, 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"sibling", "tracker.db", "runs.db"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	script := `touch ../cache/local || exit 1
 for f in ../sibling ../tracker.db ../runs.db; do
   if echo forbidden > "$f"; then exit 1; fi
 done
 exit 0`
	if err := RunManagedHook(t.Context(), script, path, 5*time.Second, []string{cache}); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"sibling", "tracker.db", "runs.db"} {
		if data, err := os.ReadFile(filepath.Join(root, file)); err != nil || string(data) != "original" {
			t.Fatal(file, string(data), err)
		}
	}
	if err := RunRemovalHook(t.Context(), "sleep 5", path, 100*time.Millisecond); err != ErrHookTimeout {
		t.Fatalf("timeout: %v", err)
	}
}
