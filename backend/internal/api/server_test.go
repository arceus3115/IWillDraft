package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"iwilldraft/backend/internal/fearless"
	"iwilldraft/backend/internal/griddata"
	"iwilldraft/backend/internal/huddle"
)

type fixtureGameSpec struct {
	id           string
	number       int
	startedAt    string
	winnerTeamID string
	firstTeamID  string // team taking action 7 (first pick)
	bluePicks    [5]string
	redPicks     [5]string
	bans         [10]string
	withTelemetry bool
}

func writeFixtureFile(t *testing.T, root, rel, contents string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func buildDraftActionsJSON(blueID, redID string, g fixtureGameSpec) ([]map[string]any, []map[string]any) {
	firstID := g.firstTeamID
	secondID := redID
	if firstID == redID {
		secondID = blueID
	}
	// Standard 20-action snake draft order with decoupled First Selection.
	drafters := [20]string{
		firstID, secondID, firstID, secondID, firstID, secondID, // 1-6 P1 bans
		firstID, secondID, secondID, firstID, firstID, secondID, // 7-12 P1 picks
		secondID, firstID, secondID, firstID, // 13-16 P2 bans
		secondID, firstID, firstID, secondID, // 17-20 P2 picks
	}
	firstPickIdx := 0
	secondPickIdx := 0
	firstPicks := g.bluePicks
	secondPicks := g.redPicks
	if firstID == redID {
		firstPicks = g.redPicks
		secondPicks = g.bluePicks
	}

	var actions []map[string]any
	banIdx := 0
	for i := 0; i < 20; i++ {
		seq := i + 1
		drafter := drafters[i]
		kind := "ban"
		champ := ""
		switch seq {
		case 7, 8, 9, 10, 11, 12, 17, 18, 19, 20:
			kind = "pick"
			if drafter == firstID {
				champ = firstPicks[firstPickIdx]
				firstPickIdx++
			} else {
				champ = secondPicks[secondPickIdx]
				secondPickIdx++
			}
		default:
			champ = g.bans[banIdx]
			banIdx++
		}
		actions = append(actions, map[string]any{
			"sequenceNumber": seq,
			"type":           kind,
			"drafter":        map[string]any{"id": drafter},
			"draftable":      map[string]any{"id": champ, "name": champ},
		})
	}

	dragonBlue := 0
	dragonRed := 0
	firstBlue := false
	if g.withTelemetry {
		dragonBlue = 1
		firstBlue = true
	}
	teams := []map[string]any{
		{
			"id":   blueID,
			"name": "Cloud9 Kia",
			"side": "blue",
			"objectives": []map[string]any{
				{"id": "slayDragon", "completionCount": dragonBlue, "completedFirst": firstBlue},
			},
		},
		{
			"id":   redID,
			"name": "FlyQuest",
			"side": "red",
			"objectives": []map[string]any{
				{"id": "slayDragon", "completionCount": dragonRed, "completedFirst": false},
			},
		},
	}
	return actions, teams
}

func writeZstdSeriesArchive(t *testing.T, root, rel, seriesID, blueID, redID string, games []fixtureGameSpec) {
	t.Helper()
	var buf bytes.Buffer
	seq := 1
	writeLine := func(events []map[string]any) {
		line, err := json.Marshal(map[string]any{
			"sequenceNumber": seq,
			"events":         events,
		})
		if err != nil {
			t.Fatal(err)
		}
		buf.Write(line)
		buf.WriteByte('\n')
		seq++
	}

	var fullGames []map[string]any
	for _, g := range games {
		if g.withTelemetry {
			writeLine([]map[string]any{{
				"id":                "frame-496",
				"type":              "state-tick",
				"includesFullState": false,
				"seriesState": map[string]any{
					"games": []map[string]any{{
						"id":       g.id,
						"finished": false,
						"clock":    map[string]any{"currentSeconds": 496},
						"teams": []map[string]any{
							{"id": blueID, "totalMoneyEarned": 10000},
							{"id": redID, "totalMoneyEarned": 10234},
						},
					}},
				},
			}})
			writeLine([]map[string]any{{
				"id":                "drake-498",
				"type":              "player-completed-slayDragon",
				"includesFullState": false,
				"actor":             map[string]any{"state": map[string]any{"teamId": blueID}},
				"seriesState": map[string]any{
					"games": []map[string]any{{
						"id":       g.id,
						"finished": false,
						"clock":    map[string]any{"currentSeconds": 498},
						"teams": []map[string]any{
							{"id": blueID, "totalMoneyEarned": 10200},
							{"id": redID, "totalMoneyEarned": 10250},
						},
					}},
				},
			}})
			writeLine([]map[string]any{{
				"id":                "frame-616",
				"type":              "state-tick",
				"includesFullState": false,
				"seriesState": map[string]any{
					"games": []map[string]any{{
						"id":       g.id,
						"finished": false,
						"clock":    map[string]any{"currentSeconds": 616},
						"teams": []map[string]any{
							{"id": blueID, "totalMoneyEarned": 13180},
							{"id": redID, "totalMoneyEarned": 13000},
						},
					}},
				},
			}})
			writeLine([]map[string]any{{
				"id":                "frame-898",
				"type":              "state-tick",
				"includesFullState": false,
				"seriesState": map[string]any{
					"games": []map[string]any{{
						"id":       g.id,
						"finished": false,
						"clock":    map[string]any{"currentSeconds": 898},
						"teams": []map[string]any{
							{"id": blueID, "totalMoneyEarned": 20000},
							{"id": redID, "totalMoneyEarned": 23188},
						},
					}},
				},
			}})
		}

		actions, teams := buildDraftActionsJSON(blueID, redID, g)
		fullGames = append(fullGames, map[string]any{
			"id":             g.id,
			"sequenceNumber": g.number,
			"finished":       true,
			"teams":          teams,
			"draftActions":   actions,
		})
	}

	writeLine([]map[string]any{{
		"id":                "final-state",
		"type":              "series-ended-game",
		"includesFullState": true,
		"seriesState": map[string]any{
			"id":       seriesID,
			"valid":    true,
			"finished": true,
			"games":    fullGames,
		},
	}})

	outPath := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("zstd", "-q", "-o", outPath)
	cmd.Stdin = &buf
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to create %s: %v (%s)", outPath, err, string(out))
	}
}

