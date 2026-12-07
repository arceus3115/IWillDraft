package fearless

import (
	"fmt"
	"testing"
	"time"

	"iwilldraft/backend/internal/griddata"
)

func TestReplayPreservesDraftPositionAndScopesBansToTheirGame(t *testing.T) {
	series := griddata.MatchSeries{ID: "match"}
	state := griddata.DraftSeries{ID: series.ID}
	for slot := 1; slot <= 5; slot++ {
		game := griddata.DraftGame{
			ID: fmt.Sprint(slot), Number: slot, Finished: true,
			Teams: []griddata.DraftTeam{{ID: "a", Side: "red"}, {ID: "b", Side: "blue"}},
		}
		index := griddata.MatchGame{ID: game.ID, Number: slot, Patch: "16.9"}
		for i := 1; i <= 20; i++ {
			action := griddata.DraftAction{Number: griddata.DraftSequence(i), Drafter: griddata.Entity{ID: "a"}}
			switch i {
			case 7, 8, 9, 10, 11, 12, 17, 18, 19, 20:
				action.Kind = "pick"
				action.Champion.ID = fmt.Sprintf("pick-%d-%d", slot, i)
				if i == 8 || i == 9 || i == 12 || i == 17 || i == 20 {
					action.Drafter.ID = "b"
				}
				index.Players = append(index.Players, griddata.Appearance{ChampionID: action.Champion.ID, TeamID: action.Drafter.ID})
			default:
				action.Kind = "ban"
				action.Champion.ID = fmt.Sprintf("ban-%d-%d", slot, i)
			}
			if slot == 1 && i == 1 {
				action.Champion.ID = "pick-2-7"
			}
			game.Actions = append(game.Actions, action)
		}
		state.Games = append(state.Games, game)
		series.Games = append(series.Games, index)
	}

	rows, err := ExtractOrderedOpenings(series, state)
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range rows {
		if row.FirstSide != "red" || row.RespondingMapSide != "blue" || row.RespondingTeamID != "b" {
			t.Fatalf("Game %d inferred draft position from map side: %#v", i+1, row)
		}
		// The response junction accounts for prior picks, six current bans, and the first pick.
		if len(row.Unavailable) != i*10+7 {
			t.Fatalf("Game %d has %d unavailable at the junction", i+1, len(row.Unavailable))
		}
	}
	if !rows[0].Unavailable["pick-2-7"] || rows[1].FirstChampion.ID != "pick-2-7" {
		t.Fatal("a Game 1 ban should be available to pick in Game 2")
	}
	if rows[1].Unavailable["ban-1-2"] {
		t.Fatal("Game 1 ban carried forward into Game 2")
	}
}

