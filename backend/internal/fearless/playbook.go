package fearless

import (
	"fmt"
	"strings"
)

// PlaybookBranch describes one coach-authored contingent draft plan.
type PlaybookBranch struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	MapSide         string   `json:"mapSide"`
	PickOrder       string   `json:"pickOrder"`
	Phase1Bans      []string `json:"phase1Bans"`
	TargetOpener    string   `json:"targetOpener"`
	ExpectedReplies []string `json:"expectedReplies"`
	OurResponse     []string `json:"ourResponse"`
	Phase2PinchBans []string `json:"phase2PinchBans"`
	MacroNote       string   `json:"macroNote"`
}

// ValidateRequest validates coach-authored branches against active Fearless locks and current bans.
type ValidateRequest struct {
	GameNumber        int              `json:"gameNumber"`
	LockedChampionIDs []string         `json:"lockedChampionIds"`
	BannedChampionIDs []string         `json:"bannedChampionIds"`
	Branches          []PlaybookBranch `json:"branches"`
}

// BranchConflict identifies a single illegal or redundant champion slot in a branch.
type BranchConflict struct {
	ChampionID string `json:"championId"`
	Slot       string `json:"slot"`
	Reason     string `json:"reason"`
}

// BranchValidation summarizes legality for one PlaybookBranch.
type BranchValidation struct {
	BranchID  string           `json:"branchId"`
	Status    string           `json:"status"` // "legal" | "warning" | "blocked"
	Conflicts []BranchConflict `json:"conflicts"`
}

// ValidateResponse is the response payload for POST /api/playbook/validate.
type ValidateResponse struct {
	Results []BranchValidation `json:"results"`
}

// ValidateBranches checks every coach-authored branch against active Fearless locks and bans.
// Fearless locks take precedence over per-game bans if a champion appears in both lists.
func ValidateBranches(req ValidateRequest) (ValidateResponse, error) {
	if req.GameNumber < 1 || req.GameNumber > 5 {
		return ValidateResponse{}, fmt.Errorf("gameNumber must be between 1 and 5")
	}
	locked := toSet(req.LockedChampionIDs)
	banned := toSet(req.BannedChampionIDs)

	results := make([]BranchValidation, 0, len(req.Branches))
	for _, branch := range req.Branches {
		var conflicts []BranchConflict
		hasPickConflict := false

		checkSlot := func(slot string, isPickSlot bool, champs ...string) {
			for _, raw := range champs {
				id := strings.TrimSpace(raw)
				if id == "" {
					continue
				}
				reason := ""
				switch {
				case locked[id]:
					reason = "fearless_locked"
				case banned[id]:
					reason = "already_banned"
				}
				if reason != "" {
					conflicts = append(conflicts, BranchConflict{
						ChampionID: id,
						Slot:       slot,
						Reason:     reason,
					})
					if isPickSlot {
						hasPickConflict = true
					}
				}
			}
		}

		checkSlot("phase1Bans", false, branch.Phase1Bans...)
		checkSlot("targetOpener", true, branch.TargetOpener)
		checkSlot("expectedReplies", true, branch.ExpectedReplies...)
		checkSlot("ourResponse", true, branch.OurResponse...)
		checkSlot("phase2PinchBans", false, branch.Phase2PinchBans...)

		status := "legal"
		if hasPickConflict {
			status = "blocked"
		} else if len(conflicts) > 0 {
			status = "warning"
		}
		if conflicts == nil {
			conflicts = []BranchConflict{}
		}
		results = append(results, BranchValidation{
			BranchID:  branch.ID,
			Status:    status,
			Conflicts: conflicts,
		})
	}
	return ValidateResponse{Results: results}, nil
}
