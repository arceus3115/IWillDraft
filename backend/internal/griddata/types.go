package griddata

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// Entity represents a GRID identifier paired with its display name.
type Entity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// TeamInfo stores team metadata indexed from meta/teams.csv.
type TeamInfo struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	OtherNames  []string `json:"otherNames,omitempty"`
	SeriesCount int      `json:"seriesCount"`
	Events      []string `json:"events,omitempty"`
	FirstSeen   string   `json:"firstSeen,omitempty"`
	LastSeen    string   `json:"lastSeen,omitempty"`
}

// ChampionInfo stores champion metadata indexed from meta/characters.csv.
type ChampionInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	GamesPlayed int    `json:"gamesPlayed"`
}

// Appearance records one active player's champion and team assignment in a game.
type Appearance struct {
	PlayerID     string
	PlayerName   string
	ChampionID   string
	ChampionName string
	TeamID       string
	TeamName     string
	Side         string
}

// MatchGame represents one completed game from meta/games.csv joined with meta/rosters.csv.
type MatchGame struct {
	ID           string
	Patch        string
	WinnerTeamID string
	Number       int
	Session      int
	Started      time.Time
	Players      []Appearance
}

// MatchSeries represents one validated Fearless series in chronological order.
type MatchSeries struct {
	ID       string
	Event    string
	Stage    string
	File     string
	Start    time.Time
	LastGame time.Time
	Games    []MatchGame
}

// DraftSequence normalizes JSON string or integer sequence numbers from GRID feeds.
type DraftSequence int

func (s *DraftSequence) UnmarshalJSON(raw []byte) error {
	var number json.Number
	if err := json.Unmarshal(raw, &number); err != nil {
		return err
	}
	n, err := strconv.Atoi(string(number))
	if err != nil {
		return fmt.Errorf("invalid draft sequence: %w", err)
	}
	*s = DraftSequence(n)
	return nil
}

// DraftAction represents a single pick or ban step in a game's draft.
type DraftAction struct {
	Number   DraftSequence `json:"sequenceNumber"`
	Kind     string        `json:"type"`
	Drafter  Entity        `json:"drafter"`
	Champion Entity        `json:"draftable"`
}

// TeamObjective records final per-team objective statistics from GRID seriesState.
type TeamObjective struct {
	ID    string      `json:"id"`
	Count json.Number `json:"completionCount"`
	First bool        `json:"completedFirst"`
}

// DraftTeam represents one team's draft/objective state within a DraftGame.
type DraftTeam struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Side       string          `json:"side"`
	Objectives []teamObjectiveAlias `json:"objectives"`
}

type teamObjectiveAlias = TeamObjective

// DraftGame holds ordered draft actions and final team records for one game.
type DraftGame struct {
	ID       string        `json:"id"`
	Number   int           `json:"sequenceNumber"`
	Finished bool          `json:"finished"`
	Actions  []DraftAction `json:"draftActions"`
	Teams    []DraftTeam   `json:"teams"`
}

// DraftSeries holds the final validated series state decoded from GRID API or archive.
type DraftSeries struct {
	ID       string      `json:"id"`
	Finished bool        `json:"finished"`
	Valid    bool        `json:"valid"`
	Games    []DraftGame `json:"games"`
}

// ArchiveEvent represents a single event entry inside a GRID JSONL envelope.
type ArchiveEvent struct {
	ID    string          `json:"id"`
	Kind  string          `json:"type"`
	Full  bool            `json:"includesFullState"`
	State json.RawMessage `json:"seriesState"`
	Actor struct {
		State struct {
			Team string `json:"teamId"`
		} `json:"state"`
	} `json:"actor"`
}

// DragonSummary captures total dragon captures and first-dragon credit for a team.
type DragonSummary struct {
	Count int
	First bool
}

// Index holds the in-memory LoL metadata and series catalog loaded from STL_DATA_DIR.
type Index struct {
	Root       string
	Series     []MatchSeries
	SeriesByID map[string]MatchSeries
	Teams      map[string]TeamInfo
	Champions  map[string]ChampionInfo
}
