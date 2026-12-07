package fearless

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"iwilldraft/backend/internal/griddata"
)

// Opening records one game's verified Phase-1 first-pick -> reply-pair junction.
type Opening struct {
	Series            griddata.MatchSeries
	Game              int
	GameID            string
	Patch             string
	BlueTeamID        string
	RedTeamID         string
	RespondingTeamID  string
	RespondingMapSide string
	FirstTeamID       string
	FirstChampion     griddata.Entity
	FirstSide         string // "blue" or "red" (map side of the first-pick drafter)
	Reply             [2]griddata.Entity
	WinnerTeamID      string
	Unavailable       map[string]bool // prior Fearless locks + current 6 P1 bans + first pick
}

// ExtractOrderedOpenings validates all 20 ordered draft actions per game in a series, decouples
// First Selection from map side, and keeps per-game bans scoped to that game only.
func ExtractOrderedOpenings(series griddata.MatchSeries, state griddata.DraftSeries) ([]Opening, error) {
	if len(state.Games) != len(series.Games) {
		return nil, fmt.Errorf("series %s game count mismatch (%d vs %d)", series.ID, len(state.Games), len(series.Games))
	}
	locked := map[string]bool{}
	out := make([]Opening, 0, len(state.Games))
	for i, game := range state.Games {
		indexGame := series.Games[i]
		if game.ID != indexGame.ID || game.Number != indexGame.Number || !game.Finished {
			return nil, fmt.Errorf("game %d differs from the index", indexGame.Number)
		}
		blue, red := "", ""
		for _, team := range game.Teams {
			switch team.Side {
			case "blue":
				blue = team.ID
			case "red":
				red = team.ID
			}
		}
		if blue == "" || red == "" || blue == red || len(game.Actions) != 20 {
			return nil, fmt.Errorf("game %d lacks sides or the 20 Phase 1 and 2 actions", game.Number)
		}

		current := Opening{
			Series:       series,
			Game:         game.Number,
			GameID:       game.ID,
			Patch:        indexGame.Patch,
			BlueTeamID:   blue,
			RedTeamID:    red,
			WinnerTeamID: indexGame.WinnerTeamID,
			Unavailable:  map[string]bool{},
		}
		for id := range locked {
			current.Unavailable[id] = true
		}

		indexPicks := map[string]string{}
		for _, p := range indexGame.Players {
			indexPicks[p.ChampionID] = p.TeamID
		}

		picks := map[string]bool{}
		for j, action := range game.Actions {
			champion, team := action.Champion.ID, action.Drafter.ID
			if int(action.Number) != j+1 || (team != red && team != blue) {
				return nil, fmt.Errorf("game %d action %d has an invalid sequence or side", game.Number, j+1)
			}
			if action.Kind == "ban" {
				if j < 6 && champion != "" {
					current.Unavailable[champion] = true
				}
				continue
			}
			if action.Kind != "pick" || indexPicks[champion] != team || locked[champion] || picks[champion] {
				return nil, fmt.Errorf("game %d action %d disagrees with completed picks", game.Number, j+1)
			}
			picks[champion] = true
		}
		for _, action := range game.Actions[:6] {
			if action.Kind != "ban" {
				return nil, fmt.Errorf("game %d lacks six opening bans", game.Number)
			}
		}

		first, reply1, reply2 := game.Actions[6], game.Actions[7], game.Actions[8]
		if len(picks) != 10 || first.Kind != "pick" || reply1.Kind != "pick" || reply2.Kind != "pick" ||
			reply1.Drafter.ID != reply2.Drafter.ID || first.Drafter.ID == reply1.Drafter.ID {
			return nil, fmt.Errorf("game %d lacks a valid first-pick -> reply-pair junction", game.Number)
		}

		current.FirstTeamID = first.Drafter.ID
		current.FirstChampion = first.Champion
		current.RespondingTeamID = reply1.Drafter.ID
		current.Reply = [2]griddata.Entity{reply1.Champion, reply2.Champion}
		if first.Drafter.ID == red {
			current.FirstSide = "red"
			current.RespondingMapSide = "blue"
		} else {
			current.FirstSide = "blue"
			current.RespondingMapSide = "red"
		}

		current.Unavailable[current.FirstChampion.ID] = true
		if current.Unavailable[reply1.Champion.ID] || current.Unavailable[reply2.Champion.ID] {
			return nil, fmt.Errorf("game %d response conflicts with a prior lock, ban or pick", game.Number)
		}

		out = append(out, current)
		for champion := range picks {
			locked[champion] = true
		}
	}
	return out, nil
}

