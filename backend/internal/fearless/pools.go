package fearless

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"iwilldraft/backend/internal/griddata"
)

// HistoryLag enforces a 4-hour post-series buffer before prior games enter scouting history.
const HistoryLag = 4 * time.Hour

// PastPick records a single historical stage appearance for a player.
type PastPick struct {
	SeriesID     string
	GameID       string
	GameNumber   int
	Event        string
	Patch        string
	OpponentName string
	Won          bool
	ChampionID   string
	ChampionName string
	Played       time.Time
	LastGame     time.Time
}

// PlayerHistory maps player IDs to chronologically descending stage picks.
type PlayerHistory map[string][]PastPick

// BuildPlayerHistory indexes all validated series appearances per player, newest first.
func BuildPlayerHistory(matches []griddata.MatchSeries) PlayerHistory {
	out := PlayerHistory{}
	for _, series := range matches {
		for _, game := range series.Games {
			teamNames := map[string]string{}
			for _, p := range game.Players {
				if p.TeamName != "" {
					teamNames[p.TeamID] = p.TeamName
				} else {
					teamNames[p.TeamID] = p.TeamID
				}
			}
			for _, p := range game.Players {
				oppName := ""
				for tid, tname := range teamNames {
					if tid != p.TeamID {
						oppName = tname
						break
					}
				}
				out[p.PlayerID] = append(out[p.PlayerID], PastPick{
					SeriesID:     series.ID,
					GameID:       game.ID,
					GameNumber:   game.Number,
					Event:        series.Event,
					Patch:        game.Patch,
					OpponentName: oppName,
					Won:          game.WinnerTeamID != "" && game.WinnerTeamID == p.TeamID,
					ChampionID:   p.ChampionID,
					ChampionName: p.ChampionName,
					Played:       game.Started,
					LastGame:     series.LastGame,
				})
			}
		}
	}
	for _, picks := range out {
		slices.SortFunc(picks, func(a, b PastPick) int { return b.Played.Compare(a.Played) })
	}
	return out
}

// Recent returns up to the last 20 stage appearances for a player completed at least 4h before cutoff.
// When cutoff is zero, the 20 most recent appearances overall are returned.
func (h PlayerHistory) Recent(playerID string, cutoff time.Time) []PastPick {
	var out []PastPick
	for _, pick := range h[playerID] {
		if !cutoff.IsZero() && !pick.LastGame.Add(HistoryLag).Before(cutoff) {
			continue
		}
		out = append(out, pick)
		if len(out) == 20 {
			break
		}
	}
	return out
}

// ComputePoolCoverageByGame measures what percentage of real pro picks in Games 1-5 appeared in
// the player's leak-free last-20 stage pool across the indexed archive.
func ComputePoolCoverageByGame(matches []griddata.MatchSeries, h PlayerHistory) [5]float64 {
	var eligible, seen [5]int
	for _, s := range matches {
		for _, game := range s.Games {
			if game.Number < 1 || game.Number > 5 {
				continue
			}
			slot := game.Number - 1
			for _, p := range game.Players {
				recent := h.Recent(p.PlayerID, s.Start)
				if len(recent) < 5 {
					continue
				}
				eligible[slot]++
				for _, past := range recent {
					if past.ChampionID == p.ChampionID {
						seen[slot]++
						break
					}
				}
			}
		}
	}
	var pct [5]float64
	for i := range pct {
		if eligible[i] > 0 {
			pct[i] = math.Round(1000*float64(seen[i])/float64(eligible[i])) / 10
		}
	}
	return pct
}

// PoolRequest configures Fearless pool-cliff and Take-vs-Starve evaluation.
type PoolRequest struct {
	OurTeamID         string   `json:"ourTeamId"`
	OpponentTeamID    string   `json:"opponentTeamId"`
	OurPlayerIDs      []string `json:"ourPlayerIds"`
	OpponentPlayerIDs []string `json:"opponentPlayerIds"`
	GameNumber        int      `json:"gameNumber"`
	Patch             string   `json:"patch"`
	AsOf              string   `json:"asOf"`
	LockedChampionIDs []string `json:"lockedChampionIds"`
	BannedChampionIDs []string `json:"bannedChampionIds"`
	SimulatedLockIDs  []string `json:"simulatedLockIds"`
}

