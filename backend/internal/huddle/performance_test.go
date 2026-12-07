package huddle

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"iwilldraft/backend/internal/griddata"
)

func TestPerformanceUsesTimedBilateralGoldAndVerifiedDragon(t *testing.T) {
	series := griddata.MatchSeries{Games: []griddata.MatchGame{{ID: "g1", Number: 1, WinnerTeamID: "blue"}}}
	timelines := NewTimelines(series)
	observe := func(id, kind, team string, seconds, blue, red int) {
		t.Helper()
		event := griddata.ArchiveEvent{
			ID:   id,
			Kind: kind,
			State: json.RawMessage(fmt.Sprintf(
				`{"games":[{"id":"g1","clock":{"currentSeconds":%d},"teams":[{"id":"blue","totalMoneyEarned":%d},{"id":"red","totalMoneyEarned":%d}]}]}`,
				seconds, blue, red,
			)),
		}
		event.Actor.State.Team = team
		if err := ObservePerformance(timelines, event); err != nil {
			t.Fatal(err)
		}
	}
	observe("1", "player-completed-slayDragon", "red", 300, 1000, 900)
	observe("2", "player-!completed-slayDragon", "red", 301, 1000, 900)
	observe("3", "state", "", 398, 2020, 2180)
	observe("4", "player-completed-slayDragon", "blue", 400, 2150, 2180)
	observe("4", "player-completed-slayDragon", "blue", 400, 2150, 2180)
	observe("5", "state", "", 516, 2900, 2690)
	observe("6", "state", "", 898, 5000, 4600)
	observe("7", "state", "", 901, 5200, 4600)

	seriesState := griddata.DraftSeries{Games: []griddata.DraftGame{{
		ID:     "g1",
		Number: 1,
		Teams: []griddata.DraftTeam{
			{ID: "blue", Side: "blue", Objectives: []griddata.TeamObjective{{ID: DragonObjectiveID, Count: "1", First: true}}},
			{ID: "red", Side: "red"},
		},
	}}}
	rows, err := PreparePerformance(series, seriesState, timelines)
	if err != nil {
		t.Fatal(err)
	}
	row := rows[0]
	if !row.DragonVerified || row.FirstDragon != (DragonCapture{Second: 400, Team: "blue"}) {
		t.Fatalf("first dragon is not reconciled: %#v", row.FirstDragon)
	}
	if row.At15.Second != 898 || row.BlueGold(row.At15) != 400 {
		t.Fatalf("at-15 sample should use the last bilateral frame at or before 15:00: %#v", row.At15)
	}
	swing := row.BlueGold(row.AfterDragon) - row.BlueGold(row.BeforeDragon)
	if row.BeforeDragon.Second != 398 || row.AfterDragon.Second != 516 || swing != 370 {
		t.Fatalf("wrong first-dragon swing: %d at %d–%d", swing, row.BeforeDragon.Second, row.AfterDragon.Second)
	}

	seriesState.Games[0].Teams[0].Objectives[0].Count = "2"
	rows, err = PreparePerformance(series, seriesState, timelines)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].DragonVerified || rows[0].Eligible() || rows[0].AfterDragon.Gold != nil {
		t.Fatal("disagreement with the final objective count must exclude dragon-dependent metrics")
	}
}

func TestPost15DragonExcludedFromDragonStatus(t *testing.T) {
	start := time.Date(2026, time.May, 23, 20, 0, 0, 0, time.UTC)
	row := PerformanceGame{
		Series:         griddata.MatchSeries{Start: start, LastGame: start.Add(time.Hour)},
		Blue:           "blue",
		Red:            "red",
		Winner:         "blue",
		DragonVerified: true,
		At15:           GoldFrame{Second: 898, Gold: map[string]int{"blue": 12000, "red": 10000}},
		FirstDragon:    DragonCapture{Second: 901, Team: "blue"},
	}
	if row.DragonStatus() != 0 {
		t.Fatal("first dragon after 15:00 should not count as pre-15 dragon")
	}
}