// OpeningRequest configures First-Selection-aware Phase-1 conditional scouting.
type OpeningRequest struct {
	RespondingTeamID  string   `json:"respondingTeamId"`
	EventPrefix       string   `json:"eventPrefix"`
	Year              int      `json:"year"`
	AsOf              string   `json:"asOf"`
	MapSide           string   `json:"mapSide"`       // "any" | "blue" | "red" (responding team's map side)
	FirstPickSide     string   `json:"firstPickSide"` // "any" | "blue" | "red" (first-pick drafter's map side)
	OpenerChampionID  string   `json:"openerChampionId"`
	LockedChampionIDs []string `json:"lockedChampionIds"`
	BannedChampionIDs []string `json:"bannedChampionIds"`
}

// CohortSummary reports verified ordered-draft coverage and First Selection side split.
type CohortSummary struct {
	EventPrefix               string `json:"eventPrefix"`
	Year                      int    `json:"year"`
	VerifiedSeries            int    `json:"verifiedSeries"`
	VerifiedGames             int    `json:"verifiedGames"`
	RedMapSideFirstPickGames  int    `json:"redMapSideFirstPickGames"`
	BlueMapSideFirstPickGames int    `json:"blueMapSideFirstPickGames"`
}

// TeamSelectionProfile summarizes how often the scouted team picks first vs responds by map side.
type TeamSelectionProfile struct {
	TeamID                 string `json:"teamId"`
	TeamName               string `json:"teamName"`
	TotalVerifiedGames     int    `json:"totalVerifiedGames"`
	FirstPickGames         int    `json:"firstPickGames"`
	RespondingGames        int    `json:"respondingGames"`
	RedSideFirstPickGames  int    `json:"redSideFirstPickGames"`
	BlueSideFirstPickGames int    `json:"blueSideFirstPickGames"`
}

// OpenerOption summarizes a Phase-1 first-pick champion across the filtered cohort.
type OpenerOption struct {
	Champion          griddata.Entity `json:"champion"`
	LeagueCount       int             `json:"leagueCount"`
	VsTeamCount       int             `json:"vsTeamCount"`
	RedFirstPickCount int             `json:"redFirstPickCount"`
	LegalNow          bool            `json:"legalNow"`
}

// ShortlistEntry scores a single legal reply champion using the shrunk league/team/opener model.
type ShortlistEntry struct {
	Champion               griddata.Entity `json:"champion"`
	CombinedScore          float64         `json:"combinedScore"`
	TeamReplyCount         int             `json:"teamReplyCount"`
	LeagueOpenerReplyCount int             `json:"leagueOpenerReplyCount"`
	LeagueBaseCount        int             `json:"leagueBaseCount"`
}

// ObservedPair summarizes an exact R1/R2 (or B1/B2) reply pair seen against the selected opener.
type ObservedPair struct {
	Pair          [2]griddata.Entity `json:"pair"`
	Count         int                `json:"count"`
	TeamCount     int                `json:"teamCount"`
	LegalNow      bool               `json:"legalNow"`
	BlockedBy     []string           `json:"blockedBy"`
	EvidenceGames []EvidenceGameRef  `json:"evidenceGames"`
}

// SelectedOpenerReport holds the conditional reply shortlist and exact reply pairs for an opener.
type SelectedOpenerReport struct {
	Champion          griddata.Entity  `json:"champion"`
	LeagueOpenerCount int              `json:"leagueOpenerCount"`
	TeamHistoryGames  int              `json:"teamHistoryGames"`
	EvidenceStatus    string           `json:"evidenceStatus"`
	Shortlist         []ShortlistEntry `json:"shortlist"`
	ObservedPairs     []ObservedPair   `json:"observedPairs"`
}

// OpeningReport is the response payload for POST /api/scouting/openings.
type OpeningReport struct {
	Cohort               CohortSummary         `json:"cohort"`
	TeamSelectionProfile TeamSelectionProfile  `json:"teamSelectionProfile"`
	Openers              []OpenerOption        `json:"openers"`
	SelectedOpener       *SelectedOpenerReport `json:"selectedOpener,omitempty"`
}

