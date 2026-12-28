package scheduler

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/version-1/tasq/internal/agent/store"
)

func TestRecurringRunOverlap(t *testing.T) {
	for _, first := range []string{"manual", "scheduled"} {
		t.Run(first+"First", func(t *testing.T) {
			// Leave a spare slot so the limit cannot mask a duplicate claim.
			a, b := setup(t, 2)
			ctx := t.Context()
			cron := "*/5 * * * *"
			task := create(t, a, 1, stamp, &cron)
			assertSchedule := func(want string) {
				t.Helper()
				current, err := b.db.Task(ctx, 1, task.ID)
				check(t, err)
				if current.ScheduledAt == nil {
					t.Fatalf("missing next occurrence, want %s", want)
				}
				if *current.ScheduledAt != want {
					t.Fatalf("next occurrence = %s, want %s", *current.ScheduledAt, want)
				}
			}

			const next = "2026-12-21T12:05:00Z"
			if first == "manual" {
				_, err := a.Manual(ctx, 1, task.ID)
				check(t, err)
				assertSchedule(stamp)
			} else {
				_, err := a.Tick(ctx)
				check(t, err)
				assertSchedule(next)
			}
			active, err := b.Claim(ctx)
			check(t, err)
			if active.Trigger != first || active.Status != "running" {
				t.Fatalf("unexpected claim: %+v", active)
			}

			wantRuns := 1
			if first == "manual" {
				_, err = b.Tick(ctx)
				check(t, err)
				wantRuns = 2
			} else if _, err := b.Manual(ctx, 1, task.ID); !errors.Is(err, store.ErrBusy) {
				t.Fatalf("manual run: got %v, want ErrBusy", err)
			}
			assertSchedule(next)
			again, err := a.Tick(ctx)
			check(t, err)
			if len(again) != 0 {
				t.Fatalf("repeat tick admitted %+v", again)
			}
			assertSchedule(next)
			if run, err := a.Claim(ctx); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("second claim: got %+v, %v, want no rows", run, err)
			}

			runs, err := b.db.Runs(ctx, 1, task.ID)
			check(t, err)
			if len(runs) != wantRuns {
				t.Fatalf("got %d runs, want %d: %+v", len(runs), wantRuns, runs)
			}
			running := runs[len(runs)-1]
			if running.ID != active.ID || running.Trigger != first || running.Status != "running" || running.StartedAt == nil {
				t.Fatalf("unexpected active run: %+v", running)
			}
			scheduled := runs[0]
			if scheduled.Trigger != "scheduled" || scheduled.ScheduledAt == nil || *scheduled.ScheduledAt != stamp {
				t.Fatalf("unexpected scheduled occurrence: %+v", scheduled)
			}
			if first == "manual" && (scheduled.Status != "skipped" || scheduled.StartedAt != nil || scheduled.Reason == nil || *scheduled.Reason != "busy") {
				t.Fatalf("expected unstarted busy skip: %+v", scheduled)
			}
		})
	}
}