// EvidenceGameRef links a scouting metric to an underlying GRID game.
type EvidenceGameRef struct {
	SeriesID     string `json:"seriesId"`
	GameID       string `json:"gameId"`
	GameNumber   int    `json:"gameNumber"`
	Event        string `json:"event"`
	Patch        string `json:"patch"`
	StartedAt    string `json:"startedAt"`
	OpponentName string `json:"opponentName"`
	Won          bool   `json:"won"`
}

// ChampionPoolEntry summarizes one champion in a player's recent stage pool.
type ChampionPoolEntry struct {
	ChampionID    string            `json:"championId"`
	ChampionName  string            `json:"championName"`
	Status        string            `json:"status"`
	RepsLast20    int               `json:"repsLast20"`
	WinsLast20    int               `json:"winsLast20"`
	RecencyScore  float64           `json:"recencyScore"`
	SamePatchReps int               `json:"samePatchReps"`
	LastPlayedAt  string            `json:"lastPlayedAt"`
	LastPatch     string            `json:"lastPatch"`
	EvidenceGames []EvidenceGameRef `json:"evidenceGames"`
}

// SimulationResult reports post-Take-vs-Starve pool impact when simulatedLockIds are applied.
type SimulationResult struct {
	PracticedOpenCount int      `json:"practicedOpenCount"`
	CliffTriggered     bool     `json:"cliffTriggered"`
	NewlyLostChampions []string `json:"newlyLostChampions"`
}

// PlayerPoolReport summarizes a single player's Fearless pool health and cliff state.
type PlayerPoolReport struct {
	PlayerID           string              `json:"playerId"`
	PlayerName         string              `json:"playerName"`
	TeamID             string              `json:"teamId"`
	RecentGamesCount   int                 `json:"recentGamesCount"`
	EvidenceStatus     string              `json:"evidenceStatus"`
	PracticedOpenCount int                 `json:"practicedOpenCount"`
	CliffTriggered     bool                `json:"cliffTriggered"`
	CliffSummary       string              `json:"cliffSummary"`
	AfterSimulation    *SimulationResult   `json:"afterSimulation,omitempty"`
	Champions          []ChampionPoolEntry `json:"champions"`
}

// CoverageNote reports empirical last-20 pool coverage for the selected Fearless game number.
type CoverageNote struct {
	GameNumber            int     `json:"gameNumber"`
	Last20PoolCoveragePct float64 `json:"last20PoolCoveragePct"`
	ThinEvidenceWarning   bool    `json:"thinEvidenceWarning"`
}

// PoolReport is the response payload for POST /api/scouting/pools.
type PoolReport struct {
	AsOf                   string             `json:"asOf"`
	GameNumber             int                `json:"gameNumber"`
	LockedCount            int                `json:"lockedCount"`
	HistoricalCoverageNote CoverageNote       `json:"historicalCoverageNote"`
	OurRoster              []PlayerPoolReport `json:"ourRoster"`
	OpponentRoster         []PlayerPoolReport `json:"opponentRoster"`
}