func TestAnalyzeOpeningsHoldoutFirstSelectionAndPairLegality(t *testing.T) {
	start := time.Date(2026, 5, 23, 20, 0, 0, 0, time.UTC)
	old := start.Add(-24 * time.Hour)

	openings := []Opening{
		{
			Series:            griddata.MatchSeries{ID: "future", Event: "LCS - Split 2 2026", Start: start, LastGame: start.Add(2 * time.Hour)},
			Game:              1,
			GameID:            "fg1",
			Patch:             "16.9",
			FirstTeamID:       "t1",
			FirstChampion:     griddata.Entity{ID: "Azir", Name: "Azir"},
			FirstSide:         "red",
			RespondingTeamID:  "t2",
			RespondingMapSide: "blue",
			Reply:             [2]griddata.Entity{{ID: "LaterA", Name: "LaterA"}, {ID: "LaterB", Name: "LaterB"}},
		},
		{
			Series:            griddata.MatchSeries{ID: "past1", Event: "LCS - Split 2 2026", Start: old, LastGame: old},
			Game:              1,
			GameID:            "pg1",
			Patch:             "16.9",
			FirstTeamID:       "t1",
			FirstChampion:     griddata.Entity{ID: "Azir", Name: "Azir"},
			FirstSide:         "red",
			RespondingTeamID:  "t2",
			RespondingMapSide: "blue",
			Reply:             [2]griddata.Entity{{ID: "Sejuani", Name: "Sejuani"}, {ID: "Jinx", Name: "Jinx"}},
			WinnerTeamID:      "t2",
		},
		{
			Series:            griddata.MatchSeries{ID: "past2", Event: "LCS - Split 2 2026", Start: old.Add(-24 * time.Hour), LastGame: old.Add(-24 * time.Hour)},
			Game:              1,
			GameID:            "pg2",
			Patch:             "16.9",
			FirstTeamID:       "t1",
			FirstChampion:     griddata.Entity{ID: "Azir", Name: "Azir"},
			FirstSide:         "blue",
			RespondingTeamID:  "t2",
			RespondingMapSide: "red",
			Reply:             [2]griddata.Entity{{ID: "Vi", Name: "Vi"}, {ID: "Orianna", Name: "Orianna"}},
		},
	}

	idx := &griddata.Index{
		Teams: map[string]griddata.TeamInfo{
			"t1": {ID: "t1", Name: "Cloud9 Kia"},
			"t2": {ID: "t2", Name: "FlyQuest"},
		},
	}

	report, err := AnalyzeOpenings(openings, idx, OpeningRequest{
		RespondingTeamID:  "t2",
		EventPrefix:       "LCS - Split",
		Year:              2026,
		AsOf:              start.Format(time.RFC3339),
		MapSide:           "any",
		FirstPickSide:     "any",
		OpenerChampionID:  "Azir",
		LockedChampionIDs: []string{"Vi"},
	})
	if err != nil {
		t.Fatalf("AnalyzeOpenings failed: %v", err)
	}
	if report.Cohort.VerifiedSeries != 2 || report.Cohort.VerifiedGames != 2 {
		t.Fatalf("future series leaked into cohort: %#v", report.Cohort)
	}
	if report.Cohort.RedMapSideFirstPickGames != 1 || report.Cohort.BlueMapSideFirstPickGames != 1 {
		t.Fatalf("unexpected First Selection split: %#v", report.Cohort)
	}
	if report.SelectedOpener == nil || len(report.SelectedOpener.ObservedPairs) != 2 {
		t.Fatalf("expected 2 observed pairs, got %#v", report.SelectedOpener)
	}

	// Shortlist must exclude locked "Vi" and opener "Azir" and future picks.
	for _, s := range report.SelectedOpener.Shortlist {
		if s.Champion.ID == "Vi" || s.Champion.ID == "Azir" || s.Champion.ID == "LaterA" {
			t.Fatalf("unavailable or held-out champion entered shortlist: %#v", s)
		}
	}

	// Check observed pair legalNow/blockedBy flags.
	pairLegal := map[string]ObservedPair{}
	for _, p := range report.SelectedOpener.ObservedPairs {
		pairLegal[p.Pair[0].ID+"+"+p.Pair[1].ID] = p
	}
	if !pairLegal["Jinx+Sejuani"].LegalNow {
		t.Fatalf("expected Jinx+Sejuani to be legalNow=true, got %#v", pairLegal["Jinx+Sejuani"])
	}
	if pairLegal["Orianna+Vi"].LegalNow || len(pairLegal["Orianna+Vi"].BlockedBy) != 1 || pairLegal["Orianna+Vi"].BlockedBy[0] != "Vi" {
		t.Fatalf("expected Orianna+Vi to be blocked by Vi, got %#v", pairLegal["Orianna+Vi"])
	}

	// Filter by FirstPickSide = "red" -> only past1 remains.
	redReport, err := AnalyzeOpenings(openings, idx, OpeningRequest{
		RespondingTeamID: "t2",
		AsOf:             start.Format(time.RFC3339),
		FirstPickSide:    "red",
		OpenerChampionID: "Azir",
	})
	if err != nil {
		t.Fatal(err)
	}
	if redReport.SelectedOpener.LeagueOpenerCount != 1 {
		t.Fatalf("expected 1 red-side first-pick opener, got %d", redReport.SelectedOpener.LeagueOpenerCount)
	}
}