// AnalyzeOpenings computes First-Selection-aware conditional opening distributions and legal reply pairs.
func AnalyzeOpenings(openings []Opening, idx *griddata.Index, req OpeningRequest) (OpeningReport, error) {
	mapSide := strings.ToLower(strings.TrimSpace(req.MapSide))
	if mapSide == "" {
		mapSide = "any"
	}
	firstPickSide := strings.ToLower(strings.TrimSpace(req.FirstPickSide))
	if firstPickSide == "" {
		firstPickSide = "any"
	}
	if !slices.Contains([]string{"any", "blue", "red"}, mapSide) || !slices.Contains([]string{"any", "blue", "red"}, firstPickSide) {
		return OpeningReport{}, fmt.Errorf("mapSide and firstPickSide must be one of any, blue, red")
	}

	var asOf time.Time
	if strings.TrimSpace(req.AsOf) != "" {
		parsed, err := time.Parse(time.RFC3339, req.AsOf)
		if err != nil {
			return OpeningReport{}, fmt.Errorf("invalid asOf timestamp: %w", err)
		}
		asOf = parsed.UTC()
	}

	locked := toSet(req.LockedChampionIDs)
	banned := toSet(req.BannedChampionIDs)
	unavailable := map[string]bool{}
	for id := range locked {
		unavailable[id] = true
	}
	for id := range banned {
		unavailable[id] = true
	}
	if req.OpenerChampionID != "" {
		unavailable[req.OpenerChampionID] = true
	}

	var cohortRows []Opening
	seriesSet := map[string]bool{}
	cohort := CohortSummary{
		EventPrefix: req.EventPrefix,
		Year:        req.Year,
	}
	profile := TeamSelectionProfile{
		TeamID:   req.RespondingTeamID,
		TeamName: idx.TeamName(req.RespondingTeamID),
	}

	for _, o := range openings {
		if req.EventPrefix != "" && !strings.HasPrefix(o.Series.Event, req.EventPrefix) {
			continue
		}
		if req.Year > 0 && o.Series.Start.Year() != req.Year {
			continue
		}
		if !asOf.IsZero() {
			if !o.Series.LastGame.Add(HistoryLag).Before(asOf) || asOf.Sub(o.Series.Start) > 120*24*time.Hour {
				continue
			}
		}
		cohortRows = append(cohortRows, o)
		seriesSet[o.Series.ID] = true
		cohort.VerifiedGames++
		if o.FirstSide == "red" {
			cohort.RedMapSideFirstPickGames++
		} else {
			cohort.BlueMapSideFirstPickGames++
		}
		if req.RespondingTeamID != "" {
			if o.FirstTeamID == req.RespondingTeamID {
				profile.TotalVerifiedGames++
				profile.FirstPickGames++
				if o.FirstSide == "red" {
					profile.RedSideFirstPickGames++
				} else {
					profile.BlueSideFirstPickGames++
				}
			} else if o.RespondingTeamID == req.RespondingTeamID {
				profile.TotalVerifiedGames++
				profile.RespondingGames++
			}
		}
	}
	cohort.VerifiedSeries = len(seriesSet)

	var filtered []Opening
	for _, o := range cohortRows {
		if mapSide != "any" && o.RespondingMapSide != mapSide {
			continue
		}
		if firstPickSide != "any" && o.FirstSide != firstPickSide {
			continue
		}
		filtered = append(filtered, o)
	}

	openerMap := map[string]*OpenerOption{}
	for _, o := range filtered {
		opt := openerMap[o.FirstChampion.ID]
		if opt == nil {
			champ := o.FirstChampion
			if champ.Name == "" {
				champ.Name = idx.ChampionName(champ.ID)
			}
			opt = &OpenerOption{
				Champion: champ,
				LegalNow: !locked[champ.ID] && !banned[champ.ID],
			}
			openerMap[champ.ID] = opt
		}
		opt.LeagueCount++
		if req.RespondingTeamID != "" && o.RespondingTeamID == req.RespondingTeamID {
			opt.VsTeamCount++
		}
		if o.FirstSide == "red" {
			opt.RedFirstPickCount++
		}
	}

	openers := make([]OpenerOption, 0, len(openerMap))
	for _, opt := range openerMap {
		openers = append(openers, *opt)
	}
	slices.SortFunc(openers, func(a, b OpenerOption) int {
		if a.LeagueCount != b.LeagueCount {
			return b.LeagueCount - a.LeagueCount
		}
		if a.VsTeamCount != b.VsTeamCount {
			return b.VsTeamCount - a.VsTeamCount
		}
		return strings.Compare(a.Champion.ID, b.Champion.ID)
	})

	report := OpeningReport{
		Cohort:               cohort,
		TeamSelectionProfile: profile,
		Openers:              openers,
	}

	if strings.TrimSpace(req.OpenerChampionID) != "" {
		selected := buildSelectedOpener(filtered, idx, req.RespondingTeamID, req.OpenerChampionID, unavailable)
		report.SelectedOpener = &selected
	}

	return report, nil
}

