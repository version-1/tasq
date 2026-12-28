// Package uiswitch connects browser apps without exposing their APIs.
package uiswitch

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func Origin(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
		u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "?#") ||
		strings.HasSuffix(u.Host, ":") || (u.EscapedPath() != "" && u.EscapedPath() != "/") {
		return "", errors.New("expected an HTTP(S) origin")
	}
	if u.Port() != "" {
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		if err != nil || port == 0 {
			return "", errors.New("invalid origin port")
		}
	}
	return u.Scheme + "://" + u.Host, nil
}

func Handler(next http.Handler, service, peer string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || (r.URL.Path != "/ui/peer" && r.URL.Path != "/ui/health") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.URL.Path == "/ui/peer" {
			io.WriteString(w, peer)
			return
		}
		w.Header().Add("Vary", "Origin")
		if peer != "" && r.Header.Get("Origin") == peer {
			w.Header().Set("Access-Control-Allow-Origin", peer)
		}
		io.WriteString(w, service)
	})
}
