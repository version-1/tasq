package schedule

import (
	"testing"
	"time"
)

func instant(t *testing.T, value string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestOneShot(t *testing.T) {
	now := instant(t, "2026-12-21T14:30:12.123456789+09:00")
	explicit := "2026-11-01T01:30:21-04:00"
	for _, tc := range []struct {
		name  string
		start *string
		want  time.Time
	}{
		{"immediate", nil, now}, {"explicit", &explicit, instant(t, explicit)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := New(tc.start, false, nil, now, time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			first, err := s.First()
			if err != nil || !first.Equal(tc.want) || !first.Equal(s.StartedAt) {
				t.Fatalf("First = %v, %v; want %v", first, err, tc.want)
			}
			if next, err := s.Next(first); err != nil || next != nil {
				t.Fatalf("Next = %v, %v", next, err)
			}
		})
	}
}

func TestRecurring(t *testing.T) {
	for _, tc := range []struct{ name, zone, formula, start, first, next string }{
		{"inclusive", "Asia/Tokyo", "0 9 * * *", "2026-12-20T00:00:00Z", "2026-12-20T09:00:00+09:00", "2026-12-21T09:00:00+09:00"},
		{"afternoon", "Asia/Tokyo", "0 9 * * *", "2026-12-20T14:30:00+09:00", "2026-12-21T09:00:00+09:00", "2026-12-22T09:00:00+09:00"},
		{"fraction", "UTC", "* * * * *", "2026-12-31T23:59:00.000000001Z", "2027-01-01T00:00:00Z", "2027-01-01T00:01:00Z"},
		{"month end", "UTC", "0 0 31 * *", "2026-01-30T14:30:00Z", "2026-01-31T00:00:00Z", "2026-03-31T00:00:00Z"},
		{"century", "UTC", "0 0 29 2 *", "2096-02-28T00:00:00Z", "2096-02-29T00:00:00Z", "2104-02-29T00:00:00Z"},
		{"workdays", "UTC", "*/15  9-17 * 1,6 1-5", "2026-01-02T17:44:00Z", "2026-01-02T17:45:00Z", "2026-01-05T09:00:00Z"},
		{"day or Sunday", "UTC", "5/30 0 1 * 0", "2026-01-01T00:34:00Z", "2026-01-01T00:35:00Z", "2026-01-04T00:05:00Z"},
		{"range step", "UTC", "02-10/3,55 0 * * *", "2026-01-01T00:06:00Z", "2026-01-01T00:08:00Z", "2026-01-01T00:55:00Z"},
		{"missing hour", "America/New_York", "30 2 * * *", "2026-03-08T01:59:59-05:00", "2026-03-09T02:30:00-04:00", "2026-03-10T02:30:00-04:00"},
		{"repeated hour", "America/New_York", "30 1 * * *", "2026-11-01T00:59:59-04:00", "2026-11-01T01:30:00-04:00", "2026-11-01T01:30:00-05:00"},
		{"half hour", "Australia/Lord_Howe", "45 1 * * *", "2026-04-05T01:00:00+11:00", "2026-04-05T01:45:00+11:00", "2026-04-05T01:45:00+10:30"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			s, err := New(&tc.start, true, &tc.formula, time.Time{}, loc)
			if err != nil {
				t.Fatal(err)
			}
			first, err := s.First()
			if err != nil || first.Format(time.RFC3339Nano) != tc.first {
				t.Fatalf("First = %v, %v; want %s", first, err, tc.first)
			}
			next, err := s.Next(first)
			if err != nil || next == nil || !next.After(first) || next.Format(time.RFC3339Nano) != tc.next {
				t.Fatalf("Next = %v, %v; want %s", next, err, tc.next)
			}
		})
	}
}

func TestDelayedProcessing(t *testing.T) {
	formula := "0 9 * * *"
	start := instant(t, "2026-12-20T09:00:00Z")
	s, err := New(nil, true, &formula, start, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	next, err := s.Next(instant(t, "2026-12-23T14:30:12Z"))
	if err != nil || next == nil || !next.Equal(instant(t, "2026-12-24T09:00:00Z")) {
		t.Fatalf("Next = %v, %v", next, err)
	}
}

func TestInvalidInput(t *testing.T) {
	now := instant(t, "2026-12-21T00:00:00Z")
	for _, start := range []string{"now", "", "2026-02-29T12:00:00Z", "2026-01-01T00:00:00", "2026-01-01T00:00:00+24:00"} {
		if _, err := New(&start, false, nil, now, time.UTC); err == nil {
			t.Errorf("accepted start %q", start)
		}
	}
	valid := "0 9 * * *"
	if _, err := New(nil, false, &valid, now, time.UTC); err == nil {
		t.Error("accepted one-shot with cron")
	}
	if _, err := New(nil, true, nil, now, time.UTC); err == nil {
		t.Error("accepted repeat without cron")
	}
	for _, formula := range []string{"", "@daily", "* * * *", "* * * * * *", "60 * * * *", "0 24 * * *", "0 0 0 * *", "0 0 32 * *", "0 0 * 13 *", "0 0 * * 7", "0 0 * * MON", "*/0 * * * *", "5-1 * * * *", "0 1-24 * * *", "1,,2 * * * *", "1,60 * * * *", "*-5 * * * *", "*/01 * * * *", "0\t9 * * *", "0 0 * * 00", "0 0 * * *\n"} {
		if _, err := New(nil, true, &formula, now, time.UTC); err == nil {
			t.Errorf("accepted formula %q", formula)
		}
	}
}

func TestImpossibleDate(t *testing.T) {
	formula := "0 9 31 2 *"
	s, err := New(nil, true, &formula, instant(t, "2026-01-01T00:00:00Z"), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.First(); err == nil {
		t.Fatal("expected bounded search to fail")
	}
}
