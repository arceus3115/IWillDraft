package huddle

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"iwilldraft/backend/internal/fearless"
	"iwilldraft/backend/internal/griddata"
)

// BuildHuddleInput supplies all verified series, telemetry, and cohort context needed to assemble a huddle report.
type BuildHuddleInput struct {
	Series            griddata.MatchSeries
	State             griddata.DraftSeries
	Openings          []fearless.Opening
	Performance       []PerformanceGame
	CohortPerformance []PerformanceGame
	History           fearless.PlayerHistory
	Index             *griddata.Index
	UpToGame          int
	LiveParity        *griddata.LiveParityResult
}

// SeriesMeta describes the series header metadata in the huddle payload.
type SeriesMeta struct {
	ID         string            `json:"id"`
	Event      string            `json:"event"`
	Stage      string            `json:"stage"`
	StartedAt  string            `json:"startedAt"`
	Patch      string            `json:"patch"`
	Teams      []griddata.Entity `json:"teams"`
	TotalGames int               `json:"totalGames"`
}

// OpenerJunction captures the first pick and reply pair for a game.
type OpenerJunction struct {
	FirstPick        griddata.Entity    `json:"firstPick"`
	FirstPickMapSide string             `json:"firstPickMapSide"`
	ReplyPair        [2]griddata.Entity `json:"replyPair"`
}

// PoolCliffTransition reports a player dropping to <=1 stage-practiced option after a game's locks.
type PoolCliffTransition struct {
	PlayerID           string   `json:"playerId"`
	PlayerName         string   `json:"playerName"`
	TeamID             string   `json:"teamId"`
	PracticedBefore    int      `json:"practicedBefore"`
	PracticedAfter     int      `json:"practicedAfter"`
	LostChampions      []string `json:"lostChampions"`
	RemainingPracticed []string `json:"remainingPracticed"`
}

// GoldAt15Report holds bilateral GD@15 data.
type GoldAt15Report struct {
	Available    bool   `json:"available"`
	ClockSec     int    `json:"clockSec,omitempty"`
	ClockLabel   string `json:"clockLabel,omitempty"`
	BlueMinusRed int    `json:"blueMinusRed,omitempty"`
}

// FirstDragonReport holds reconciled first-dragon data.
type FirstDragonReport struct {
	Verified   bool   `json:"verified"`
	ClockSec   int    `json:"clockSec,omitempty"`
	ClockLabel string `json:"clockLabel,omitempty"`
	TeamID     string `json:"teamId,omitempty"`
	TeamName   string `json:"teamName,omitempty"`
}

// PostDragonSwingReport holds the 2-minute gold swing around first dragon.
type PostDragonSwingReport struct {
	Available        bool   `json:"available"`
	BeforeClockSec   int    `json:"beforeClockSec,omitempty"`
	BeforeClockLabel string `json:"beforeClockLabel,omitempty"`
	AfterClockSec    int    `json:"afterClockSec,omitempty"`
	AfterClockLabel  string `json:"afterClockLabel,omitempty"`
	BlueBefore       int    `json:"blueBefore,omitempty"`
	BlueAfter        int    `json:"blueAfter,omitempty"`
	BlueSwing        int    `json:"blueSwing,omitempty"`
}

// ReviewWindowReport identifies a timestamped early-game VOD window worth inspecting in the huddle.
type ReviewWindowReport struct {
	Flagged         bool   `json:"flagged"`
	StartClockSec   int    `json:"startClockSec,omitempty"`
	StartClockLabel string `json:"startClockLabel,omitempty"`
	EndClockSec     int    `json:"endClockSec,omitempty"`
	EndClockLabel   string `json:"endClockLabel,omitempty"`
	FocusTeamID     string `json:"focusTeamId,omitempty"`
	GoldStart       int    `json:"goldStart,omitempty"`
	GoldEnd         int    `json:"goldEnd,omitempty"`
	GoldSwing       int    `json:"goldSwing,omitempty"`
	Headline        string `json:"headline,omitempty"`
}

