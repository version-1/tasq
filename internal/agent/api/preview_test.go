package api

import (
	"context"
	"strings"
	"testing"
	"time"
)

const previewPath = "/schedule-preview"

func TestPreviewMatchesCreation(t *testing.T) {
	for _, tc := range []struct {
		name, zone, now, body, due string
		offset                     int
	}{
		{"immediate", "Asia/Tokyo", "2026-12-31T15:00:00.123Z", `{"repeat":false}`, "2026-12-31T15:00:00.123Z", 32400},
		{"explicit winter start", "America/New_York", "2026-07-01T12:00:00Z", `{"repeat":false,"started_at":"2026-12-30T12:00:00+09:00"}`, "2026-12-30T12:00:00+09:00", -18000},
		{"inclusive", "Asia/Tokyo", stamp, `{"repeat":true,"started_at":"2026-12-31T15:00:00Z","cron_formula":"0 0 * * *"}`, "2027-01-01T00:00:00+09:00", 32400},
		{"after boundary", "Asia/Tokyo", "2026-12-31T15:00:00.001Z", `{"repeat":true,"cron_formula":"0 0 * * *"}`, "2027-01-02T00:00:00+09:00", 32400},
		{"spring gap", "America/New_York", "2026-03-08T06:30:00Z", `{"repeat":true,"cron_formula":"30 2 * * *"}`, "2026-03-09T02:30:00-04:00", -14400},
		{"fall second occurrence", "America/New_York", "2026-11-01T05:31:00Z", `{"repeat":true,"cron_formula":"30 1 * * *"}`, "2026-11-01T01:30:00-05:00", -18000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := setup(t)
			loc, err := time.LoadLocation(tc.zone)
			check(t, err)
			instant, err := time.Parse(time.RFC3339, tc.now)
			check(t, err)
			f.handler = New(func(context.Context, int64) error { return nil }, testProjects, f.db, func() time.Time { return instant }, loc, nil, nil)
			preview := f.call("POST", previewPath, tc.body, 200).(object)
			equal(t, preview["time_zone"], tc.zone)
			equal(t, preview["utc_offset_seconds"], float64(tc.offset))
			equal(t, preview["scheduled_at"], tc.due)
			equal(t, f.call("GET", "", "", 200), []any{})
			body := `{"name":"Test","instruction":"test",` + strings.TrimPrefix(tc.body, "{")
			saved := f.call("POST", "", body, 201).(object)
			for _, k := range []string{"started_at", "scheduled_at"} {
				equal(t, preview[k], saved[k])
			}
		})
	}
}

func TestPreviewWithoutStoreOrQueue(t *testing.T) {
	f := &fixture{t: t}
	f.handler = New(func(context.Context, int64) error { return nil }, testProjects, nil, time.Now, time.UTC, nil, nil)
	f.call("POST", previewPath, `{"repeat":false}`, 200)
	for _, tc := range []struct{ body, code string }{
		{`{"repeat":true,"cron_formula":"0 0 31 2 *"}`, "invalid_cron_formula"},
		{`{"repeat":true,"cron_formula":"60 9 * * *"}`, "invalid_cron_formula"},
		{`{"repeat":true,"cron_formula":"0 0 9 * * *"}`, "invalid_cron_formula"},
		{`{"repeat":true}`, "invalid_cron_formula"},
		{`{"repeat":false,"cron_formula":"* * * * *"}`, "invalid_cron_formula"},
		{`{"repeat":false,"started_at":"2026-02-29T00:00:00Z"}`, "invalid_started_at"},
		{`{"repeat":false,"started_at":"2026-01-01T00:00:00"}`, "invalid_started_at"},
		{`{"repeat":false,"time_zone":"UTC"}`, "invalid_input"},
		{`{"repeat":false,"repeat":true}`, "invalid_input"},
		{`{"repeat":false,"started_at":null}`, "invalid_input"},
		{`{}`, "invalid_input"},
	} {
		equal(t, f.call("POST", previewPath, tc.body, 400).(object)["code"], tc.code)
	}
}

func TestPreviewLocalZoneAndProjectScope(t *testing.T) {
	f := setup(t)
	f.request("POST", "3/tasks"+previewPath, `{"repeat":false}`, 404)
	f.handler = New(func(context.Context, int64) error { return nil }, testProjects, nil, time.Now, time.Local, nil, nil)
	result := f.call("POST", previewPath, `{"repeat":false,"started_at":"2026-12-20T09:00:00Z"}`, 200).(object)
	instant, err := time.Parse(time.RFC3339, stamp)
	check(t, err)
	name, offset := instant.In(time.Local).Zone()
	if time.Local.String() != "Local" {
		name = time.Local.String()
	}
	equal(t, result["time_zone"], name)
	equal(t, result["utc_offset_seconds"], float64(offset))
}
