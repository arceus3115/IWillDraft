package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"iwilldraft/backend/internal/fearless"
	"iwilldraft/backend/internal/griddata"
	"iwilldraft/backend/internal/huddle"
)

const (
	defaultEventPrefix = "LCS - Split"
	defaultYear        = 2026
	maxRequestBytes    = 1 << 20
)

// LiveFetcher fetches a live/completed DraftSeries from GRID Series State API.
type LiveFetcher func(ctx context.Context, apiKey, seriesID string) (griddata.DraftSeries, error)

// Config configures the IWillDraft HTTP API server.
type Config struct {
	Index              *griddata.Index
	APIKey             string
	DefaultEventPrefix string
	DefaultYear        int
	LiveFetcher        LiveFetcher
	MaxWorkers         int
}

// ParsedSeries holds the in-memory decoded draft and telemetry data for one series.
type ParsedSeries struct {
	State       griddata.DraftSeries
	Openings    []fearless.Opening
	OpeningErr  error
	Performance []huddle.PerformanceGame
}

// CohortData aggregates verified ordered openings and gameplay telemetry for a tournament cohort.
type CohortData struct {
	EventPrefix    string
	Year           int
	VerifiedSeries int
	VerifiedGames  int
	RejectedSeries int
	Openings       []fearless.Opening
	Performance    []huddle.PerformanceGame
}

type defaultCohortSnapshot struct {
	VerifiedSeries int
	VerifiedGames  int
}

// Server exposes the IWillDraft JSON HTTP API backed by in-memory GRID indices and caches.
type Server struct {
	cfg                Config
	history            fearless.PlayerHistory
	coverage           [5]float64
	seriesCache        *griddata.SeriesCache[ParsedSeries]
	cohortCache        *griddata.SeriesCache[CohortData]
	defaultCohortReady atomic.Bool
	statsMu            sync.RWMutex
	defaultCohortStats defaultCohortSnapshot
	mux                *http.ServeMux
}

// NewServer initializes the analytics indices and registers all API routes.
func NewServer(cfg Config) (*Server, error) {
	if cfg.Index == nil {
		return nil, fmt.Errorf("Index is required")
	}
	if strings.TrimSpace(cfg.DefaultEventPrefix) == "" {
		cfg.DefaultEventPrefix = defaultEventPrefix
	}
	if cfg.DefaultYear <= 0 {
		cfg.DefaultYear = defaultYear
	}
	if cfg.LiveFetcher == nil {
		cfg.LiveFetcher = griddata.FetchSeriesState
	}
	if cfg.MaxWorkers <= 0 {
		cfg.MaxWorkers = min(runtime.GOMAXPROCS(0), 6)
		if cfg.MaxWorkers < 1 {
			cfg.MaxWorkers = 1
		}
	}

	history := fearless.BuildPlayerHistory(cfg.Index.Series)
	coverage := fearless.ComputePoolCoverageByGame(cfg.Index.Series, history)

	s := &Server{
		cfg:         cfg,
		history:     history,
		coverage:    coverage,
		seriesCache: griddata.NewSeriesCache[ParsedSeries](),
		cohortCache: griddata.NewSeriesCache[CohortData](),
		mux:         http.NewServeMux(),
	}

	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/teams", s.handleTeams)
	s.mux.HandleFunc("GET /api/champions", s.handleChampions)
	s.mux.HandleFunc("GET /api/series", s.handleSeries)
	s.mux.HandleFunc("POST /api/scouting/pools", s.handlePools)
	s.mux.HandleFunc("POST /api/scouting/openings", s.handleOpenings)
	s.mux.HandleFunc("GET /api/series/{seriesId}/huddle", s.handleHuddle)
	s.mux.HandleFunc("POST /api/playbook/validate", s.handlePlaybookValidate)

	return s, nil
}

// ServeHTTP dispatches HTTP requests to the registered API routes.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// WarmDefaultCohort preloads the default ordered-draft cohort in a background goroutine.
func (s *Server) WarmDefaultCohort(ctx context.Context) {
	go func() {
		cohort, err := s.loadCohort(ctx, s.cfg.DefaultEventPrefix, s.cfg.DefaultYear)
		if err != nil {
			return
		}
		s.statsMu.Lock()
		s.defaultCohortStats = defaultCohortSnapshot{
			VerifiedSeries: cohort.VerifiedSeries,
			VerifiedGames:  cohort.VerifiedGames,
		}
		s.statsMu.Unlock()
		s.defaultCohortReady.Store(true)
	}()
}