// EarlyGameplayReport bundles verified early-game metrics and any flagged review window.
type EarlyGameplayReport struct {
	GDAt15          GoldAt15Report        `json:"gdAt15"`
	FirstDragon     FirstDragonReport     `json:"firstDragon"`
	PostDragonSwing PostDragonSwingReport `json:"postDragonSwing"`
	ReviewWindow    ReviewWindowReport    `json:"reviewWindow"`
}

// HuddleGameReport summarizes one completed game inside a series huddle.
type HuddleGameReport struct {
	GameNumber           int                    `json:"gameNumber"`
	GameID               string                 `json:"gameId"`
	WinnerTeamID         string                 `json:"winnerTeamId"`
	BlueTeamID           string                 `json:"blueTeamId"`
	RedTeamID            string                 `json:"redTeamId"`
	FirstPickTeamID      string                 `json:"firstPickTeamId"`
	FirstPickMapSide     string                 `json:"firstPickMapSide"`
	EnteringLockedCount  int                    `json:"enteringLockedCount"`
	DraftActions         []griddata.DraftAction `json:"draftActions"`
	OpenerJunction       *OpenerJunction        `json:"openerJunction,omitempty"`
	NewlyLockedChampions []griddata.Entity      `json:"newlyLockedChampions"`
	PoolCliffTransitions []PoolCliffTransition  `json:"poolCliffTransitions"`
	EarlyGameplay        EarlyGameplayReport    `json:"earlyGameplay"`
}

// WinRatio represents a numerator/denominator rate.
type WinRatio struct {
	Wins  int `json:"wins"`
	Total int `json:"total"`
}

// TeamEarlyContext summarizes how reliably each team converted first dragon into a +1k GD@15 lead.
type TeamEarlyContext struct {
	TeamID                   string   `json:"teamId"`
	TeamName                 string   `json:"teamName"`
	WithFirstDragonLead1k    WinRatio `json:"withFirstDragonLead1k"`
	WithoutFirstDragonLead1k WinRatio `json:"withoutFirstDragonLead1k"`
}

// SeriesHuddleReport is the response payload for GET /api/series/{seriesId}/huddle.
type SeriesHuddleReport struct {
	Series                        SeriesMeta                 `json:"series"`
	LiveParity                    *griddata.LiveParityResult `json:"liveParity,omitempty"`
	CumulativeLockedAfterUpToGame []griddata.Entity          `json:"cumulativeLockedAfterUpToGame"`
	Games                         []HuddleGameReport         `json:"games"`
	TeamEarlyContext              []TeamEarlyContext         `json:"teamEarlyContext"`
}

