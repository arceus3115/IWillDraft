package fearless

import "testing"

func TestValidateBranchesFearlessLocksVsPerGameBans(t *testing.T) {
	resp, err := ValidateBranches(ValidateRequest{
		GameNumber:        4,
		LockedChampionIDs: []string{"Azir", "Vi"},
		BannedChampionIDs: []string{"Aurora"},
		Branches: []PlaybookBranch{
			{
				ID:              "legal-branch",
				Title:           "Blue Skarner",
				Phase1Bans:      []string{"Poppy", "Kalista", "Rumble"},
				TargetOpener:    "Skarner",
				ExpectedReplies: []string{"Sejuani", "Jinx"},
				OurResponse:     []string{"Orianna", "Rell"},
				Phase2PinchBans: []string{"Hwei", "Syndra"},
			},
			{
				ID:              "warning-branch",
				Title:           "Wasted Ban",
				Phase1Bans:      []string{"Vi", "Poppy", "Aurora"},
				TargetOpener:    "Skarner",
				ExpectedReplies: []string{"Sejuani", "Jinx"},
				OurResponse:     []string{"Orianna", "Rell"},
			},
			{
				ID:              "blocked-branch",
				Title:           "Locked Pick",
				Phase1Bans:      []string{"Poppy"},
				TargetOpener:    "Skarner",
				ExpectedReplies: []string{"Sejuani", "Jinx"},
				OurResponse:     []string{"Azir", "Rell"},
			},
		},
	})
	if err != nil {
		t.Fatalf("ValidateBranches failed: %v", err)
	}
	if len(resp.Results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(resp.Results))
	}

	if resp.Results[0].Status != "legal" || len(resp.Results[0].Conflicts) != 0 {
		t.Fatalf("expected legal branch, got %#v", resp.Results[0])
	}
	if resp.Results[1].Status != "warning" || len(resp.Results[1].Conflicts) != 2 {
		t.Fatalf("expected warning branch with 2 ban conflicts, got %#v", resp.Results[1])
	}
	if resp.Results[2].Status != "blocked" || len(resp.Results[2].Conflicts) != 1 ||
		resp.Results[2].Conflicts[0].Reason != "fearless_locked" || resp.Results[2].Conflicts[0].Slot != "ourResponse" {
		t.Fatalf("expected blocked branch on Azir ourResponse, got %#v", resp.Results[2])
	}
}
