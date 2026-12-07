package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"iwilldraft/backend/internal/griddata"
	"iwilldraft/backend/internal/huddle"
)

func (s *Server) handleHuddle(w http.ResponseWriter, r *http.Request) {
	seriesID := strings.TrimSpace(r.PathValue("seriesId"))
	if seriesID == "" {
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "seriesId is required")
		return
	}

	series, ok := s.cfg.Index.SeriesByID[seriesID]
	if !ok {
		writeError(w, http.StatusNotFound, "NOT_FOUND", fmt.Sprintf("series %s not found in GRID index", seriesID))
		return
	}

	q := r.URL.Query()
	upToGame := 0
	if raw := strings.TrimSpace(q.Get("upToGame")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "upToGame must be a non-negative integer")
			return
		}
		upToGame = parsed
	}

	verifyLive := false
	switch strings.ToLower(strings.TrimSpace(q.Get("verifyLive"))) {
	case "", "false":
		verifyLive = false
	case "true":
		verifyLive = true
	default:
		writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "verifyLive must be true or false")
		return
	}

	parsed, err := s.loadSeries(r.Context(), series)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "DATA_UNAVAILABLE", err.Error())
		return
	}

	var liveParity *griddata.LiveParityResult
	if verifyLive {
		if strings.TrimSpace(s.cfg.APIKey) == "" {
			writeError(w, http.StatusServiceUnavailable, "UPSTREAM_UNAVAILABLE", "GRID_API_KEY is not configured")
			return
		}
		apiState, err := s.cfg.LiveFetcher(r.Context(), s.cfg.APIKey, series.ID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", err.Error())
			return
		}
		parity, err := griddata.CompareDrafts(series, apiState, parsed.State)
		if err != nil {
			liveParity = &griddata.LiveParityResult{
				Checked: true,
				Matched: false,
				Error:   err.Error(),
			}
		} else {
			liveParity = &parity
		}
	}

	cohortPrefix, cohortYear := series.Event, series.Start.Year()
	if strings.HasPrefix(series.Event, s.cfg.DefaultEventPrefix) && series.Start.Year() == s.cfg.DefaultYear {
		cohortPrefix = s.cfg.DefaultEventPrefix
		cohortYear = s.cfg.DefaultYear
	}
	cohort, err := s.loadCohort(r.Context(), cohortPrefix, cohortYear)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "DATA_UNAVAILABLE", err.Error())
		return
	}

	report, err := huddle.BuildSeriesHuddle(huddle.BuildHuddleInput{
		Series:            series,
		State:             parsed.State,
		Openings:          parsed.Openings,
		Performance:       parsed.Performance,
		CohortPerformance: cohort.Performance,
		History:           s.history,
		Index:             s.cfg.Index,
		UpToGame:          upToGame,
		LiveParity:        liveParity,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "DATA_UNAVAILABLE", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, report)
}
