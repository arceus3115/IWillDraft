package api

import (
	"net/http"
	"strings"

	"iwilldraft/backend/internal/fearless"
)

func (s *Server) handlePools(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[fearless.PoolRequest](r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	report, err := fearless.EvaluatePools(s.cfg.Index, s.history, s.coverage, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleOpenings(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[fearless.OpeningRequest](r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	if strings.TrimSpace(req.EventPrefix) == "" && req.Year == 0 {
		req.EventPrefix = s.cfg.DefaultEventPrefix
		req.Year = s.cfg.DefaultYear
	}

	cohort, err := s.loadCohort(r.Context(), req.EventPrefix, req.Year)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "DATA_UNAVAILABLE", err.Error())
		return
	}

	report, err := fearless.AnalyzeOpenings(cohort.Openings, s.cfg.Index, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}
