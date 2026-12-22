package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/issue/domain/entity"
	"github.com/version-1/tasq/internal/migration"
)

func TestCommentDetailsMigration(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "issues.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}
	if _, err := migration.NewManager(db, issueTrackerMigrationsBefore(t, "20261221000003"), "issue-tracker").Apply(ctx); err != nil {
		t.Fatalf("apply old migrations: %v", err)
	}
	store := &Store{db: db}
	project, err := store.CreateProject(ctx, entity.CreateProjectInput{Key: "legacy", Name: "Legacy", Location: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	issue, err := store.CreateIssue(ctx, entity.CreateIssueInput{ProjectID: project.ID, Title: "Existing issue"})
	if err != nil {
		t.Fatal(err)
	}

	bodies := []string{"first\n\nlog\n", "second"}
	for i, body := range bodies {
		if _, err := db.ExecContext(ctx, `INSERT INTO comments(id,issue_id,author,type,body,created_at) VALUES(?,?,'codex','general',?,?)`, 10+i, issue.ID, body, nowString()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := migration.NewManager(db, migrations.Files, "issue-tracker").Apply(ctx); err != nil {
		t.Fatal(err)
	}
	items, err := store.CommentsByIssueID(ctx, issue.ID, 0, 50)
	if err != nil || len(items) != len(bodies) {
		t.Fatalf("comments = %+v, err = %v", items, err)
	}
	for i, item := range items {
		if item.ID != int64(10+i) || item.Body != bodies[i] || item.Details != "" {
			t.Fatalf("comment %d = %+v", i, item)
		}
	}
}
