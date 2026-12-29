package uiswitch

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOrigin(t *testing.T) {
	for _, raw := range []string{"//host", "https://user@host", "http://host:65536", "http://host:0", "http://host/path", "https://host?", "https://host#", "file:///tmp"} {
		if _, err := Origin(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	if got, err := Origin(" http://127.0.0.1:43210/ "); err != nil || got != "http://127.0.0.1:43210" {
		t.Fatal(got, err)
	}
}

func TestOnlyPeerCanReadHealthAcrossOrigins(t *testing.T) {
	const peer = "http://127.0.0.1:43111"
	h := Handler(http.NotFoundHandler(), "agent", peer)
	for _, tc := range []struct {
		method, path, origin, allow, body string
	}{
		{"GET", "/ui/peer", peer, "", peer},
		{"GET", "/ui/health", peer, peer, "agent"},
		{"GET", "/ui/health", "http://localhost:43111", "http://localhost:43111", "agent"},
		{"GET", "/ui/health", "http://localhost:43112", "", "agent"},
		{"GET", "/ui/health", "https://localhost:43111", "", "agent"},
		{"GET", "/ui/health", "http://localhost.example:43111", "", "agent"},
		{"GET", "/api/v1/tasks", "http://localhost:43111", "", ""},
		{"GET", "/ui/health", "http://127.0.0.1:43112", "", "agent"},
		{"GET", "/ui/health", "null", "", "agent"},
		{"GET", "/api/v1/tasks", peer, "", ""},
		{"POST", "/ui/health", peer, "", ""},
		{"OPTIONS", "/api/v1/tasks", peer, "", ""},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Header().Get("Access-Control-Allow-Origin") != tc.allow || w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Errorf("%+v: %v", tc, w.Header())
		}
		if tc.body == "" {
			if w.Code != 404 {
				t.Errorf("did not delegate %+v", tc)
			}
		} else if w.Body.String() != tc.body || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%+v: %s", tc, w.Body)
		}
	}
}

func TestLocalhostPeerDiscovery(t *testing.T) {
	for _, tc := range []struct{ host, peer, want string }{
		{"localhost:37653", "http://127.0.0.1:37654", "http://localhost:37654"},
		{"localhost:37654", "http://127.0.0.1:37653", "http://localhost:37653"},
		{"localhost", "https://127.0.0.1", "https://localhost"},
		{"localhost:37653", "http://agent.example:37654", "http://agent.example:37654"},
		{"localhost:37653", "", ""},
		{"127.0.0.1:37653", "http://127.0.0.1:37654", "http://127.0.0.1:37654"},
	} {
		r := httptest.NewRequest("GET", "/ui/peer", nil)
		r.Host = tc.host
		w := httptest.NewRecorder()
		Handler(http.NotFoundHandler(), "agent", tc.peer).ServeHTTP(w, r)
		if w.Body.String() != tc.want {
			t.Errorf("%+v: got %q", tc, w.Body.String())
		}
	}
}