// EvaluatePools computes Fearless-masked recency pools, cliff alerts, and Take-vs-Starve impact.
func EvaluatePools(idx *griddata.Index, h PlayerHistory, coverage [5]float64, req PoolRequest) (PoolReport, error) {
	if req.GameNumber < 1 || req.GameNumber > 5 {
		return PoolReport{}, fmt.Errorf("gameNumber must be between 1 and 5")
	}
	var asOf time.Time
	if strings.TrimSpace(req.AsOf) != "" {
		parsed, err := time.Parse(time.RFC3339, req.AsOf)
		if err != nil {
			return PoolReport{}, fmt.Errorf("invalid asOf timestamp: %w", err)
		}
		asOf = parsed.UTC()
	}

	locked := toSet(req.LockedChampionIDs)
	banned := toSet(req.BannedChampionIDs)
	simulated := toSet(req.SimulatedLockIDs)

	refTime := asOf
	if refTime.IsZero() {
		if idx != nil && len(idx.Series) > 0 {
			refTime = idx.Series[len(idx.Series)-1].LastGame.Add(HistoryLag).Add(time.Second)
		} else {
			refTime = time.Now().UTC()
		}
	}

	ourPlayers := resolvePlayers(idx, req.OurTeamID, req.OurPlayerIDs, asOf)
	oppPlayers := resolvePlayers(idx, req.OpponentTeamID, req.OpponentPlayerIDs, asOf)

	covPct := coverage[req.GameNumber-1]
	report := PoolReport{
		AsOf:        refTime.UTC().Format(time.RFC3339),
		GameNumber:  req.GameNumber,
		LockedCount: len(locked),
		HistoricalCoverageNote: CoverageNote{
			GameNumber:            req.GameNumber,
			Last20PoolCoveragePct: covPct,
			ThinEvidenceWarning:   req.GameNumber >= 4 || (covPct > 0 && covPct < 55.0),
		},
		OurRoster:      make([]PlayerPoolReport, 0, len(ourPlayers)),
		OpponentRoster: make([]PlayerPoolReport, 0, len(oppPlayers)),
	}

	for _, player := range ourPlayers {
		report.OurRoster = append(report.OurRoster, buildPlayerPool(idx, h, player, req.OurTeamID, req.Patch, asOf, refTime, locked, banned, simulated))
	}
	for _, player := range oppPlayers {
		report.OpponentRoster = append(report.OpponentRoster, buildPlayerPool(idx, h, player, req.OpponentTeamID, req.Patch, asOf, refTime, locked, banned, simulated))
	}
	return report, nil
}

func resolvePlayers(idx *griddata.Index, teamID string, explicit []string, asOf time.Time) []griddata.Entity {
	if len(explicit) > 0 {
		out := make([]griddata.Entity, 0, len(explicit))
		for _, id := range explicit {
			trimmed := strings.TrimSpace(id)
			if trimmed == "" {
				continue
			}
			out = append(out, griddata.Entity{ID: trimmed, Name: findPlayerName(idx, trimmed)})
		}
		return out
	}
	if idx == nil || strings.TrimSpace(teamID) == "" {
		return nil
	}
	return idx.LatestRoster(teamID, asOf)
}

func findPlayerName(idx *griddata.Index, playerID string) string {
	if idx == nil {
		return playerID
	}
	for i := len(idx.Series) - 1; i >= 0; i-- {
		for j := len(idx.Series[i].Games) - 1; j >= 0; j-- {
			for _, p := range idx.Series[i].Games[j].Players {
				if p.PlayerID == playerID && p.PlayerName != "" {
					return p.PlayerName
				}
			}
		}
	}
	return playerID
}

