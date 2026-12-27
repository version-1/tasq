package tq

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/version-1/tasq/internal/orchestrator/httpserver"
)

type testMergeControl struct{}

func (testMergeControl) AutoMerge(_ context.Context, id int64, action string) (string, error) {
	if id != 42 {
		return "unexpected", nil
	}
	return map[string]string{"start": "pending", "stop": "stopping", "": "running"}[action], nil
}

func TestAutoMergeCommands(t *testing.T) {
	server := httpserver.New(nil, nil)
	server.AutoMerger = testMergeControl{}
	api := httptest.NewServer(server.Handler())
	defer api.Close()
	for flag, want := range map[string]string{"": "pending", "--status": "running", "--stop": "stopping"} {
		args := []string{"--output", "json", "issue", "auto-merge", "42", "--orchestrator-url", api.URL}
		if flag != "" {
			args = append(args, flag)
		}
		out, stderr, code := runCLI(t, args)
		if code != 0 || !strings.Contains(out, want) {
			t.Fatalf("%q: %s %s", flag, out, stderr)
		}
	}
}
