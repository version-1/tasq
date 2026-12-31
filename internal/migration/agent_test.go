package migration

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/version-1/tasq/db/migrations"
)

func TestAgentMigrationFailure(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "agent.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE sessions(id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	m := NewManager(db, migrations.Files, "agent")
	ctx := t.Context()
	if _, err = m.Apply(ctx); err == nil {
		t.Fatal("expected conflicting table")
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name IN ('tasks','agents','runs')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial schema: %d %v", n, err)
	}
	if _, err = db.Exec("DROP TABLE sessions"); err != nil {
		t.Fatal(err)
	}
	if applied, err := m.Apply(ctx); err != nil || len(applied) == 0 {
		t.Fatalf("retry: %v %v", applied, err)
	}
	if applied, err := m.Apply(ctx); err != nil || len(applied) != 0 {
		t.Fatalf("reapply: %v %v", applied, err)
	}
}
