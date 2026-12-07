package huddle

import (
	"encoding/json"
	"fmt"
	"slices"

	"iwilldraft/backend/internal/griddata"
)

const (
	// Minute15 is the 15-minute mark in game clock seconds.
	Minute15 = 15 * 60
	// MaxSampleAge bounds how far back from a target second a bilateral gold sample remains valid.
	MaxSampleAge = 15
	// DragonObjectiveID is the GRID objective identifier for Elemental/Elder Drakes.
	DragonObjectiveID = "slayDragon"
)

// GoldFrame captures bilateral team totalMoneyEarned at a single game clock second.
type GoldFrame struct {
	Second int
	Gold   map[string]int
}

// DragonCapture records a reconciled dragon kill event.
type DragonCapture struct {
	Second int
	Team   string
}

// GameTimeline accumulates bilateral gold frames and dragon captures while streaming a series.
type GameTimeline struct {
	Frames    map[int]GoldFrame
	Dragons   []DragonCapture
	Seen      map[string]bool
	BadDragon bool
}

// PerformanceGame holds extracted early-game gold and reconciled dragon telemetry for one game.
type PerformanceGame struct {
	Series                          griddata.MatchSeries
	Number                          int
	Blue, Red, BlueName, RedName    string
	Winner                          string
	At15, BeforeDragon, AfterDragon GoldFrame
	FirstDragon                     DragonCapture
	DragonVerified                  bool
}

// NewTimelines allocates per-game timeline accumulators for a series.
func NewTimelines(series griddata.MatchSeries) map[string]*GameTimeline {
	timelines := make(map[string]*GameTimeline, len(series.Games))
	for _, game := range series.Games {
		timelines[game.ID] = &GameTimeline{
			Frames: map[int]GoldFrame{},
			Seen:   map[string]bool{},
		}
	}
	return timelines
}

// ObservePerformance records early-game bilateral gold snapshots and dragon kill/rollback events.
func ObservePerformance(timelines map[string]*GameTimeline, event griddata.ArchiveEvent) error {
	var state struct {
		Games []struct {
			ID       string `json:"id"`
			Finished bool   `json:"finished"`
			Clock    *struct {
				Second int `json:"currentSeconds"`
			} `json:"clock"`
			Teams []struct {
				ID   string `json:"id"`
				Gold *int   `json:"totalMoneyEarned"`
			} `json:"teams"`
		} `json:"games"`
	}
	if err := json.Unmarshal(event.State, &state); err != nil {
		return fmt.Errorf("decode gameplay state: %w", err)
	}
	for _, game := range state.Games {
		timeline := timelines[game.ID]
		if timeline == nil || game.Finished || game.Clock == nil || game.Clock.Second < 1 {
			continue
		}
		second := game.Clock.Second
		if second <= Minute15 && len(game.Teams) == 2 {
			first, secondTeam := game.Teams[0], game.Teams[1]
			if first.ID != "" && secondTeam.ID != "" && first.ID != secondTeam.ID && first.Gold != nil && secondTeam.Gold != nil {
				timeline.Frames[second] = GoldFrame{
					Second: second,
					Gold:   map[string]int{first.ID: *first.Gold, secondTeam.ID: *secondTeam.Gold},
				}
			}
		}
		if len(state.Games) == 1 {
			timeline.observeDragon(event, second)
		}
	}
	return nil
}

func (t *GameTimeline) observeDragon(event griddata.ArchiveEvent, second int) {
	if event.Kind != "player-completed-slayDragon" && event.Kind != "player-!completed-slayDragon" {
		return
	}
	if event.ID == "" || event.Actor.State.Team == "" {
		t.BadDragon = true
		return
	}
	if t.Seen[event.ID] {
		return
	}
	t.Seen[event.ID] = true
	team := event.Actor.State.Team
	if event.Kind == "player-completed-slayDragon" {
		t.Dragons = append(t.Dragons, DragonCapture{Second: second, Team: team})
		return
	}
	for i := len(t.Dragons) - 1; i >= 0; i-- {
		if t.Dragons[i].Team == team {
			t.Dragons = slices.Delete(t.Dragons, i, i+1)
			return
		}
	}
	t.BadDragon = true
}

