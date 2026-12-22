package api

import (
	"errors"
	"net/http"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

func (s *Server) settings(w http.ResponseWriter, r *http.Request) {
	var id int64
	if r.PathValue("id") != "" {
		var ok bool
		id, ok = pathID(w, r, "project", "settings")
		if !ok {
			return
		}
	}
	var patch entity.Settings
	if r.Method == http.MethodPatch {
		if err := decodeProjectInput(r, &patch); err != nil || patch == nil {
			writeError(w, http.StatusBadRequest, "settings.invalid_request", errors.New("expected a settings object"))
			return
		}
	}
	view, err := s.store.Settings(r.Context(), id, patch)
	if err != nil {
		writeStoreError(w, err, "settings", "project")
		return
	}
	writeJSON(w, http.StatusOK, view)
}