// BuildSeriesHuddle constructs the Fearless progression, pool-cliff deltas, and timestamped early-game
// review windows for a series up to UpToGame.
func BuildSeriesHuddle(input BuildHuddleInput) (SeriesHuddleReport, error) {
	totalGames := len(input.Series.Games)
	if totalGames == 0 || len(input.State.Games) != totalGames {
		return SeriesHuddleReport{}, fmt.Errorf("series %s lacks aligned game records", input.Series.ID)
	}
	if input.UpToGame < 0 {
		return SeriesHuddleReport{}, fmt.Errorf("upToGame must be non-negative")
	}
	upTo := input.UpToGame
	if upTo == 0 || upTo > totalGames {
		upTo = totalGames
	}

	teams := seriesTeams(input.State.Games[0], input.Index)
	report := SeriesHuddleReport{
		Series: SeriesMeta{
			ID:         input.Series.ID,
			Event:      input.Series.Event,
			Stage:      input.Series.Stage,
			StartedAt:  input.Series.Start.UTC().Format(time.RFC3339),
			Patch:      input.Series.Games[0].Patch,
			Teams:      teams,
			TotalGames: totalGames,
		},
		LiveParity: input.LiveParity,
		Games:      make([]HuddleGameReport, 0, upTo),
	}

	openingByGame := map[int]fearless.Opening{}
	for _, o := range input.Openings {
		openingByGame[o.Game] = o
	}
	perfByGame := map[int]PerformanceGame{}
	for _, p := range input.Performance {
		perfByGame[p.Number] = p
	}

	locked := map[string]bool{}
	var cumulative []griddata.Entity
	for i := 0; i < upTo; i++ {
		indexGame := input.Series.Games[i]
		draftGame := input.State.Games[i]

		blueTeamID, redTeamID := "", ""
		for _, t := range draftGame.Teams {
			switch t.Side {
			case "blue":
				blueTeamID = t.ID
			case "red":
				redTeamID = t.ID
			}
		}

		after := map[string]bool{}
		for id := range locked {
			after[id] = true
		}
		var newlyLocked []griddata.Entity
		for _, action := range draftGame.Actions {
			if action.Kind == "pick" && action.Champion.ID != "" {
				after[action.Champion.ID] = true
				name := action.Champion.Name
				if name == "" {
					name = input.Index.ChampionName(action.Champion.ID)
				}
				ent := griddata.Entity{ID: action.Champion.ID, Name: name}
				newlyLocked = append(newlyLocked, ent)
				cumulative = append(cumulative, ent)
			}
		}

		firstPickTeamID, firstPickMapSide := "", ""
		var junction *OpenerJunction
		if op, ok := openingByGame[draftGame.Number]; ok {
			firstPickTeamID = op.FirstTeamID
			firstPickMapSide = op.FirstSide
			junction = &OpenerJunction{
				FirstPick:        op.FirstChampion,
				FirstPickMapSide: op.FirstSide,
				ReplyPair:        op.Reply,
			}
		} else if len(draftGame.Actions) > 6 && draftGame.Actions[6].Kind == "pick" {
			firstPickTeamID = draftGame.Actions[6].Drafter.ID
			if firstPickTeamID == redTeamID {
				firstPickMapSide = "red"
			} else if firstPickTeamID == blueTeamID {
				firstPickMapSide = "blue"
			}
		}

		cliffs := computePoolCliffTransitions(indexGame, input.Series.Start, input.History, locked, after)
		early := buildEarlyGameplayReport(perfByGame[draftGame.Number], input.Index)

		report.Games = append(report.Games, HuddleGameReport{
			GameNumber:           draftGame.Number,
			GameID:               draftGame.ID,
			WinnerTeamID:         indexGame.WinnerTeamID,
			BlueTeamID:           blueTeamID,
			RedTeamID:            redTeamID,
			FirstPickTeamID:      firstPickTeamID,
			FirstPickMapSide:     firstPickMapSide,
			EnteringLockedCount:  len(locked),
			DraftActions:         draftGame.Actions,
			OpenerJunction:       junction,
			NewlyLockedChampions: newlyLocked,
			PoolCliffTransitions: cliffs,
			EarlyGameplay:        early,
		})
		locked = after
	}

	report.CumulativeLockedAfterUpToGame = cumulative
	for _, team := range teams {
		report.TeamEarlyContext = append(report.TeamEarlyContext, buildTeamEarlyContext(input.CohortPerformance, input.Series, team))
	}
	return report, nil
}

func seriesTeams(game griddata.DraftGame, idx *griddata.Index) []griddata.Entity {
	out := make([]griddata.Entity, 0, len(game.Teams))
	for _, t := range game.Teams {
		name := t.Name
		if name == "" {
			name = idx.TeamName(t.ID)
		}
		out = append(out, griddata.Entity{ID: t.ID, Name: name})
	}
	return out
}

func computePoolCliffTransitions(
	game griddata.MatchGame,
	seriesStart time.Time,
	h fearless.PlayerHistory,
	lockedBefore, lockedAfter map[string]bool,
) []PoolCliffTransition {
	transitions := []PoolCliffTransition{}
	if h == nil {
		return transitions
	}
	for _, player := range game.Players {
		recent := h.Recent(player.PlayerID, seriesStart)
		if len(recent) < 5 {
			continue
		}
		counts := map[string]int{}
		for _, pick := range recent {
			counts[pick.ChampionID]++
		}
		var lost, open []string
		seenChamp := map[string]bool{}
		for _, pick := range recent {
			if seenChamp[pick.ChampionID] || lockedBefore[pick.ChampionID] || counts[pick.ChampionID] < 2 {
				continue
			}
			seenChamp[pick.ChampionID] = true
			name := pick.ChampionName
			if name == "" {
				name = pick.ChampionID
			}
			if lockedAfter[pick.ChampionID] {
				lost = append(lost, name)
			} else {
				open = append(open, name)
			}
		}
		if len(lost) > 0 && len(open) <= 1 {
			slices.Sort(lost)
			slices.Sort(open)
			if open == nil {
				open = []string{}
			}
			transitions = append(transitions, PoolCliffTransition{
				PlayerID:           player.PlayerID,
				PlayerName:         player.PlayerName,
				TeamID:             player.TeamID,
				PracticedBefore:    len(lost) + len(open),
				PracticedAfter:     len(open),
				LostChampions:      lost,
				RemainingPracticed: open,
			})
		}
	}
	return transitions
}