func setupTestArchive(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("zstd"); err != nil {
		t.Skip("zstd binary not found in PATH")
	}
	root := t.TempDir()

	writeFixtureFile(t, root, "lol/series.csv",
		"series_id,event,stage,file\n"+
			"s1,LCS - Split 2 2026,Regular Season,lol/events_s1_grid.jsonl.zst\n"+
			"s2,LCS - Split 2 2026,Playoffs,lol/events_s2_grid.jsonl.zst\n")

	writeFixtureFile(t, root, "meta/teams.csv",
		"title,team_id,name,other_names,series_count,events,first_seen,last_seen\n"+
			"lol,47351,Cloud9 Kia,Cloud9,2,LCS - Split 2 2026,2026-05-10,2026-05-23\n"+
			"lol,47380,FlyQuest,,2,LCS - Split 2 2026,2026-05-10,2026-05-23\n")

	allChamps := []string{
		"Azir", "Vi", "Jinx", "Gnar", "Rell", "Orianna", "Sejuani", "Rumble", "Varus", "Nautilus",
		"Skarner", "Ahri", "Jax", "Ashe", "Leona", "Corki", "Maokai", "Renekton", "KaiSa", "Alistar",
		"Poppy", "Aurora", "Galio", "Syndra", "Hwei", "Taliyah", "Kalista", "Braum", "Rakan", "Ezreal",
	}
	charsCSV := "title,character_id,name,games_played\n"
	for i, c := range allChamps {
		charsCSV += fmt.Sprintf("lol,%s,%s,%d\n", c, c, 100-i)
	}
	writeFixtureFile(t, root, "meta/characters.csv", charsCSV)

	s1Games := []fixtureGameSpec{{
		id:           "g1",
		number:       1,
		startedAt:    "2026-05-10T18:00:00Z",
		winnerTeamID: "47351",
		firstTeamID:  "47380",
		bluePicks:    [5]string{"Vi", "Jinx", "Gnar", "Rell", "Ahri"},
		redPicks:     [5]string{"Azir", "Sejuani", "Rumble", "Varus", "Nautilus"},
		bans:         [10]string{"Poppy", "Aurora", "Galio", "Syndra", "Hwei", "Taliyah", "Kalista", "Braum", "Rakan", "Ezreal"},
	}}
	s2Games := []fixtureGameSpec{
		{
			id:            "g2-1",
			number:        1,
			startedAt:     "2026-05-23T20:00:00Z",
			winnerTeamID:  "47380",
			firstTeamID:   "47380",
			bluePicks:     [5]string{"Skarner", "Varus", "Gnar", "Rell", "Orianna"},
			redPicks:      [5]string{"Azir", "Sejuani", "Rumble", "Jinx", "Nautilus"},
			bans:          [10]string{"Poppy", "Aurora", "Galio", "Syndra", "Hwei", "Taliyah", "Kalista", "Braum", "Rakan", "Ezreal"},
			withTelemetry: true,
		},
		{
			id:           "g2-2",
			number:       2,
			startedAt:    "2026-05-23T21:00:00Z",
			winnerTeamID: "47380",
			firstTeamID:  "47351",
			bluePicks:    [5]string{"Vi", "Ahri", "Jax", "Ashe", "Leona"},
			redPicks:     [5]string{"Corki", "Maokai", "Renekton", "KaiSa", "Alistar"},
			bans:         [10]string{"Poppy", "Aurora", "Galio", "Syndra", "Hwei", "Taliyah", "Kalista", "Braum", "Rakan", "Ezreal"},
		},
	}

	rostersCSV := "title,series_id,session,game_id,team_id,team_name,side,player_id,player_name,character_id,character_name,participation_status\n"
	gamesCSV := "title,series_id,session,session_valid,game_id,game_number,patch,started_at,finished,winner_team_id\n"
	appendSeries := func(seriesID string, specs []fixtureGameSpec) {
		for _, g := range specs {
			gamesCSV += fmt.Sprintf("lol,%s,1,True,%s,%d,16.9,%s,True,%s\n", seriesID, g.id, g.number, g.startedAt, g.winnerTeamID)
			for i := 0; i < 5; i++ {
				rostersCSV += fmt.Sprintf("lol,%s,1,%s,47351,Cloud9 Kia,blue,c%d,C9P%d,%s,%s,active\n",
					seriesID, g.id, i+1, i+1, g.bluePicks[i], g.bluePicks[i])
				rostersCSV += fmt.Sprintf("lol,%s,1,%s,47380,FlyQuest,red,f%d,FLYP%d,%s,%s,active\n",
					seriesID, g.id, i+1, i+1, g.redPicks[i], g.redPicks[i])
			}
		}
	}
	appendSeries("s1", s1Games)
	appendSeries("s2", s2Games)

	writeFixtureFile(t, root, "meta/rosters.csv", rostersCSV)
	writeFixtureFile(t, root, "meta/games.csv", gamesCSV)

	writeZstdSeriesArchive(t, root, "lol/events_s1_grid.jsonl.zst", "s1", "47351", "47380", s1Games)
	writeZstdSeriesArchive(t, root, "lol/events_s2_grid.jsonl.zst", "s2", "47351", "47380", s2Games)
	return root
}

