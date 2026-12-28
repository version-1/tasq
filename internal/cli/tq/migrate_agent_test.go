package tq

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	tqconfig "github.com/version-1/tasq/internal/config"
)

func TestAgentMigrationIsolation(t *testing.T) {
	home := t.TempDir()
	t.Setenv(tqconfig.EnvHome, home)
	migrate := func(args ...string) string {
		t.Helper()
		out, stderr, code := runCLI(t, append([]string{"migrate"}, args...))
		if code != 0 {
			t.Fatalf("%v: %s", args, stderr)
		}
		return out
	}
	if !strings.Contains(migrate("agent", "status"), "pending") {
		t.Fatal("missing pending migration")
	}
	migrate("agent")
	paths := []string{tqconfig.IssueTrackerDBPath(home), tqconfig.OrchestratorDBPath(home)}
	for _, p := range paths {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("unexpected database %s: %v", p, err)
		}
	}
	migrate()
	migrate("orchestrator")
	snapshots := map[string]string{}
	for _, p := range paths {
		db, err := sql.Open("sqlite", p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec("CREATE TABLE sentinel(value TEXT); INSERT INTO sentinel VALUES ('keep')"); err != nil {
			t.Fatal(err)
		}
		if err = db.Close(); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		snapshots[p] = string(data)
	}
	migrate("agent")
	migrate("agent", "down")
	if !strings.Contains(migrate("agent", "status"), "pending") {
		t.Fatal("rollback failed")
	}
	migrate("agent")
	for p, before := range snapshots {
		data, err := os.ReadFile(p)
		if err != nil || string(data) != before {
			t.Fatalf("changed %s: %v", p, err)
		}
	}
}