func buildEarlyGameplayReport(perf PerformanceGame, idx *griddata.Index) EarlyGameplayReport {
	out := EarlyGameplayReport{}
	if perf.At15.Gold != nil {
		out.GDAt15 = GoldAt15Report{
			Available:    true,
			ClockSec:     perf.At15.Second,
			ClockLabel:   MatchClock(perf.At15.Second),
			BlueMinusRed: perf.BlueGold(perf.At15),
		}
	}
	if perf.DragonVerified && perf.FirstDragon.Team != "" {
		takerName := resolvePerfTeamName(perf, idx, perf.FirstDragon.Team)
		out.FirstDragon = FirstDragonReport{
			Verified:   true,
			ClockSec:   perf.FirstDragon.Second,
			ClockLabel: MatchClock(perf.FirstDragon.Second),
			TeamID:     perf.FirstDragon.Team,
			TeamName:   takerName,
		}
	}
	if perf.DragonVerified && perf.BeforeDragon.Gold != nil && perf.AfterDragon.Gold != nil {
		before := perf.BlueGold(perf.BeforeDragon)
		after := perf.BlueGold(perf.AfterDragon)
		out.PostDragonSwing = PostDragonSwingReport{
			Available:        true,
			BeforeClockSec:   perf.BeforeDragon.Second,
			BeforeClockLabel: MatchClock(perf.BeforeDragon.Second),
			AfterClockSec:    perf.AfterDragon.Second,
			AfterClockLabel:  MatchClock(perf.AfterDragon.Second),
			BlueBefore:       before,
			BlueAfter:        after,
			BlueSwing:        after - before,
		}
	}

	out.ReviewWindow = computeReviewWindow(perf, out, idx)
	return out
}

