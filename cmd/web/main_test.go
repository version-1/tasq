package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/version-1/tasq/internal/config"
)

func TestHealth(t *testing.T) {
	handler, err := newMux("http://127.0.0.1:1", "http://127.0.0.1:2", "")
	if err != nil {
		t.Fatalf("new mux: %v", err)
	}

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status=%d", response.Code)
	}
}

func TestOrchestratorProxyRejectsStateForAnotherTracker(t *testing.T) {
	t.Setenv(config.EnvHome, t.TempDir())
	requests := 0
	orchestrator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	}))
	defer orchestrator.Close()
	if err := config.UpdateState(func(state *config.State) error {
		state.IssueTracker = &config.ServiceState{Addr: "127.0.0.1:47651"}
		state.Orchestrator = &config.ServiceState{Addr: strings.TrimPrefix(orchestrator.URL, "http://")}
		return nil
	}); err != nil {
		t.Fatalf("update state: %v", err)
	}
	handler, err := newMux("http://127.0.0.1:37651", "", "")
	if err != nil {
		t.Fatalf("new mux: %v", err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/orchestrator/health", nil))
	if response.Code != http.StatusServiceUnavailable || requests != 0 {
		t.Fatalf("status=%d requests=%d, want 503 and 0", response.Code, requests)
	}
}

func TestIndexIncludesBuildMetadata(t *testing.T) {
	handler, err := newMux("http://127.0.0.1:1", "http://127.0.0.1:2", "")
	if err != nil {
		t.Fatalf("new mux: %v", err)
	}

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d", response.Code)
	}
	if strings.Contains(body, "__TASQ_") {
		t.Fatalf("body contains unresolved build metadata placeholder")
	}
	if !strings.Contains(body, `meta name="tasq-version" content="dev"`) {
		t.Fatalf("body does not contain development version metadata")
	}
	if !strings.Contains(body, `meta name="tasq-commit" content="`) {
		t.Fatalf("body does not contain commit metadata")
	}
}

func TestAgentProxy(t *testing.T) {
	const path = "/api/v1/projects/3/tasks/7"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPut || r.URL.Path != path || string(body) != "{}" {
			t.Errorf("unexpected request: %s %s %s", r.Method, r.URL, body)
		}
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, "conflict")
	}))
	defer upstream.Close()
	handler, err := newMux("http://127.0.0.1:1", "", upstream.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/agent"+path, strings.NewReader("{}")))
	if response.Code != http.StatusConflict || response.Body.String() != "conflict" {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body)
	}
}

func TestAgentProxyUnavailable(t *testing.T) {
	if _, err := newMux("", "", "://bad"); err == nil {
		t.Fatal("expected an invalid origin error")
	}
	handler, err := newMux("http://127.0.0.1:1", "", "")
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/agent/api/v1/projects/3/tasks", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d", response.Code)
	}
}

func TestEmbeddedIssueTrackerDeepLinks(t *testing.T) {
	handler, err := newMux("http://127.0.0.1:1", "http://127.0.0.1:2", "")
	if err != nil {
		t.Fatal(err)
	}

	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, response.Code)
		}
		return response
	}

	index := get("/").Body.String()
	for _, path := range []string{"/dashboard/table", "/projects/demo/issues", "/issues/42"} {
		if get(path).Body.String() != index {
			t.Errorf("%s did not serve the embedded application", path)
		}
	}
	for _, ext := range []string{"js", "css"} {
		match := regexp.MustCompile(`(?:src|href)="(/assets/[^"]+\.` + ext + `)"`).FindStringSubmatch(index)
		if match == nil {
			t.Fatalf("missing %s asset in index", ext)
		}
		asset := get(match[1])
		if asset.Body.Len() == 0 || strings.Contains(asset.Header().Get("Content-Type"), "text/html") {
			t.Errorf("%s did not serve static content", match[1])
		}
	}
}
