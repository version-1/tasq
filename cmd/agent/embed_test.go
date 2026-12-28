package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestEmbeddedApp(t *testing.T) {
	server := httptest.NewServer(agentHandler(http.NotFoundHandler()))
	defer server.Close()
	get := func(path string, status int, mime string) string {
		t.Helper()
		resp, err := server.Client().Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != status || !strings.HasPrefix(resp.Header.Get("Content-Type"), mime) || len(body) == 0 {
			t.Fatalf("%s: %d %v, %d bytes", path, resp.StatusCode, resp.Header, len(body))
		}
		return string(body)
	}
	index := get("/", 200, "text/html")
	if get("/projects/1/tasks/42", 200, "text/html") != index {
		t.Fatal("detail did not serve the application")
	}
	for ext, mime := range map[string]string{"js": "text/javascript", "css": "text/css"} {
		match := regexp.MustCompile(`(?:href|src)="(/assets/[^"]+\.` + ext + `)"`).FindStringSubmatch(index)
		if match == nil {
			t.Fatalf("missing %s asset in %s", ext, index)
		}
		get(match[1], 200, mime)
	}
	get("/api/v1/unknown", 404, "text/plain")
	get("/assets/unknown.js", 404, "text/plain")
}
