package api

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

func TestIssueActionGuards(t *testing.T) {
	s := newTestServer(t)
	issue := createIssue(t, s, "guard", entity.StatusDone)
	for _, tc := range []struct {
		action, body string
		code         int
	}{
		{"start", "", 409}, {"approve", "", 409}, {"unknown", "", 400}, {"reopen", "{}", 400},
		{"report-failure", `{"reason":"failed"}`, 400}, {"report-failure", `{"operation_id":"x","reason":"  "}`, 400},
		{"report-failure", `{"operation_id":"x","reason":"failed","status":"blocked"}`, 400},
	} {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", fmt.Sprintf("/api/v1/issues/%d/actions/%s", issue.ID, tc.action), strings.NewReader(tc.body)))
		if rec.Code != tc.code {
			t.Fatalf("%s: %d %s", tc.action, rec.Code, rec.Body)
		}
	}
}

func TestLateFailureIsConsumedEvenWhenIgnored(t *testing.T) {
	s := newTestServer(t)
	issue := createIssue(t, s, "late", entity.StatusDone)
	ctx := t.Context()
	send := func() {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/issues/%d/actions/report-failure", issue.ID), strings.NewReader(`{"operation_id":"old","reason":"timeout"}`))
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("failure report: %s", rec.Body)
		}
	}
	send()
	if _, err := s.store.ApplyAction(ctx, issue.ID, entity.Reopen, entity.FailureReport{}); err != nil {
		t.Fatal(err)
	}
	send()
	got, err := s.store.Issue(ctx, issue.ID)
	if err != nil || got.Status != entity.StatusReady {
		t.Fatalf("issue=%+v err=%v", got, err)
	}
	comments, err := s.store.CommentsByIssueID(ctx, issue.ID, 0, 10)
	if err != nil || len(comments) != 0 {
		t.Fatalf("comments=%v err=%v", comments, err)
	}
}
