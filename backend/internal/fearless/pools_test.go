package fearless

import (
	"testing"
	"time"

	"iwilldraft/backend/internal/griddata"
)

func TestEvaluatePoolsHistoryLagRecencyCliffsAndSimulation(t *testing.T) {
	base := time.Date(2026, 5, 23, 20, 0, 0, 0, time.UTC)

	makeSeries := func(id string, played time.Time, patch, apaChamp, winner string) griddata.MatchSeries {
		return griddata.MatchSeries{
			ID:       id,
			Event:    "LCS - Split 2 2026",
			Start:    played,
			LastGame: played,
			Games: []griddata.MatchGame{{
				ID:           id + "-g1",
				Number:       1,
				Patch:        patch,
				WinnerTeamID: winner,
				Started:      played,
				Players: []griddata.Appearance{
					{PlayerID: "p1", PlayerName: "APA", ChampionID: apaChamp, ChampionName: apaChamp, TeamID: "t2", TeamName: "FlyQuest", Side: "blue"},
					{PlayerID: "p2", PlayerName: "Inspired", ChampionID: "Vi", ChampionName: "Vi", TeamID: "t2", TeamName: "FlyQuest", Side: "blue"},
					{PlayerID: "p3", PlayerName: "Bwipo", ChampionID: "Gnar", ChampionName: "Gnar", TeamID: "t2", TeamName: "FlyQuest", Side: "blue"},
					{PlayerID: "p4", PlayerName: "Massu", ChampionID: "Jinx", ChampionName: "Jinx", TeamID: "t2", TeamName: "FlyQuest", Side: "blue"},
					{PlayerID: "p5", PlayerName: "Busio", ChampionID: "Rell", ChampionName: "Rell", TeamID: "t2", TeamName: "FlyQuest", Side: "blue"},
					{PlayerID: "o1", PlayerName: "Loki", ChampionID: "Azir", ChampionName: "Azir", TeamID: "t1", TeamName: "Cloud9 Kia", Side: "red"},
					{PlayerID: "o2", PlayerName: "Blaber", ChampionID: "Skarner", ChampionName: "Skarner", TeamID: "t1", TeamName: "Cloud9 Kia", Side: "red"},
					{PlayerID: "o3", PlayerName: "Thanatos", ChampionID: "Jax", ChampionName: "Jax", TeamID: "t1", TeamName: "Cloud9 Kia", Side: "red"},
					{PlayerID: "o4", PlayerName: "Zven", ChampionID: "Varus", ChampionName: "Varus", TeamID: "t1", TeamName: "Cloud9 Kia", Side: "red"},
					{PlayerID: "o5", PlayerName: "Vulcan", ChampionID: "Leona", ChampionName: "Leona", TeamID: "t1", TeamName: "Cloud9 Kia", Side: "red"},
				},
			}},
		}
	}

	// 5 valid past series (>4h before base), plus 1 ongoing/too-recent series (-2h) that must be excluded.
	matches := []griddata.MatchSeries{
		makeSeries("s1", base.Add(-40*24*time.Hour), "16.8", "TwistedFate", "t2"),
		makeSeries("s2", base.Add(-35*24*time.Hour), "16.8", "TwistedFate", "t1"),
		makeSeries("s3", base.Add(-10*24*time.Hour), "16.9", "Orianna", "t2"),
		makeSeries("s4", base.Add(-5*24*time.Hour), "16.9", "Orianna", "t2"),
		makeSeries("s5", base.Add(-2*24*time.Hour), "16.9", "Corki", "t2"),
		makeSeries("s_recent", base.Add(-2*time.Hour), "16.9", "Syndra", "t2"),
	}
	idx := &griddata.Index{
		Series: matches,
		Teams: map[string]griddata.TeamInfo{
			"t1": {ID: "t1", Name: "Cloud9 Kia"},
			"t2": {ID: "t2", Name: "FlyQuest"},
		},
		Champions: map[string]griddata.ChampionInfo{
			"TwistedFate": {ID: "TwistedFate", Name: "Twisted Fate"},
			"Orianna":     {ID: "Orianna", Name: "Orianna"},
			"Corki":       {ID: "Corki", Name: "Corki"},
		},
	}

	h := BuildPlayerHistory(matches)
	cov := ComputePoolCoverageByGame(matches, h)

	// Without locks: APA has 2 practiced options (Orianna x2, TwistedFate x2) -> no cliff.
	// Lock TwistedFate (fearless) + ban Corki (current_ban) -> APA drops to 1 practiced option (Orianna) -> cliff!
	report, err := EvaluatePools(idx, h, cov, PoolRequest{
		OurTeamID:         "t1",
		OpponentTeamID:    "t2",
		OurPlayerIDs:      []string{"o1"},
		OpponentPlayerIDs: []string{"p1", "p_thin"},
		GameNumber:        4,
		Patch:             "16.9",
		AsOf:              base.Format(time.RFC3339),
		LockedChampionIDs: []string{"TwistedFate", "Corki"},
		BannedChampionIDs: []string{"Corki"}, // Fearless lock must take precedence over current_ban
		SimulatedLockIDs:  []string{"Orianna"},
	})
	if err != nil {
		t.Fatalf("EvaluatePools failed: %v", err)
	}
	if !report.HistoricalCoverageNote.ThinEvidenceWarning {
		t.Fatal("expected ThinEvidenceWarning for Game 4")
	}

	apa := report.OpponentRoster[0]
	if apa.RecentGamesCount != 5 {
		t.Fatalf("expected 5 recent games (excluding s_recent within 4h), got %d", apa.RecentGamesCount)
	}
	if apa.EvidenceStatus != "sufficient" {
		t.Fatalf("expected sufficient evidence, got %q", apa.EvidenceStatus)
	}
	// Pre-simulation: Orianna is simulated_lock so it counts as open before simulation -> practicedOpenCount = 1, cliffTriggered = true.
	if apa.PracticedOpenCount != 1 || !apa.CliffTriggered {
		t.Fatalf("expected cliff with 1 practiced open option before simulation, got count=%d cliff=%v", apa.PracticedOpenCount, apa.CliffTriggered)
	}
	if apa.AfterSimulation == nil || apa.AfterSimulation.PracticedOpenCount != 0 || !apa.AfterSimulation.CliffTriggered {
		t.Fatalf("expected simulation of Orianna to drop practicedOpenCount to 0, got %#v", apa.AfterSimulation)
	}
	if len(apa.AfterSimulation.NewlyLostChampions) != 1 || apa.AfterSimulation.NewlyLostChampions[0] != "Orianna" {
		t.Fatalf("expected Orianna in NewlyLostChampions, got %#v", apa.AfterSimulation.NewlyLostChampions)
	}

	// Verify status precedence and recency ordering (Orianna 5d/10d > TwistedFate 35d/40d).
	statusByChamp := map[string]ChampionPoolEntry{}
	for _, c := range apa.Champions {
		statusByChamp[c.ChampionID] = c
		if c.ChampionID == "Syndra" {
			t.Fatal("too-recent series within 4h leaked into player pool")
		}
	}
	if statusByChamp["Corki"].Status != "fearless_locked" {
		t.Fatalf("expected Corki status fearless_locked (precedence over current_ban), got %q", statusByChamp["Corki"].Status)
	}
	if statusByChamp["Orianna"].Status != "simulated_lock" {
		t.Fatalf("expected Orianna status simulated_lock, got %q", statusByChamp["Orianna"].Status)
	}
	if statusByChamp["Orianna"].RecencyScore <= statusByChamp["TwistedFate"].RecencyScore {
		t.Fatalf("expected recent Orianna score (%.2f) > older TwistedFate score (%.2f)",
			statusByChamp["Orianna"].RecencyScore, statusByChamp["TwistedFate"].RecencyScore)
	}
	if statusByChamp["Orianna"].SamePatchReps != 2 || statusByChamp["Orianna"].WinsLast20 != 2 {
		t.Fatalf("unexpected Orianna counts: %#v", statusByChamp["Orianna"])
	}

	// Thin player (<5 games) must report evidenceStatus="thin" without triggering a false cliff.
	thin := report.OpponentRoster[1]
	if thin.EvidenceStatus != "thin" || thin.CliffTriggered {
		t.Fatalf("expected thin evidence without cliff alert, got %#v", thin)
	}
}