func doJSONRequest(t *testing.T, handler http.Handler, method, target string, body any) (int, []byte) {
	t.Helper()
	var reqBody bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&reqBody).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, target, &reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func TestAPIEndpointsEndToEnd(t *testing.T) {
	root := setupTestArchive(t)
	idx, err := griddata.LoadIndex(root)
	if err != nil {
		t.Fatalf("LoadIndex failed: %v", err)
	}

	var stubState griddata.DraftSeries
	var stubErr error
	srv, err := NewServer(Config{
		Index:              idx,
		APIKey:             "test-key",
		DefaultEventPrefix: "LCS - Split",
		DefaultYear:        2026,
		LiveFetcher: func(ctx context.Context, apiKey, seriesID string) (griddata.DraftSeries, error) {
			if stubErr != nil {
				return griddata.DraftSeries{}, stubErr
			}
			return stubState, nil
		},
	})
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	// 1. GET /api/health
	status, raw := doJSONRequest(t, srv, http.MethodGet, "/api/health", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /api/health status=%d body=%s", status, raw)
	}
	var health healthResponse
	if err := json.Unmarshal(raw, &health); err != nil {
		t.Fatal(err)
	}
	if health.Archive.VerifiedSeriesCount != 2 || !health.LiveAPIConfigured {
		t.Fatalf("unexpected health payload: %#v", health)
	}

	// 2. GET /api/teams
	status, raw = doJSONRequest(t, srv, http.MethodGet, "/api/teams?q=cloud9", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /api/teams status=%d body=%s", status, raw)
	}
	var teamsResp struct {
		Teams []teamDTO `json:"teams"`
	}
	if err := json.Unmarshal(raw, &teamsResp); err != nil {
		t.Fatal(err)
	}
	if len(teamsResp.Teams) != 1 || teamsResp.Teams[0].ID != "47351" || len(teamsResp.Teams[0].LatestRoster) != 5 {
		t.Fatalf("unexpected teams response: %#v", teamsResp)
	}

	// 3. GET /api/champions
	status, raw = doJSONRequest(t, srv, http.MethodGet, "/api/champions", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /api/champions status=%d", status)
	}
	var champsResp struct {
		Champions []griddata.ChampionInfo `json:"champions"`
	}
	if err := json.Unmarshal(raw, &champsResp); err != nil {
		t.Fatal(err)
	}
	if len(champsResp.Champions) != 30 {
		t.Fatalf("expected 30 champions, got %d", len(champsResp.Champions))
	}

	// 4. GET /api/series
	status, raw = doJSONRequest(t, srv, http.MethodGet, "/api/series?teamId=47351&year=2026", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /api/series status=%d body=%s", status, raw)
	}
	var seriesResp struct {
		Series []seriesDTO `json:"series"`
	}
	if err := json.Unmarshal(raw, &seriesResp); err != nil {
		t.Fatal(err)
	}
	if len(seriesResp.Series) != 2 || seriesResp.Series[0].ID != "s2" || seriesResp.Series[0].Teams[1].Score != 2 {
		t.Fatalf("unexpected series response: %#v", seriesResp)
	}

	// 5. POST /api/scouting/pools (valid + invalid gameNumber)
	status, raw = doJSONRequest(t, srv, http.MethodPost, "/api/scouting/pools", fearless.PoolRequest{
		OurTeamID:         "47351",
		OpponentTeamID:    "47380",
		GameNumber:        3,
		Patch:             "16.9",
		LockedChampionIDs: []string{"Azir"},
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/scouting/pools status=%d body=%s", status, raw)
	}
	var poolReport fearless.PoolReport
	if err := json.Unmarshal(raw, &poolReport); err != nil {
		t.Fatal(err)
	}
	if len(poolReport.OurRoster) != 5 || len(poolReport.OpponentRoster) != 5 {
		t.Fatalf("expected 5v5 rosters, got %d vs %d", len(poolReport.OurRoster), len(poolReport.OpponentRoster))
	}

	status, _ = doJSONRequest(t, srv, http.MethodPost, "/api/scouting/pools", map[string]any{"gameNumber": 6})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid gameNumber, got %d", status)
	}

	// 6. POST /api/scouting/openings (valid + invalid mapSide)
	status, raw = doJSONRequest(t, srv, http.MethodPost, "/api/scouting/openings", fearless.OpeningRequest{
		RespondingTeamID: "47351",
		OpenerChampionID: "Azir",
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/scouting/openings status=%d body=%s", status, raw)
	}
	var openingReport fearless.OpeningReport
	if err := json.Unmarshal(raw, &openingReport); err != nil {
		t.Fatal(err)
	}
	if openingReport.Cohort.VerifiedSeries != 2 || openingReport.Cohort.RedMapSideFirstPickGames != 2 ||
		openingReport.SelectedOpener == nil || openingReport.SelectedOpener.LeagueOpenerCount != 2 {
		t.Fatalf("unexpected opening report: %#v", openingReport)
	}

	status, _ = doJSONRequest(t, srv, http.MethodPost, "/api/scouting/openings", map[string]any{"mapSide": "purple"})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid mapSide, got %d", status)
	}

	// 7. GET /api/series/{id}/huddle (404, 200, verifyLive match & mismatch)
	status, _ = doJSONRequest(t, srv, http.MethodGet, "/api/series/missing/huddle", nil)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown series, got %d", status)
	}

	status, raw = doJSONRequest(t, srv, http.MethodGet, "/api/series/s2/huddle?upToGame=1", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /api/series/s2/huddle status=%d body=%s", status, raw)
	}
	var huddleReport huddle.SeriesHuddleReport
	if err := json.Unmarshal(raw, &huddleReport); err != nil {
		t.Fatal(err)
	}
	if len(huddleReport.Games) != 1 || len(huddleReport.CumulativeLockedAfterUpToGame) != 10 {
		t.Fatalf("unexpected upToGame=1 huddle response: games=%d locks=%d",
			len(huddleReport.Games), len(huddleReport.CumulativeLockedAfterUpToGame))
	}
	rw := huddleReport.Games[0].EarlyGameplay.ReviewWindow
	if !rw.Flagged || rw.StartClockLabel != "10:16" || rw.EndClockLabel != "14:58" || !strings.Contains(rw.Headline, "10:16–14:58") {
		t.Fatalf("unexpected review window on s2 game 1: %#v", rw)
	}

	// VerifyLive parity match using exact loaded DraftSeries state.
	parsed, err := srv.loadSeries(context.Background(), idx.SeriesByID["s2"])
	if err != nil {
		t.Fatal(err)
	}
	stubState = parsed.State
	status, raw = doJSONRequest(t, srv, http.MethodGet, "/api/series/s2/huddle?verifyLive=true", nil)
	if status != http.StatusOK {
		t.Fatalf("GET /api/series/s2/huddle?verifyLive=true status=%d body=%s", status, raw)
	}
	if err := json.Unmarshal(raw, &huddleReport); err != nil {
		t.Fatal(err)
	}
	if huddleReport.LiveParity == nil || !huddleReport.LiveParity.Checked || !huddleReport.LiveParity.Matched ||
		huddleReport.LiveParity.OrderedActionsMatched != 40 || huddleReport.LiveParity.TeamGameDragonsMatched != 4 {
		t.Fatalf("unexpected liveParity match result: %#v", huddleReport.LiveParity)
	}

	// VerifyLive mismatch reports matched=false honestly.
	badState := parsed.State
	badState.Games = append([]griddata.DraftGame(nil), parsed.State.Games...)
	badActions := append([]griddata.DraftAction(nil), parsed.State.Games[0].Actions...)
	badActions[6].Champion.ID = "Poppy"
	badState.Games[0].Actions = badActions
	stubState = badState
	status, raw = doJSONRequest(t, srv, http.MethodGet, "/api/series/s2/huddle?verifyLive=true", nil)
	if status != http.StatusOK {
		t.Fatalf("expected 200 with matched=false parity report, got %d (%s)", status, raw)
	}
	if err := json.Unmarshal(raw, &huddleReport); err != nil {
		t.Fatal(err)
	}
	if huddleReport.LiveParity == nil || !huddleReport.LiveParity.Checked || huddleReport.LiveParity.Matched {
		t.Fatalf("expected liveParity.Matched=false, got %#v", huddleReport.LiveParity)
	}

	// 8. POST /api/playbook/validate (valid + strict unknown field rejection)
	status, raw = doJSONRequest(t, srv, http.MethodPost, "/api/playbook/validate", fearless.ValidateRequest{
		GameNumber:        3,
		LockedChampionIDs: []string{"Azir"},
		Branches: []fearless.PlaybookBranch{
			{ID: "b1", TargetOpener: "Azir"},
			{ID: "b2", TargetOpener: "Skarner"},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("POST /api/playbook/validate status=%d body=%s", status, raw)
	}
	var valResp fearless.ValidateResponse
	if err := json.Unmarshal(raw, &valResp); err != nil {
		t.Fatal(err)
	}
	if len(valResp.Results) != 2 || valResp.Results[0].Status != "blocked" || valResp.Results[1].Status != "legal" {
		t.Fatalf("unexpected validate response: %#v", valResp)
	}

	status, _ = doJSONRequest(t, srv, http.MethodPost, "/api/playbook/validate", map[string]any{
		"gameNumber": 3,
		"unknownKey": true,
	})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 on unknown JSON field, got %d", status)
	}

	// 9. Missing API key returns 503 UPSTREAM_UNAVAILABLE on verifyLive=true.
	noKeySrv, err := NewServer(Config{Index: idx})
	if err != nil {
		t.Fatal(err)
	}
	status, raw = doJSONRequest(t, noKeySrv, http.MethodGet, "/api/series/s2/huddle?verifyLive=true", nil)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when GRID_API_KEY missing, got %d (%s)", status, raw)
	}

	// Confirm WarmDefaultCohort updates /api/health ready=true.
	srv.WarmDefaultCohort(context.Background())
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		_, raw = doJSONRequest(t, srv, http.MethodGet, "/api/health", nil)
		_ = json.Unmarshal(raw, &health)
		if health.Archive.DefaultCohort.Ready {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !health.Archive.DefaultCohort.Ready || health.Archive.DefaultCohort.VerifiedSeries != 2 {
		t.Fatalf("expected defaultCohort.ready=true after WarmDefaultCohort, got %#v", health.Archive.DefaultCohort)
	}
}
