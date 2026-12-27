package tq

import (
	"context"
	"fmt"
	"net/http"

	tqconfig "github.com/version-1/tasq/internal/config"
)

func (a app) autoMerge(ctx context.Context, args []string, cfg config) error {
	if len(args) == 0 {
		return usageError("usage: tq issue auto-merge <id> [--stop|--status] [--orchestrator-url URL]")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}
	fs := newFlagSet("issue auto-merge")
	stop := fs.Bool("stop", false, "stop monitoring")
	status := fs.Bool("status", false, "inspect Auto Merge")
	endpoint := fs.String("orchestrator-url", "", "orchestrator URL")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 || *stop && *status {
		return usageError("invalid Auto Merge options")
	}
	if *endpoint == "" {
		url, ok, err := tqconfig.OrchestratorURLForIssueTracker(a.client.baseURL)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("orchestrator unavailable, specify --orchestrator-url")
		}
		*endpoint = url
	}
	client, err := newAPIClient(*endpoint)
	if err != nil {
		return err
	}
	var state string
	path := fmt.Sprintf("/api/v1/issue-%d/auto-merge", id)
	if *status {
		err = client.do(ctx, http.MethodGet, path, nil, &state)
	} else {
		action := "start"
		if *stop {
			action = "stop"
		}
		err = client.do(ctx, http.MethodPost, path, map[string]string{"action": action}, &state)
	}
	if err != nil {
		return err
	}
	if cfg.output == "json" {
		return writeJSON(a.stdout, map[string]string{"state": state})
	}
	_, err = fmt.Fprintf(a.stdout, "Auto Merge #%d: %s\n", id, state)
	return err
}
