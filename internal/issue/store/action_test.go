package store

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

func TestFailureReportTransaction(t *testing.T) {
	ctx := t.Context()
	s, err := OpenMigrated(ctx, filepath.Join(t.TempDir(), "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	p := createTestProject(t, s, "FAIL")
	i := createStoreIssue(t, s, p.ID, "work", entity.StatusInProgress, entity.PriorityNormal)
	report := entity.FailureReport{OperationID: "first", Reason: "timeout"}
	apply := func() (entity.Issue, error) { return s.ApplyAction(ctx, i.ID, entity.ReportFailure, report) }
	if _, err := s.db.Exec(`CREATE TRIGGER reject_comment BEFORE INSERT ON comments BEGIN SELECT RAISE(ABORT,'test'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := apply(); err == nil {
		t.Fatal("expected rollback")
	}
	got, err := s.Issue(ctx, i.ID)
	if err != nil || got.Status != entity.StatusInProgress {
		t.Fatalf("rollback: %+v %v", got, err)
	}
	if _, err := s.db.Exec("DROP TRIGGER reject_comment"); err != nil {
		t.Fatal(err)
	}
	enabled := true
	if _, err := s.UpdateIssue(ctx, i.ID, entity.UpdateIssueInput{AutoOK: &enabled}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		got, err = apply()
		if err != nil || got.Status != entity.StatusReady || !got.AutoOKPending || got.AutoOKGeneration != 2 {
			t.Fatalf("Auto OK: %+v %v", got, err)
		}
	}
	comments, err := s.CommentsByIssueID(ctx, i.ID, 0, 10)
	if err != nil || len(comments) != 1 || comments[0].Type != entity.CommentBlocker || comments[0].Body != "The task failed." || !strings.Contains(comments[0].Details, "Operation first failed.\n\nError: timeout") {
		t.Fatalf("comments=%v err=%v", comments, err)
	}
}

func TestMergeFailureDisablesAutoOK(t *testing.T) {
	ctx := t.Context()
	s, err := OpenMigrated(ctx, filepath.Join(t.TempDir(), "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	p := createTestProject(t, s, "MERGE")
	i := createStoreIssue(t, s, p.ID, "merge", entity.StatusReview, entity.PriorityNormal)
	enabled := true
	if _, err := s.UpdateIssue(ctx, i.ID, entity.UpdateIssueInput{AutoOK: &enabled}); err != nil {
		t.Fatal(err)
	}
	report := entity.FailureReport{OperationID: "work", Reason: "timeout"}
	got, err := s.ApplyAction(ctx, i.ID, entity.ReportFailure, report)
	if err != nil || got.Status != entity.StatusReview {
		t.Fatalf("ordinary: %+v %v", got, err)
	}
	report.OperationID = "merge"
	report.MergeURL = "https://github.com/org/repo/pull/1"
	got, err = s.ApplyAction(ctx, i.ID, entity.ReportFailure, report)
	if err != nil || got.Status != entity.StatusBlocked || got.AutoOK {
		t.Fatalf("merge: %+v %v", got, err)
	}
}
