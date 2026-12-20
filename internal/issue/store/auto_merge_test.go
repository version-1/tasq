package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

func TestAutoMergeQueue(t *testing.T) {
	ctx := context.Background()
	s, err := OpenMigrated(ctx, filepath.Join(t.TempDir(), "tracker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	p := createTestProject(t, s, "MERGE")
	i := createStoreIssue(t, s, p.ID, "merge", entity.StatusReview, entity.PriorityNormal)
	set := func(url string) error {
		_, err := s.UpdateIssue(ctx, i.ID, entity.UpdateIssueInput{AutoMergeURL: &url})
		return err
	}
	const url = "https://github.com/org/repo/pull/123"
	if set(url) == nil {
		t.Fatal("accepted missing artifact")
	}
	for _, target := range []string{"https://github.com.example/org/repo/pull/1", "https://github.com/org/repo/pull/1?x=bad", "https://github.com/org/../pull/2", url} {
		if _, err := s.UpsertArtifact(ctx, i.ID, entity.ArtifactTypePullRequest, entity.UpsertArtifactInput{DataValue: target}); err != nil {
			t.Fatal(err)
		}
		if err := set(target); (err == nil) != (target == url) {
			t.Fatalf("%s: %v", target, err)
		}
	}
	if set(url) == nil {
		t.Fatal("duplicate request")
	}
	normal, err := s.Queue(ctx, IssueFilter{})
	if err != nil || len(normal.Queued) != 0 {
		t.Fatalf("ordinary queue: %+v %v", normal, err)
	}
	q, err := s.Queue(ctx, IssueFilter{IncludeAutoMerge: true})
	if err != nil || len(q.Queued) != 1 || q.Queued[0].AutoMergeURL != url || q.Queued[0].Status != entity.StatusReview {
		t.Fatalf("%+v %v", q, err)
	}
	if err := set(""); err != nil {
		t.Fatal(err)
	}
	q, err = s.Queue(ctx, IssueFilter{IncludeAutoMerge: true})
	if err != nil || len(q.Queued) != 0 {
		t.Fatalf("%+v %v", q, err)
	}
}
