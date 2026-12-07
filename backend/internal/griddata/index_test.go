package griddata

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTestFile(t *testing.T, root, rel, contents string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadIndexFiltersLoLValidatesFearlessAndResolvesLatestRoster(t *testing.T) {
	root := t.TempDir()

	writeTestFile(t, root, "lol/series.csv",
		"series_id,event,stage,file\n"+
			"s1,LCS - Split 2 2026,Playoffs,lol/events_s1_grid.jsonl.zst\n"+
			"s2,LCS - Split 2 2026,Playoffs,lol/events_s2_grid.jsonl.zst\n"+
			"s_bad,LCS - Split 2 2026,Playoffs,lol/events_s_bad_grid.jsonl.zst\n")

	writeTestFile(t, root, "meta/teams.csv",
		"\ufefftitle,team_id,name,other_names,series_count,events,first_seen,last_seen\n"+
			"val,999,ValTeam,,10,VCT,2026-01-01,2026-05-01\n"+
			"lol,t1,Cloud9 Kia,Cloud9; C9,12,LCS - Split 1 2026; LCS - Split 2 2026,2026-01-15,2026-05-23\n"+
			"lol,t2,FlyQuest,,14,LCS - Split 2 2026,2026-01-15,2026-05-23\n")

	writeTestFile(t, root, "meta/characters.csv",
		"title,character_id,name,games_played\n"+
			"val,Jett,Jett,99\n"+
			"lol,Azir,Azir,40\n"+
			"lol,Orianna,Orianna,32\n")

	// Build 10 active LoL players per game across s1 (valid 2-game series), s2 (later valid 1-game),
	// and s_bad (invalid: repeats Azir across Game 1 & Game 2 in Fearless).
	rosters := "title,series_id,session,game_id,team_id,team_name,side,player_id,player_name,character_id,character_name,participation_status\n"
	addGameRoster := func(seriesID, gameID, t1Prefix, t2Prefix string, champs [10]string) {
		for i := 0; i < 5; i++ {
			rosters += "lol," + seriesID + ",1," + gameID + ",t1,Cloud9 Kia,blue," + t1Prefix + string(rune('1'+i)) + ",C9P" + string(rune('1'+i)) + "," + champs[i] + "," + champs[i] + ",active\n"
		}
		for i := 0; i < 5; i++ {
			rosters += "lol," + seriesID + ",1," + gameID + ",t2,FlyQuest,red," + t2Prefix + string(rune('1'+i)) + ",FLYP" + string(rune('1'+i)) + "," + champs[5+i] + "," + champs[5+i] + ",active\n"
		}
	}
	// Inactive bench row + Valorant row should be ignored.
	rosters += "val,v1,1,vg1,999,ValTeam,blue,vp1,ValP,Jett,Jett,active\n"
	rosters += "lol,s1,1,g1,t1,Cloud9 Kia,blue,sub1,Sub,Teemo,Teemo,inactive\n"

	addGameRoster("s1", "g1", "c", "f", [10]string{"Azir", "Vi", "Gnar", "Jinx", "Rell", "Orianna", "Sejuani", "Rumble", "Varus", "Nautilus"})
	addGameRoster("s1", "g2", "c", "f", [10]string{"Ahri", "Skarner", "Jax", "Ashe", "Leona", "Corki", "Maokai", "Renekton", "KaiSa", "Alistar"})
	addGameRoster("s2", "g3", "nc", "f", [10]string{"Azir", "Vi", "Gnar", "Jinx", "Rell", "Orianna", "Sejuani", "Rumble", "Varus", "Nautilus"})
	addGameRoster("s_bad", "bg1", "c", "f", [10]string{"Azir", "Vi", "Gnar", "Jinx", "Rell", "Orianna", "Sejuani", "Rumble", "Varus", "Nautilus"})
	addGameRoster("s_bad", "bg2", "c", "f", [10]string{"Azir", "Skarner", "Jax", "Ashe", "Leona", "Corki", "Maokai", "Renekton", "KaiSa", "Alistar"})
	writeTestFile(t, root, "meta/rosters.csv", rosters)

	games := "title,series_id,session,session_valid,game_id,game_number,patch,started_at,finished,winner_team_id\n" +
		"val,v1,1,True,vg1,1,10.0,2026-05-01T10:00:00Z,True,999\n" +
		"lol,s1,1,True,g1,1,16.9,2026-05-10T18:00:00Z,True,t1\n" +
		"lol,s1,1,True,g2,2,16.9,2026-05-10T19:00:00Z,True,t2\n" +
		"lol,s2,1,True,g3,1,16.10,2026-05-20T18:00:00Z,True,t1\n" +
		"lol,s_bad,1,True,bg1,1,16.9,2026-05-11T18:00:00Z,True,t1\n" +
		"lol,s_bad,1,True,bg2,2,16.9,2026-05-11T19:00:00Z,True,t2\n"
	writeTestFile(t, root, "meta/games.csv", games)

	idx, err := LoadIndex(root)
	if err != nil {
		t.Fatalf("LoadIndex failed: %v", err)
	}
	if len(idx.Series) != 2 {
		t.Fatalf("expected 2 valid series (filtering s_bad), got %d", len(idx.Series))
	}
	if idx.Series[0].ID != "s1" || idx.Series[1].ID != "s2" {
		t.Fatalf("unexpected series ordering: %v", idx.Series)
	}
	if _, ok := idx.Teams["999"]; ok {
		t.Fatal("Valorant team leaked into LoL index")
	}
	if _, ok := idx.Champions["Jett"]; ok {
		t.Fatal("Valorant champion leaked into LoL index")
	}
	if got := idx.TeamName("t1"); got != "Cloud9 Kia" {
		t.Fatalf("TeamName(t1) = %q, want Cloud9 Kia", got)
	}
	if got := idx.ChampionName("Azir"); got != "Azir" {
		t.Fatalf("ChampionName(Azir) = %q, want Azir", got)
	}
	if len(idx.Teams["t1"].OtherNames) != 2 {
		t.Fatalf("expected 2 OtherNames, got %v", idx.Teams["t1"].OtherNames)
	}

	// LatestRoster at s2.Start + 2h must exclude s2 (4h lag) and return s1's roster ("c1..c5").
	beforeLag := time.Date(2026, 5, 20, 20, 0, 0, 0, time.UTC)
	rosterBefore := idx.LatestRoster("t1", beforeLag)
	if len(rosterBefore) != 5 || rosterBefore[0].ID != "c1" {
		t.Fatalf("expected s1 roster before lag cutoff, got %v", rosterBefore)
	}
	// Zero time returns latest overall ("nc1..nc5").
	rosterLatest := idx.LatestRoster("t1", time.Time{})
	if len(rosterLatest) != 5 || rosterLatest[0].ID != "nc1" {
		t.Fatalf("expected s2 roster when asOf is zero, got %v", rosterLatest)
	}
}
