package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

func (s *Server) issueAction(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "issue", "issues.action")
	if !ok {
		return
	}
	action := entity.IssueAction(r.PathValue("action"))
	var report entity.FailureReport
	if action == entity.ReportFailure {
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&report) != nil || decoder.Decode(new(any)) != io.EOF {
			writeError(w, http.StatusBadRequest, "issues.action.invalid_request", entity.ErrInvalidAction)
			return
		}
	} else if r.ContentLength != 0 {
		writeError(w, http.StatusBadRequest, "issues.action.invalid_request", entity.ErrInvalidAction)
		return
	}
	issue, err := s.store.ApplyAction(r.Context(), id, action, report)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, issue)
	case errors.Is(err, entity.ErrActionConflict):
		writeError(w, http.StatusConflict, "issues.action.conflict", err)
	case errors.Is(err, entity.ErrInvalidAction), errors.Is(err, sql.ErrNoRows):
		writeStoreError(w, err, "issues.action", "issue")
	default:
		writeError(w, http.StatusInternalServerError, "issues.action.internal_error", err)
	}
}