func (s *Server) loadSeries(ctx context.Context, series griddata.MatchSeries) (ParsedSeries, error) {
	return s.seriesCache.GetOrLoad(series.ID, func() (ParsedSeries, error) {
		timelines := huddle.NewTimelines(series)
		state, err := griddata.LoadArchive(ctx, s.cfg.Index.Root, series, func(event griddata.ArchiveEvent) error {
			return huddle.ObservePerformance(timelines, event)
		})
		if err != nil {
			return ParsedSeries{}, err
		}
		openings, openingErr := fearless.ExtractOrderedOpenings(series, state)
		perf, err := huddle.PreparePerformance(series, state, timelines)
		if err != nil {
			return ParsedSeries{}, err
		}
		return ParsedSeries{
			State:       state,
			Openings:    openings,
			OpeningErr:  openingErr,
			Performance: perf,
		}, nil
	})
}

func (s *Server) loadCohort(ctx context.Context, eventPrefix string, year int) (CohortData, error) {
	key := fmt.Sprintf("%s|%d", eventPrefix, year)
	cohort, err := s.cohortCache.GetOrLoad(key, func() (CohortData, error) {
		var targets []griddata.MatchSeries
		for _, series := range s.cfg.Index.Series {
			if eventPrefix != "" && !strings.HasPrefix(series.Event, eventPrefix) {
				continue
			}
			if year > 0 && series.Start.Year() != year {
				continue
			}
			targets = append(targets, series)
		}

		type itemResult struct {
			parsed ParsedSeries
			err    error
		}
		results := make([]itemResult, len(targets))

		if len(targets) > 0 {
			workers := min(s.cfg.MaxWorkers, len(targets))
			var next atomic.Int64
			var wg sync.WaitGroup
			for w := 0; w < workers; w++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for {
						idx := int(next.Add(1) - 1)
						if idx >= len(targets) {
							return
						}
						if ctx.Err() != nil {
							results[idx] = itemResult{err: ctx.Err()}
							continue
						}
						parsed, err := s.loadSeries(ctx, targets[idx])
						results[idx] = itemResult{parsed: parsed, err: err}
					}
				}()
			}
			wg.Wait()
		}

		out := CohortData{
			EventPrefix: eventPrefix,
			Year:        year,
		}
		for _, res := range results {
			if res.err != nil {
				return CohortData{}, res.err
			}
			out.Performance = append(out.Performance, res.parsed.Performance...)
			if res.parsed.OpeningErr != nil {
				out.RejectedSeries++
				continue
			}
			out.VerifiedSeries++
			out.VerifiedGames += len(res.parsed.Openings)
			out.Openings = append(out.Openings, res.parsed.Openings...)
		}
		return out, nil
	})

	if err == nil && eventPrefix == s.cfg.DefaultEventPrefix && year == s.cfg.DefaultYear {
		s.statsMu.Lock()
		s.defaultCohortStats = defaultCohortSnapshot{
			VerifiedSeries: cohort.VerifiedSeries,
			VerifiedGames:  cohort.VerifiedGames,
		}
		s.statsMu.Unlock()
		s.defaultCohortReady.Store(true)
	}
	return cohort, err
}

type apiErrorBody struct {
	Error apiErrorDetail `json:"error"`
}

type apiErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, apiErrorBody{
		Error: apiErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func decodeJSON[T any](r *http.Request) (T, error) {
	var zero T
	if r.Body == nil {
		return zero, errors.New("request body is required")
	}
	limited := io.LimitReader(r.Body, maxRequestBytes+1)
	decoder := json.NewDecoder(limited)
	decoder.DisallowUnknownFields()

	var payload T
	if err := decoder.Decode(&payload); err != nil {
		return zero, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return zero, errors.New("request body must contain a single JSON object")
	}
	return payload, nil
}
