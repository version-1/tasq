package main

import (
	"io/fs"
	"net/http"
	"regexp"
	"strings"
)

var taskDetail = regexp.MustCompile(`^/projects/[1-9][0-9]*/tasks/[1-9][0-9]*/?$`)

func withUI(api http.Handler, dist fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			switch {
			case path == "/" || taskDetail.MatchString(path):
				w.Header().Set("Cache-Control", "no-cache")
				http.ServeFileFS(w, r, dist, "index.html")
				return
			case strings.HasPrefix(path, "/assets/"):
				name := strings.TrimPrefix(path, "/")
				if fs.ValidPath(name) {
					if info, err := fs.Stat(dist, name); err == nil && info.Mode().IsRegular() {
						http.ServeFileFS(w, r, dist, name)
						return
					}
				}
				http.NotFound(w, r)
				return
			}
		}
		api.ServeHTTP(w, r)
	})
}
