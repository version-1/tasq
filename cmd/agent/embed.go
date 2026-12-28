package main

import (
	"net/http"

	agentui "github.com/version-1/tasq/cmd/web/frontend/apps/agent"
)

func agentHandler(api http.Handler) http.Handler {
	return withUI(api, agentui.Assets())
}
