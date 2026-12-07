package api

import (
	"net/http"

	"iwilldraft/backend/internal/fearless"
)

func (s *Server) handlePlaybookValidate(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[fearless.ValidateRequest](r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	resp, err := fearless.ValidateBranches(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
