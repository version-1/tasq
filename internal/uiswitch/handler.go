// Package uiswitch connects browser apps without exposing their APIs.
package uiswitch

import (
	"errors"
	"io"
	"net"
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

func localhostPeer(peer string) string {
	u, err := url.Parse(peer)
	if err != nil || u.Hostname() != "127.0.0.1" {
		return ""
	}
	if port := u.Port(); port != "" {
		u.Host = net.JoinHostPort("localhost", port)
	} else {
		u.Host = "localhost"
	}
	return u.String()
}

func Handler(next http.Handler, service, peer string) http.Handler {
	local := localhostPeer(peer)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || (r.URL.Path != "/ui/peer" && r.URL.Path != "/ui/health") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.URL.Path == "/ui/peer" {
			host, _, _ := net.SplitHostPort(r.Host)
			if local != "" && (host == "localhost" || r.Host == "localhost") {
				io.WriteString(w, local)
			} else {
				io.WriteString(w, peer)
			}
			return
		}
		w.Header().Add("Vary", "Origin")
		if origin := r.Header.Get("Origin"); origin != "" && (origin == peer || origin == local) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		io.WriteString(w, service)
	})
}