func (t *GameTimeline) frameAt(second int, blue, red string) GoldFrame {
	for clock := second; clock >= second-MaxSampleAge; clock-- {
		frame := t.Frames[clock]
		_, hasBlue := frame.Gold[blue]
		_, hasRed := frame.Gold[red]
		if hasBlue && hasRed {
			return frame
		}
	}
	return GoldFrame{}
}

// PreparePerformance reconciles streamed timelines with final seriesState objective totals.
func PreparePerformance(series griddata.MatchSeries, state griddata.DraftSeries, timelines map[string]*GameTimeline) ([]PerformanceGame, error) {
	if len(state.Games) != len(series.Games) {
		return nil, fmt.Errorf("series %s game count mismatch (%d vs %d)", series.ID, len(state.Games), len(series.Games))
	}
	performance := make([]PerformanceGame, 0, len(series.Games))
	for i, game := range state.Games {
		index := series.Games[i]
		record := PerformanceGame{Series: series, Number: game.Number, Winner: index.WinnerTeamID}
		summaries := map[string]griddata.DragonSummary{}
		for _, team := range game.Teams {
			stat, err := team.Dragons()
			if err != nil {
				return nil, err
			}
			summaries[team.ID] = stat
			switch team.Side {
			case "blue":
				record.Blue, record.BlueName = team.ID, team.Name
			case "red":
				record.Red, record.RedName = team.ID, team.Name
			}
		}
		t := timelines[game.ID]
		if t == nil {
			t = &GameTimeline{Frames: map[int]GoldFrame{}, Seen: map[string]bool{}}
		}
		record.At15 = t.frameAt(Minute15, record.Blue, record.Red)
		counts := map[string]int{}
		for _, capture := range t.Dragons {
			counts[capture.Team]++
		}
		slices.SortStableFunc(t.Dragons, func(a, b DragonCapture) int { return a.Second - b.Second })
		if len(t.Dragons) > 0 {
			record.FirstDragon = t.Dragons[0]
		}
		blue, red := summaries[record.Blue], summaries[record.Red]
		record.DragonVerified = !t.BadDragon && len(t.Dragons) == blue.Count+red.Count &&
			blue.Count == counts[record.Blue] && red.Count == counts[record.Red] &&
			blue.First == (record.FirstDragon.Team == record.Blue) && red.First == (record.FirstDragon.Team == record.Red)
		if record.DragonVerified && record.FirstDragon.Team != "" && record.FirstDragon.Second+120 <= Minute15 {
			record.BeforeDragon = t.frameAt(record.FirstDragon.Second-1, record.Blue, record.Red)
			record.AfterDragon = t.frameAt(record.FirstDragon.Second+120, record.Blue, record.Red)
		}
		performance = append(performance, record)
	}
	return performance, nil
}

// BlueGold returns Blue minus Red earned gold for the given bilateral frame.
func (g PerformanceGame) BlueGold(frame GoldFrame) int {
	return frame.Gold[g.Blue] - frame.Gold[g.Red]
}

// DragonStatus returns +1 if Blue took first dragon by 15:00, -1 if Red did, or 0 otherwise.
func (g PerformanceGame) DragonStatus() int {
	if g.FirstDragon.Second <= Minute15 {
		switch g.FirstDragon.Team {
		case g.Blue:
			return 1
		case g.Red:
			return -1
		}
	}
	return 0
}

// Eligible reports whether the game has complete GD@15, verified dragons, and a winner.
func (g PerformanceGame) Eligible() bool {
	return g.At15.Gold != nil && g.DragonVerified && (g.Winner == g.Red || g.Winner == g.Blue)
}

// MatchClock formats game seconds as M:SS.
func MatchClock(second int) string {
	return fmt.Sprintf("%d:%02d", second/60, second%60)
}
