package api

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"iwilldraft/backend/internal/griddata"
)

type healthResponse struct {
	Status            string        `json:"status"`
	Archive           healthArchive `json:"archive"`
	LiveAPIConfigured bool          `json:"liveApiConfigured"`
}

type healthArchive struct {
	Configured          bool                `json:"configured"`
	VerifiedSeriesCount int                 `json:"verifiedSeriesCount"`
	TeamsCount          int                 `json:"teamsCount"`
	ChampionsCount      int                 `json:"championsCount"`
	DefaultCohort       healthDefaultCohort `json:"defaultCohort"`
}

type healthDefaultCohort struct {
	EventPrefix    string `json:"eventPrefix"`
	Year           int    `json:"year"`
	Ready          bool   `json:"ready"`
	VerifiedSeries int    `json:"verifiedSeries"`
	VerifiedGames  int    `json:"verifiedGames"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.statsMu.RLock()
	stats := s.defaultCohortStats
	s.statsMu.RUnlock()

	writeJSON(w, http.StatusOK, healthResponse{
		Status: "ok",
		Archive: healthArchive{
			Configured:          true,
			VerifiedSeriesCount: len(s.cfg.Index.Series),
			TeamsCount:          len(s.cfg.Index.Teams),
			ChampionsCount:      len(s.cfg.Index.Champions),
			DefaultCohort: healthDefaultCohort{
				EventPrefix:    s.cfg.DefaultEventPrefix,
				Year:           s.cfg.DefaultYear,
				Ready:          s.defaultCohortReady.Load(),
				VerifiedSeries: stats.VerifiedSeries,
				VerifiedGames:  stats.VerifiedGames,
			},
		},
		LiveAPIConfigured: strings.TrimSpace(s.cfg.APIKey) != "",
	})
}

type teamRosterMember struct {
	PlayerID    string `json:"playerId"`
	PlayerName  string `json:"playerName"`
	RecentGames int    `json:"recentGames"`
}

type teamDTO struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	OtherNames   []string           `json:"otherNames,omitempty"`
	SeriesCount  int                `json:"seriesCount"`
	Events       []string           `json:"events,omitempty"`
	LatestPatch  string             `json:"latestPatch,omitempty"`
	LatestRoster []teamRosterMember `json:"latestRoster"`
}

func (s *Server) handleTeams(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	eventFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("event")))

	latestPatchByTeam := s.latestPatchMap()

	teams := make([]teamDTO, 0, len(s.cfg.Index.Teams))
	for _, t := range s.cfg.Index.Teams {
		if query != "" && !matchesTeamQuery(t, query) {
			continue
		}
		if eventFilter != "" && !matchesEventFilter(t.Events, eventFilter) {
			continue
		}
		roster := s.cfg.Index.LatestRoster(t.ID, time.Time{})
		members := make([]teamRosterMember, 0, len(roster))
		for _, p := range roster {
			members = append(members, teamRosterMember{
				PlayerID:    p.ID,
				PlayerName:  p.Name,
				RecentGames: len(s.history.Recent(p.ID, time.Time{})),
			})
		}
		teams = append(teams, teamDTO{
			ID:           t.ID,
			Name:         t.Name,
			OtherNames:   t.OtherNames,
			SeriesCount:  t.SeriesCount,
			Events:       t.Events,
			LatestPatch:  latestPatchByTeam[t.ID],
			LatestRoster: members,
		})
	}

	slices.SortFunc(teams, func(a, b teamDTO) int {
		if a.SeriesCount != b.SeriesCount {
			return b.SeriesCount - a.SeriesCount
		}
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})

	writeJSON(w, http.StatusOK, struct {
		Teams []teamDTO `json:"teams"`
	}{Teams: teams})
}

func (s *Server) latestPatchMap() map[string]string {
	out := map[string]string{}
	for i := len(s.cfg.Index.Series) - 1; i >= 0; i-- {
		series := s.cfg.Index.Series[i]
		for j := len(series.Games) - 1; j >= 0; j-- {
			game := series.Games[j]
			for _, p := range game.Players {
				if _, exists := out[p.TeamID]; !exists {
					out[p.TeamID] = game.Patch
				}
			}
		}
	}
	return out
}

func matchesTeamQuery(t griddata.TeamInfo, q string) bool {
	if strings.Contains(strings.ToLower(t.Name), q) {
		return true
	}
	for _, alt := range t.OtherNames {
		if strings.Contains(strings.ToLower(alt), q) {
			return true
		}
	}
	return false
}

func matchesEventFilter(events []string, filter string) bool {
	for _, ev := range events {
		if strings.Contains(strings.ToLower(ev), filter) {
			return true
		}
	}
	return false
}

func (s *Server) handleChampions(w http.ResponseWriter, r *http.Request) {
	champions := make([]griddata.ChampionInfo, 0, len(s.cfg.Index.Champions))
	for _, c := range s.cfg.Index.Champions {
		champions = append(champions, c)
	}
	slices.SortFunc(champions, func(a, b griddata.ChampionInfo) int {
		if a.GamesPlayed != b.GamesPlayed {
			return b.GamesPlayed - a.GamesPlayed
		}
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})

	writeJSON(w, http.StatusOK, struct {
		Champions []griddata.ChampionInfo `json:"champions"`
	}{Champions: champions})
}

type seriesTeamDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type seriesDTO struct {
	ID         string          `json:"id"`
	Event      string          `json:"event"`
	Stage      string          `json:"stage"`
	StartedAt  string          `json:"startedAt"`
	Patch      string          `json:"patch"`
	GamesCount int             `json:"gamesCount"`
	Teams      []seriesTeamDTO `json:"teams"`
}

func (s *Server) handleSeries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	teamID := strings.TrimSpace(q.Get("teamId"))
	opponentID := strings.TrimSpace(q.Get("opponentId"))
	eventFilter := strings.ToLower(strings.TrimSpace(q.Get("event")))

	year := 0
	if rawYear := strings.TrimSpace(q.Get("year")); rawYear != "" {
		parsed, err := strconv.Atoi(rawYear)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "year must be a positive integer")
			return
		}
		year = parsed
	}

	limit := 50
	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "limit must be a positive integer")
			return
		}
		limit = min(parsed, 200)
	}

	out := make([]seriesDTO, 0, min(limit, len(s.cfg.Index.Series)))
	for i := len(s.cfg.Index.Series) - 1; i >= 0; i-- {
		series := s.cfg.Index.Series[i]
		if year > 0 && series.Start.Year() != year {
			continue
		}
		if eventFilter != "" && !strings.Contains(strings.ToLower(series.Event), eventFilter) {
			continue
		}

		teams := s.summarizeSeriesTeams(series)
		if teamID != "" && !containsSeriesTeam(teams, teamID) {
			continue
		}
		if opponentID != "" && !containsSeriesTeam(teams, opponentID) {
			continue
		}

		out = append(out, seriesDTO{
			ID:         series.ID,
			Event:      series.Event,
			Stage:      series.Stage,
			StartedAt:  series.Start.UTC().Format(time.RFC3339),
			Patch:      series.Games[0].Patch,
			GamesCount: len(series.Games),
			Teams:      teams,
		})
		if len(out) >= limit {
			break
		}
	}

	writeJSON(w, http.StatusOK, struct {
		Series []seriesDTO `json:"series"`
	}{Series: out})
}

func (s *Server) summarizeSeriesTeams(series griddata.MatchSeries) []seriesTeamDTO {
	scores := map[string]int{}
	for _, g := range series.Games {
		if g.WinnerTeamID != "" {
			scores[g.WinnerTeamID]++
		}
	}
	var blueID, redID string
	var ordered []string
	if len(series.Games) > 0 {
		for _, p := range series.Games[0].Players {
			if p.Side == "blue" && blueID == "" {
				blueID = p.TeamID
			} else if p.Side == "red" && redID == "" {
				redID = p.TeamID
			}
			if !slices.Contains(ordered, p.TeamID) {
				ordered = append(ordered, p.TeamID)
			}
		}
	}
	var teamIDs []string
	if blueID != "" && redID != "" && blueID != redID {
		teamIDs = []string{blueID, redID}
	} else {
		slices.Sort(ordered)
		teamIDs = ordered
	}

	out := make([]seriesTeamDTO, 0, len(teamIDs))
	for _, tid := range teamIDs {
		out = append(out, seriesTeamDTO{
			ID:    tid,
			Name:  s.cfg.Index.TeamName(tid),
			Score: scores[tid],
		})
	}
	return out
}

func containsSeriesTeam(teams []seriesTeamDTO, id string) bool {
	for _, t := range teams {
		if t.ID == id {
			return true
		}
	}
	return false
}
