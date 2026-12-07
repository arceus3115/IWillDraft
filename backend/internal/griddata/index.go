package griddata

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const defaultRosterLag = 4 * time.Hour

func readCSV(path string, read func(map[string]string) error, required ...string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	header[0] = strings.TrimPrefix(header[0], "\ufeff")
	for _, field := range required {
		if !slices.Contains(header, field) {
			return fmt.Errorf("%s: missing column %q", path, field)
		}
	}
	for row := 2; ; row++ {
		values, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s row %d: %w", path, row, err)
		}
		record := make(map[string]string, len(header))
		for i, field := range header {
			record[field] = values[i]
		}
		if err := read(record); err != nil {
			return fmt.Errorf("%s row %d: %w", path, row, err)
		}
	}
}

func splitSemicolonList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "; ")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseOptionalInt(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	return strconv.Atoi(raw)
}

// LoadIndex loads LoL metadata and validated Fearless series from a local GRID starter directory.
func LoadIndex(root string) (*Index, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("GRID data directory is required")
	}

	seriesMap := map[string]*MatchSeries{}
	err := readCSV(filepath.Join(root, "lol", "series.csv"), func(row map[string]string) error {
		id := row["series_id"]
		seriesMap[id] = &MatchSeries{
			ID:    id,
			Event: row["event"],
			Stage: row["stage"],
			File:  row["file"],
		}
		return nil
	}, "series_id", "event", "stage", "file")
	if err != nil {
		return nil, err
	}

	teams := map[string]TeamInfo{}
	err = readCSV(filepath.Join(root, "meta", "teams.csv"), func(row map[string]string) error {
		if row["title"] != "lol" {
			return nil
		}
		count, err := parseOptionalInt(row["series_count"])
		if err != nil {
			return err
		}
		id := row["team_id"]
		teams[id] = TeamInfo{
			ID:          id,
			Name:        row["name"],
			OtherNames:  splitSemicolonList(row["other_names"]),
			SeriesCount: count,
			Events:      splitSemicolonList(row["events"]),
			FirstSeen:   row["first_seen"],
			LastSeen:    row["last_seen"],
		}
		return nil
	}, "title", "team_id", "name", "other_names", "series_count", "events", "first_seen", "last_seen")
	if err != nil {
		return nil, err
	}

	champions := map[string]ChampionInfo{}
	err = readCSV(filepath.Join(root, "meta", "characters.csv"), func(row map[string]string) error {
		if row["title"] != "lol" {
			return nil
		}
		played, err := parseOptionalInt(row["games_played"])
		if err != nil {
			return err
		}
		id := row["character_id"]
		champions[id] = ChampionInfo{
			ID:          id,
			Name:        row["name"],
			GamesPlayed: played,
		}
		return nil
	}, "title", "character_id", "name", "games_played")
	if err != nil {
		return nil, err
	}

	type gameKey struct{ series, session, game string }
	rosters := map[gameKey][]Appearance{}
	err = readCSV(filepath.Join(root, "meta", "rosters.csv"), func(row map[string]string) error {
		if row["title"] == "lol" && row["participation_status"] == "active" {
			key := gameKey{row["series_id"], row["session"], row["game_id"]}
			rosters[key] = append(rosters[key], Appearance{
				PlayerID:     row["player_id"],
				PlayerName:   row["player_name"],
				ChampionID:   row["character_id"],
				ChampionName: row["character_name"],
				TeamID:       row["team_id"],
				TeamName:     row["team_name"],
				Side:         row["side"],
			})
		}
		return nil
	}, "title", "series_id", "session", "game_id", "team_id", "team_name", "side", "player_id", "player_name", "character_id", "character_name", "participation_status")
	if err != nil {
		return nil, err
	}

	err = readCSV(filepath.Join(root, "meta", "games.csv"), func(row map[string]string) error {
		s := seriesMap[row["series_id"]]
		if row["title"] != "lol" || s == nil || row["finished"] != "True" || row["session_valid"] != "True" {
			return nil
		}
		number, err := strconv.Atoi(row["game_number"])
		if err != nil {
			return err
		}
		session, err := strconv.Atoi(row["session"])
		if err != nil {
			return err
		}
		started, err := time.Parse(time.RFC3339Nano, row["started_at"])
		if err != nil {
			return err
		}
		players := rosters[gameKey{s.ID, row["session"], row["game_id"]}]
		s.Games = append(s.Games, MatchGame{
			ID:           row["game_id"],
			Patch:        row["patch"],
			WinnerTeamID: row["winner_team_id"],
			Number:       number,
			Session:      session,
			Started:      started,
			Players:      players,
		})
		return nil
	}, "title", "series_id", "session", "session_valid", "game_id", "game_number", "patch", "started_at", "finished", "winner_team_id")
	if err != nil {
		return nil, err
	}

	var matches []MatchSeries
	seriesByID := map[string]MatchSeries{}
	for _, s := range seriesMap {
		slices.SortFunc(s.Games, func(a, b MatchGame) int { return a.Number - b.Number })
		if validHistory(*s) {
			s.Start = s.Games[0].Started
			s.LastGame = s.Games[len(s.Games)-1].Started
			matches = append(matches, *s)
			seriesByID[s.ID] = *s
		}
	}
	slices.SortFunc(matches, func(a, b MatchSeries) int {
		if order := a.Start.Compare(b.Start); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})

	return &Index{
		Root:       root,
		Series:     matches,
		SeriesByID: seriesByID,
		Teams:      teams,
		Champions:  champions,
	}, nil
}

