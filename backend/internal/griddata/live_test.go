package griddata

import (
	"context"
	"testing"
)

func TestCompareDraftsParityAndMismatches(t *testing.T) {
	series := MatchSeries{
		ID:    "s1",
		Games: []MatchGame{{ID: "g1", Number: 1}},
	}
	base := DraftSeries{
		ID:       "s1",
		Finished: true,
		Valid:    true,
		Games: []DraftGame{{
			ID:       "g1",
			Number:   1,
			Finished: true,
			Actions: []DraftAction{
				{Number: 1, Kind: "ban", Drafter: Entity{ID: "t1"}, Champion: Entity{ID: "Vi", Name: "Vi"}},
				{Number: 7, Kind: "pick", Drafter: Entity{ID: "t2"}, Champion: Entity{ID: "Azir", Name: "Azir"}},
			},
			Teams: []DraftTeam{
				{ID: "t1", Side: "blue", Objectives: []TeamObjective{{ID: dragonObjectiveID, Count: "2", First: true}}},
				{ID: "t2", Side: "red", Objectives: []TeamObjective{{ID: dragonObjectiveID, Count: "1", First: false}}},
			},
		}},
	}

	parity, err := CompareDrafts(series, base, base)
	if err != nil {
		t.Fatalf("expected parity match, got %v", err)
	}
	if !parity.Checked || !parity.Matched || parity.OrderedActionsMatched != 2 || parity.TeamGameDragonsMatched != 2 {
		t.Fatalf("unexpected parity result: %#v", parity)
	}

	badAction := base
	badAction.Games = append([]DraftGame(nil), base.Games...)
	badAction.Games[0].Actions = []DraftAction{
		base.Games[0].Actions[0],
		{Number: 7, Kind: "pick", Drafter: Entity{ID: "t2"}, Champion: Entity{ID: "Orianna", Name: "Orianna"}},
	}
	if _, err := CompareDrafts(series, badAction, base); err == nil {
		t.Fatal("expected draft action mismatch error")
	}

	badDragon := base
	badDragon.Games = append([]DraftGame(nil), base.Games...)
	badDragon.Games[0].Teams = []DraftTeam{
		{ID: "t1", Side: "blue", Objectives: []TeamObjective{{ID: dragonObjectiveID, Count: "3", First: true}}},
		base.Games[0].Teams[1],
	}
	if _, err := CompareDrafts(series, badDragon, base); err == nil {
		t.Fatal("expected dragon count mismatch error")
	}
}

func TestLiveFetchRequiresAPIKey(t *testing.T) {
	if _, err := FetchRecentSeries(context.Background(), "", 5); err == nil {
		t.Fatal("expected error when API key is missing")
	}
	if _, err := FetchSeriesState(context.Background(), "", "2953533"); err == nil {
		t.Fatal("expected error when API key is missing")
	}
}