func buildPlayerPool(
	idx *griddata.Index,
	h PlayerHistory,
	player griddata.Entity,
	teamID, patch string,
	asOf, refTime time.Time,
	locked, banned, simulated map[string]bool,
) PlayerPoolReport {
	recent := h.Recent(player.ID, asOf)
	name := player.Name
	if name == "" {
		name = findPlayerName(idx, player.ID)
	}
	out := PlayerPoolReport{
		PlayerID:         player.ID,
		PlayerName:       name,
		TeamID:           teamID,
		RecentGamesCount: len(recent),
		EvidenceStatus:   "sufficient",
		Champions:        []ChampionPoolEntry{},
	}
	if len(recent) < 5 {
		out.EvidenceStatus = "thin"
	}

	byChamp := map[string]*ChampionPoolEntry{}
	for _, pick := range recent {
		entry := byChamp[pick.ChampionID]
		if entry == nil {
			champName := pick.ChampionName
			if champName == "" {
				champName = idx.ChampionName(pick.ChampionID)
			}
			status := "open"
			switch {
			case locked[pick.ChampionID]:
				status = "fearless_locked"
			case banned[pick.ChampionID]:
				status = "current_ban"
			case simulated[pick.ChampionID]:
				status = "simulated_lock"
			}
			entry = &ChampionPoolEntry{
				ChampionID:   pick.ChampionID,
				ChampionName: champName,
				Status:       status,
				LastPlayedAt: pick.Played.UTC().Format(time.RFC3339),
				LastPatch:    pick.Patch,
			}
			byChamp[pick.ChampionID] = entry
		}
		entry.RepsLast20++
		if pick.Won {
			entry.WinsLast20++
		}
		days := refTime.Sub(pick.Played).Hours() / 24
		if days < 0 {
			days = 0
		}
		entry.RecencyScore += math.Exp2(-days / 30)
		if patch != "" && pick.Patch == patch {
			entry.SamePatchReps++
		}
		entry.EvidenceGames = append(entry.EvidenceGames, EvidenceGameRef{
			SeriesID:     pick.SeriesID,
			GameID:       pick.GameID,
			GameNumber:   pick.GameNumber,
			Event:        pick.Event,
			Patch:        pick.Patch,
			StartedAt:    pick.Played.UTC().Format(time.RFC3339),
			OpponentName: pick.OpponentName,
			Won:          pick.Won,
		})
	}

	entries := make([]ChampionPoolEntry, 0, len(byChamp))
	var openPracticed []string
	var postSimPracticed int
	var newlyLost []string
	for _, entry := range byChamp {
		entry.RecencyScore = math.Round(entry.RecencyScore*100) / 100
		entries = append(entries, *entry)

		if entry.RepsLast20 >= 2 {
			switch entry.Status {
			case "open":
				openPracticed = append(openPracticed, entry.ChampionName)
				postSimPracticed++
			case "simulated_lock":
				openPracticed = append(openPracticed, entry.ChampionName)
				newlyLost = append(newlyLost, entry.ChampionName)
			}
		}
	}

	slices.SortFunc(entries, func(a, b ChampionPoolEntry) int {
		if a.RecencyScore > b.RecencyScore {
			return -1
		}
		if a.RecencyScore < b.RecencyScore {
			return 1
		}
		if a.RepsLast20 != b.RepsLast20 {
			return b.RepsLast20 - a.RepsLast20
		}
		return strings.Compare(a.ChampionID, b.ChampionID)
	})
	out.Champions = entries
	out.PracticedOpenCount = len(openPracticed)

	if out.EvidenceStatus == "sufficient" && out.PracticedOpenCount <= 1 {
		out.CliffTriggered = true
		if out.PracticedOpenCount == 1 {
			out.CliffSummary = fmt.Sprintf("1 stage-practiced option (≥2 reps) open: %s", openPracticed[0])
		} else {
			out.CliffSummary = "0 stage-practiced options (≥2 reps) open"
		}
	} else if out.EvidenceStatus == "thin" {
		out.CliffSummary = fmt.Sprintf("Thin stage sample (%d/5 min games)", out.RecentGamesCount)
	} else {
		out.CliffSummary = fmt.Sprintf("%d stage-practiced options (≥2 reps) open", out.PracticedOpenCount)
	}

	if len(simulated) > 0 {
		slices.Sort(newlyLost)
		out.AfterSimulation = &SimulationResult{
			PracticedOpenCount: postSimPracticed,
			CliffTriggered:     out.EvidenceStatus == "sufficient" && postSimPracticed <= 1,
			NewlyLostChampions: newlyLost,
		}
	}

	return out
}

func toSet(items []string) map[string]bool {
	out := map[string]bool{}
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out[trimmed] = true
		}
	}
	return out
}