func validHistory(s MatchSeries) bool {
	if len(s.Games) == 0 || len(s.Games) > 5 {
		return false
	}
	picked := map[string]bool{}
	for i, game := range s.Games {
		if game.Number != i+1 || game.Patch == "" || game.Session != s.Games[0].Session || len(game.Players) != 10 ||
			(i > 0 && !game.Started.After(s.Games[i-1].Started)) {
			return false
		}
		players := map[string]bool{}
		teams := map[string]int{}
		for _, p := range game.Players {
			if p.PlayerID == "" || p.ChampionID == "" || p.TeamID == "" || players[p.PlayerID] || picked[p.ChampionID] {
				return false
			}
			players[p.PlayerID], picked[p.ChampionID] = true, true
			teams[p.TeamID]++
		}
		if len(teams) != 2 {
			return false
		}
		for _, count := range teams {
			if count != 5 {
				return false
			}
		}
	}
	return true
}

// LatestRoster returns the 5 players from the team's most recent completed game whose series
// finished at least 4 hours before asOf (or overall latest game when asOf is zero).
func (idx *Index) LatestRoster(teamID string, asOf time.Time) []Entity {
	if idx == nil || teamID == "" {
		return nil
	}
	for i := len(idx.Series) - 1; i >= 0; i-- {
		s := idx.Series[i]
		if !asOf.IsZero() && !s.LastGame.Add(defaultRosterLag).Before(asOf) {
			continue
		}
		for j := len(s.Games) - 1; j >= 0; j-- {
			var roster []Entity
			for _, p := range s.Games[j].Players {
				if p.TeamID == teamID {
					roster = append(roster, Entity{ID: p.PlayerID, Name: p.PlayerName})
				}
			}
			if len(roster) == 5 {
				return roster
			}
		}
	}
	return nil
}

// TeamName returns the canonical display name for a team ID, falling back to the ID if unknown.
func (idx *Index) TeamName(teamID string) string {
	if idx != nil {
		if t, ok := idx.Teams[teamID]; ok && t.Name != "" {
			return t.Name
		}
	}
	return teamID
}

// ChampionName returns the canonical display name for a champion ID, falling back to the ID if unknown.
func (idx *Index) ChampionName(championID string) string {
	if idx != nil {
		if c, ok := idx.Champions[championID]; ok && c.Name != "" {
			return c.Name
		}
	}
	return championID
}
