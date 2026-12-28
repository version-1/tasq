package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestUIRoutes(t *testing.T) {
	api := http.NewServeMux()
	api.HandleFunc("GET /api/v1/tasks", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("[]"))
	})
	handler := withUI(api, fstest.MapFS{
		"index.html":    {Data: []byte("<html>Agent</html>")},
		"assets/app.js": {Data: []byte("export {}")},
	})
	for _, tt := range []struct {
		method, path      string
		status            int
		contentType, body string
	}{
		{"GET", "/", 200, "text/html", "<html>Agent</html>"},
		{"GET", "/projects/2/tasks/7?tab=runs", 200, "text/html", "<html>Agent</html>"},
		{"HEAD", "/projects/2/tasks/7", 200, "text/html", ""},
		{"GET", "/assets/app.js", 200, "text/javascript", "export {}"},
		{"GET", "/api/v1/tasks", 200, "application/json", "[]"},
		{"POST", "/api/v1/tasks", 405, "text/plain", ""},
		{"GET", "/api/v1/unknown", 404, "text/plain", ""},
		{"GET", "/api", 404, "text/plain", ""},
		{"GET", "/assets/", 404, "text/plain", ""},
		{"GET", "/assets/missing.js", 404, "text/plain", ""},
		{"GET", "/assets/../index.html", 404, "text/plain", ""},
		{"GET", "/projects/1/tasks/missing.css", 404, "text/plain", ""},
		{"POST", "/", 404, "text/plain", ""},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			if w.Code != tt.status || !strings.HasPrefix(w.Header().Get("Content-Type"), tt.contentType) {
				t.Fatalf("got %d %v", w.Code, w.Header())
			}
			if tt.status == 200 && w.Body.String() != tt.body {
				t.Fatalf("body = %q", w.Body.String())
			}
		})
	}
}