func buildSelectedOpener(
	rows []Opening,
	idx *griddata.Index,
	respondingTeamID, openerID string,
	unavailable map[string]bool,
) SelectedOpenerReport {
	champNames := map[string]string{}
	leagueCounts := map[string]int{}
	teamCounts := map[string]int{}
	openerCounts := map[string]int{}
	var leagueN, teamN, openerN int

	type pairKey struct{ a, b string }
	pairMap := map[pairKey]*ObservedPair{}

	for _, o := range rows {
		leagueN++
		for _, pick := range o.Reply {
			leagueCounts[pick.ID]++
			if pick.Name != "" {
				champNames[pick.ID] = pick.Name
			}
		}
		isTeam := respondingTeamID != "" && o.RespondingTeamID == respondingTeamID
		if isTeam {
			teamN++
			for _, pick := range o.Reply {
				teamCounts[pick.ID]++
			}
		}
		if o.FirstChampion.ID == openerID {
			openerN++
			if o.FirstChampion.Name != "" {
				champNames[openerID] = o.FirstChampion.Name
			}
			for _, pick := range o.Reply {
				openerCounts[pick.ID]++
			}
			first, second := o.Reply[0], o.Reply[1]
			if first.ID > second.ID {
				first, second = second, first
			}
			key := pairKey{first.ID, second.ID}
			pair := pairMap[key]
			if pair == nil {
				if first.Name == "" {
					first.Name = idx.ChampionName(first.ID)
				}
				if second.Name == "" {
					second.Name = idx.ChampionName(second.ID)
				}
				var blockedBy []string
				if unavailable[first.ID] {
					blockedBy = append(blockedBy, first.ID)
				}
				if unavailable[second.ID] {
					blockedBy = append(blockedBy, second.ID)
				}
				pair = &ObservedPair{
					Pair:      [2]griddata.Entity{first, second},
					LegalNow:  len(blockedBy) == 0,
					BlockedBy: blockedBy,
				}
				pairMap[key] = pair
			}
			pair.Count++
			if isTeam {
				pair.TeamCount++
			}
			pair.EvidenceGames = append(pair.EvidenceGames, EvidenceGameRef{
				SeriesID:     o.Series.ID,
				GameID:       o.GameID,
				GameNumber:   o.Game,
				Event:        o.Series.Event,
				Patch:        o.Patch,
				StartedAt:    o.Series.Start.UTC().Format(time.RFC3339),
				OpponentName: idx.TeamName(o.FirstTeamID),
				Won:          o.WinnerTeamID != "" && o.WinnerTeamID == o.RespondingTeamID,
			})
		}
	}

	shortlist := make([]ShortlistEntry, 0, len(leagueCounts))
	if leagueN > 0 {
		for id, lCount := range leagueCounts {
			if unavailable[id] {
				continue
			}
			leagueRate := float64(lCount) / float64(leagueN)
			local := (float64(teamCounts[id]) + 8*leagueRate) / float64(teamN+8)
			combined := (float64(openerCounts[id]) + 12*local) / float64(openerN+12)
			name := champNames[id]
			if name == "" {
				name = idx.ChampionName(id)
			}
			shortlist = append(shortlist, ShortlistEntry{
				Champion:               griddata.Entity{ID: id, Name: name},
				CombinedScore:          math.Round(combined*1000) / 1000,
				TeamReplyCount:         teamCounts[id],
				LeagueOpenerReplyCount: openerCounts[id],
				LeagueBaseCount:        lCount,
			})
		}
		slices.SortFunc(shortlist, func(a, b ShortlistEntry) int {
			if a.CombinedScore > b.CombinedScore {
				return -1
			}
			if a.CombinedScore < b.CombinedScore {
				return 1
			}
			return strings.Compare(a.Champion.ID, b.Champion.ID)
		})
	}

	pairs := make([]ObservedPair, 0, len(pairMap))
	for _, p := range pairMap {
		pairs = append(pairs, *p)
	}
	slices.SortFunc(pairs, func(a, b ObservedPair) int {
		if a.TeamCount != b.TeamCount {
			return b.TeamCount - a.TeamCount
		}
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		if c := strings.Compare(a.Pair[0].ID, b.Pair[0].ID); c != 0 {
			return c
		}
		return strings.Compare(a.Pair[1].ID, b.Pair[1].ID)
	})

	status := "sufficient"
	if teamN == 0 {
		status = "insufficient"
	} else if openerN < 5 {
		status = "limited"
	}

	openerName := champNames[openerID]
	if openerName == "" {
		openerName = idx.ChampionName(openerID)
	}

	return SelectedOpenerReport{
		Champion:          griddata.Entity{ID: openerID, Name: openerName},
		LeagueOpenerCount: openerN,
		TeamHistoryGames:  teamN,
		EvidenceStatus:    status,
		Shortlist:         shortlist,
		ObservedPairs:     pairs,
	}
}
