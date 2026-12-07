package huddle

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"iwilldraft/backend/internal/fearless"
	"iwilldraft/backend/internal/griddata"
)

func TestBuildSeriesHuddleFearlessProgressionCliffsAndReviewWindow(t *testing.T) {
	seriesStart := time.Date(2026, 5, 23, 20, 0, 0, 0, time.UTC)

	// Build 5 prior games for APA so he has 2 practiced options: TwistedFate (x2) and Orianna (x3).
	var prior []griddata.MatchSeries
	for i := 0; i < 5; i++ {
		champ := "Orianna"
		if i < 2 {
			champ = "TwistedFate"
		}
		played := seriesStart.Add(-time.Duration(i+1) * 24 * time.Hour)
		prior = append(prior, griddata.MatchSeries{
			ID:       fmt.Sprintf("hist-%d", i),
			Start:    played,
			LastGame: played,
			Games: []griddata.MatchGame{{
				ID:           fmt.Sprintf("hg-%d", i),
				Number:       1,
				Patch:        "16.9",
				WinnerTeamID: "t2",
				Started:      played,
				Players: []griddata.Appearance{
					{PlayerID: "apa", PlayerName: "APA", ChampionID: champ, ChampionName: champ, TeamID: "t2"},
				},
			}},
		})
	}
	history := fearless.BuildPlayerHistory(prior)

	// Build a 5-game Bo5 series where TwistedFate is picked in Game 3, triggering APA's cliff to Orianna.
	series := griddata.MatchSeries{
		ID:       "2953533",
		Event:    "LCS - Split 2 2026",
		Stage:    "Playoffs",
		Start:    seriesStart,
		LastGame: seriesStart.Add(4 * time.Hour),
	}
	state := griddata.DraftSeries{ID: "2953533", Finished: true, Valid: true}

	for g := 1; g <= 5; g++ {
		gameID := fmt.Sprintf("g-%d", g)
		var actions []griddata.DraftAction
		var players []griddata.Appearance
		for seq := 1; seq <= 20; seq++ {
			act := griddata.DraftAction{Number: griddata.DraftSequence(seq)}
			switch seq {
			case 1, 2, 3, 4, 5, 6, 13, 14, 15, 16:
				act.Kind = "ban"
				act.Drafter = griddata.Entity{ID: "t1"}
				act.Champion = griddata.Entity{ID: fmt.Sprintf("ban-%d-%d", g, seq)}
			default:
				act.Kind = "pick"
				drafter := "t1"
				if seq == 8 || seq == 9 || seq == 12 || seq == 17 || seq == 20 {
					drafter = "t2"
				}
				champ := fmt.Sprintf("champ-%d-%d", g, seq)
				if g == 3 && seq == 8 {
					champ = "TwistedFate"
				}
				act.Drafter = griddata.Entity{ID: drafter}
				act.Champion = griddata.Entity{ID: champ, Name: champ}
				pid := fmt.Sprintf("%s-p-%d", drafter, seq)
				pname := pid
				if drafter == "t2" && (seq == 8 || (g != 3 && seq == 9)) {
					if seq == 8 {
						pid, pname = "apa", "APA"
					}
				}
				players = append(players, griddata.Appearance{
					PlayerID: pid, PlayerName: pname, ChampionID: champ, ChampionName: champ, TeamID: drafter,
				})
			}
			actions = append(actions, act)
		}
		series.Games = append(series.Games, griddata.MatchGame{
			ID:           gameID,
			Number:       g,
			Patch:        "16.9",
			WinnerTeamID: "t2",
			Started:      seriesStart.Add(time.Duration(g-1) * time.Hour),
			Players:      players,
		})
		state.Games = append(state.Games, griddata.DraftGame{
			ID:       gameID,
			Number:   g,
			Finished: true,
			Teams: []griddata.DraftTeam{
				{ID: "t1", Name: "Cloud9 Kia", Side: "blue"},
				{ID: "t2", Name: "FlyQuest", Side: "red"},
			},
			Actions: actions,
		})
	}

	// Provide Game 4 telemetry matching C9's 8:18 dragon -> +180 at 10:16 -> -3,188 at 14:58.
	perf := []PerformanceGame{
		{
			Series:         series,
			Number:         4,
			Blue:           "t1",
			Red:            "t2",
			BlueName:       "Cloud9 Kia",
			RedName:        "FlyQuest",
			Winner:         "t2",
			DragonVerified: true,
			FirstDragon:    DragonCapture{Second: 498, Team: "t1"},
			BeforeDragon:   GoldFrame{Second: 496, Gold: map[string]int{"t1": 10000, "t2": 10234}},
			AfterDragon:    GoldFrame{Second: 616, Gold: map[string]int{"t1": 13180, "t2": 13000}},
			At15:           GoldFrame{Second: 898, Gold: map[string]int{"t1": 20000, "t2": 23188}},
		},
	}

	// Cohort history: 2 games inside 120d window (>4h prior) and 1 future/concurrent game that must be excluded.
	cohort := []PerformanceGame{
		{
			Series:         griddata.MatchSeries{ID: "c1", Start: seriesStart.Add(-48 * time.Hour), LastGame: seriesStart.Add(-46 * time.Hour)},
			Blue:           "t1",
			Red:            "other",
			Winner:         "t1",
			DragonVerified: true,
			FirstDragon:    DragonCapture{Second: 420, Team: "t1"},
			At15:           GoldFrame{Second: 898, Gold: map[string]int{"t1": 22000, "other": 20500}},
		},
		{
			Series:         griddata.MatchSeries{ID: "c2", Start: seriesStart.Add(-24 * time.Hour), LastGame: seriesStart.Add(-22 * time.Hour)},
			Blue:           "other",
			Red:            "t1",
			Winner:         "other",
			DragonVerified: true,
			FirstDragon:    DragonCapture{Second: 450, Team: "other"},
			At15:           GoldFrame{Second: 898, Gold: map[string]int{"other": 21000, "t1": 20500}},
		},
		{
			Series:         griddata.MatchSeries{ID: "future", Start: seriesStart.Add(-2 * time.Hour), LastGame: seriesStart.Add(-1 * time.Hour)},
			Blue:           "t1",
			Red:            "other",
			Winner:         "t1",
			DragonVerified: true,
			FirstDragon:    DragonCapture{Second: 400, Team: "t1"},
			At15:           GoldFrame{Second: 898, Gold: map[string]int{"t1": 25000, "other": 20000}},
		},
	}

	report, err := BuildSeriesHuddle(BuildHuddleInput{
		Series:            series,
		State:             state,
		Performance:       perf,
		CohortPerformance: cohort,
		History:           history,
		Index:             &griddata.Index{},
		UpToGame:          4,
	})
	if err != nil {
		t.Fatalf("BuildSeriesHuddle failed: %v", err)
	}
	if len(report.Games) != 4 || len(report.CumulativeLockedAfterUpToGame) != 40 {
		t.Fatalf("expected 4 games and 40 cumulative locks, got games=%d locks=%d",
			len(report.Games), len(report.CumulativeLockedAfterUpToGame))
	}

	for idx, g := range report.Games {
		if g.EnteringLockedCount != idx*10 {
			t.Fatalf("Game %d enteringLockedCount=%d, want %d", g.GameNumber, g.EnteringLockedCount, idx*10)
		}
	}

	// Game 3 must record APA dropping 2 -> 1 practiced option with Orianna remaining.
	g3 := report.Games[2]
	if len(g3.PoolCliffTransitions) != 1 {
		t.Fatalf("expected 1 pool cliff transition in Game 3, got %#v", g3.PoolCliffTransitions)
	}
	cliff := g3.PoolCliffTransitions[0]
	if cliff.PlayerID != "apa" || cliff.PracticedBefore != 2 || cliff.PracticedAfter != 1 ||
		len(cliff.RemainingPracticed) != 1 || cliff.RemainingPracticed[0] != "Orianna" {
		t.Fatalf("unexpected Game 3 cliff transition: %#v", cliff)
	}

	// Game 4 must flag the 10:16-14:58 review window (+180 -> -3,188).
	g4 := report.Games[3]
	rw := g4.EarlyGameplay.ReviewWindow
	if !rw.Flagged || rw.StartClockLabel != "10:16" || rw.EndClockLabel != "14:58" || rw.GoldStart != 180 || rw.GoldEnd != -3188 {
		t.Fatalf("unexpected Game 4 review window: %#v", rw)
	}
	if !strings.Contains(rw.Headline, "10:16–14:58") {
		t.Fatalf("headline missing 10:16–14:58 range: %q", rw.Headline)
	}

	// TeamEarlyContext for t1 must exclude the future series within 4h lag.
	c9Ctx := report.TeamEarlyContext[0]
	if c9Ctx.WithFirstDragonLead1k.Wins != 1 || c9Ctx.WithFirstDragonLead1k.Total != 1 ||
		c9Ctx.WithoutFirstDragonLead1k.Wins != 0 || c9Ctx.WithoutFirstDragonLead1k.Total != 1 {
		t.Fatalf("unexpected C9 teamEarlyContext: %#v", c9Ctx)
	}

	// Unverified dragon must prevent review window Case 1/2 from firing on false dragon credit.
	perf[0].DragonVerified = false
	unverifiedReport, err := BuildSeriesHuddle(BuildHuddleInput{
		Series:      series,
		State:       state,
		Performance: perf,
		Index:       &griddata.Index{},
		UpToGame:    4,
	})
	if err != nil {
		t.Fatal(err)
	}
	g4u := unverifiedReport.Games[3].EarlyGameplay
	if g4u.FirstDragon.Verified || g4u.PostDragonSwing.Available {
		t.Fatalf("unverified dragon leaked into early gameplay report: %#v", g4u)
	}
	// Falls back to Rule 3 (0:00-14:58 for |GD@15| >= 2000).
	if !g4u.ReviewWindow.Flagged || g4u.ReviewWindow.StartClockLabel != "0:00" {
		t.Fatalf("expected Case 3 fallback review window for >=2k deficit, got %#v", g4u.ReviewWindow)
	}
}