func computeReviewWindow(perf PerformanceGame, early EarlyGameplayReport, idx *griddata.Index) ReviewWindowReport {
	// Rule 1: First dragon verified + post-dragon frame + GD@15 -> check collapse from post-dragon to 15:00.
	if early.FirstDragon.Verified && early.PostDragonSwing.Available && early.GDAt15.Available {
		taker := early.FirstDragon.TeamID
		takerAfter := teamPerspectiveGold(perf, perf.AfterDragon, taker)
		takerAt15 := teamPerspectiveGold(perf, perf.At15, taker)
		swing := takerAt15 - takerAfter
		if swing <= -1500 {
			startLabel := early.PostDragonSwing.AfterClockLabel
			endLabel := early.GDAt15.ClockLabel
			return ReviewWindowReport{
				Flagged:         true,
				StartClockSec:   early.PostDragonSwing.AfterClockSec,
				StartClockLabel: startLabel,
				EndClockSec:     early.GDAt15.ClockSec,
				EndClockLabel:   endLabel,
				FocusTeamID:     taker,
				GoldStart:       takerAfter,
				GoldEnd:         takerAt15,
				GoldSwing:       swing,
				Headline: fmt.Sprintf("%s took 1st Dragon at %s (%+d at %s), then lost %dg by %s — review %s–%s.",
					early.FirstDragon.TeamName, early.FirstDragon.ClockLabel, takerAfter, startLabel, -swing, endLabel, startLabel, endLabel),
			}
		}
	}

	// Rule 2: Immediate post-dragon 2-minute swing >= 1,500g.
	if early.FirstDragon.Verified && early.PostDragonSwing.Available {
		blueSwing := early.PostDragonSwing.BlueSwing
		if blueSwing >= 1500 || blueSwing <= -1500 {
			focusTeam := perf.Blue
			goldStart := early.PostDragonSwing.BlueBefore
			goldEnd := early.PostDragonSwing.BlueAfter
			swing := blueSwing
			if blueSwing > 0 {
				focusTeam = perf.Red
				goldStart = -goldStart
				goldEnd = -goldEnd
				swing = -swing
			}
			focusName := resolvePerfTeamName(perf, idx, focusTeam)
			return ReviewWindowReport{
				Flagged:         true,
				StartClockSec:   early.PostDragonSwing.BeforeClockSec,
				StartClockLabel: early.PostDragonSwing.BeforeClockLabel,
				EndClockSec:     early.PostDragonSwing.AfterClockSec,
				EndClockLabel:   early.PostDragonSwing.AfterClockLabel,
				FocusTeamID:     focusTeam,
				GoldStart:       goldStart,
				GoldEnd:         goldEnd,
				GoldSwing:       swing,
				Headline: fmt.Sprintf("%s swung %dg (%+d → %+d) around 1st Dragon — review %s–%s.",
					focusName, -swing, goldStart, goldEnd, early.PostDragonSwing.BeforeClockLabel, early.PostDragonSwing.AfterClockLabel),
			}
		}
	}

	// Rule 3: Large GD@15 (>= 2,000g deficit) without verified dragon swing trigger.
	if early.GDAt15.Available {
		gd := early.GDAt15.BlueMinusRed
		if gd >= 2000 || gd <= -2000 {
			focusTeam := perf.Blue
			deficit := gd
			if gd > 0 {
				focusTeam = perf.Red
				deficit = -gd
			}
			focusName := resolvePerfTeamName(perf, idx, focusTeam)
			return ReviewWindowReport{
				Flagged:         true,
				StartClockSec:   0,
				StartClockLabel: "0:00",
				EndClockSec:     early.GDAt15.ClockSec,
				EndClockLabel:   early.GDAt15.ClockLabel,
				FocusTeamID:     focusTeam,
				GoldStart:       0,
				GoldEnd:         deficit,
				GoldSwing:       deficit,
				Headline: fmt.Sprintf("%s trailed %+dg at %s — review 0:00–%s.",
					focusName, deficit, early.GDAt15.ClockLabel, early.GDAt15.ClockLabel),
			}
		}
	}

	return ReviewWindowReport{}
}

func teamPerspectiveGold(perf PerformanceGame, frame GoldFrame, teamID string) int {
	gap := perf.BlueGold(frame)
	if teamID == perf.Red {
		return -gap
	}
	return gap
}

func resolvePerfTeamName(perf PerformanceGame, idx *griddata.Index, teamID string) string {
	switch teamID {
	case perf.Blue:
		if strings.TrimSpace(perf.BlueName) != "" {
			return perf.BlueName
		}
	case perf.Red:
		if strings.TrimSpace(perf.RedName) != "" {
			return perf.RedName
		}
	}
	return idx.TeamName(teamID)
}

func buildTeamEarlyContext(cohort []PerformanceGame, target griddata.MatchSeries, team griddata.Entity) TeamEarlyContext {
	ctx := TeamEarlyContext{
		TeamID:   team.ID,
		TeamName: team.Name,
	}
	for _, old := range cohort {
		if !old.Eligible() ||
			!old.Series.LastGame.Add(fearless.HistoryLag).Before(target.Start) ||
			target.Start.Sub(old.Series.Start) > 120*24*time.Hour ||
			(old.Blue != team.ID && old.Red != team.ID) {
			continue
		}
		gap := teamPerspectiveGold(old, old.At15, team.ID)
		if old.FirstDragon.Team == team.ID && old.FirstDragon.Second <= Minute15 {
			ctx.WithFirstDragonLead1k.Total++
			if gap >= 1000 {
				ctx.WithFirstDragonLead1k.Wins++
			}
		} else {
			ctx.WithoutFirstDragonLead1k.Total++
			if gap >= 1000 {
				ctx.WithoutFirstDragonLead1k.Wins++
			}
		}
	}
	return ctx
}
