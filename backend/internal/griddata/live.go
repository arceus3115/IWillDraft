package griddata

import (
	"context"
	"fmt"
	"strings"
	"time"

	grid "github.com/arceus3115/grid-framework"
)

// LiveParityResult summarizes agreement between the GRID Series State API and the local archive.
type LiveParityResult struct {
	Checked                bool   `json:"checked"`
	Matched                bool   `json:"matched"`
	OrderedActionsMatched  int    `json:"orderedActionsMatched"`
	TeamGameDragonsMatched int    `json:"teamGameDragonsMatched"`
	Error                  string `json:"error,omitempty"`
}

// FetchRecentSeries queries GRID Central Data for the most recent LoL series.
func FetchRecentSeries(ctx context.Context, apiKey string, limit int) ([]grid.Series, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return nil, fmt.Errorf("GRID_API_KEY is required")
	}
	if limit <= 0 {
		limit = 5
	}
	client := grid.NewClient(key, grid.WithTimeout(15*time.Second))
	now := time.Now().UTC().Format(time.RFC3339)
	page, err := grid.AllSeriesWithForm(ctx, client, grid.AllSeriesParams{
		Page:           grid.PageParams{First: grid.Int(limit)},
		OrderBy:        grid.SeriesOrderByStartTimeScheduled,
		OrderDirection: grid.OrderDirectionDesc,
		Filter: &grid.SeriesFilter{
			TitleID:            grid.String(grid.TitleIDLeagueOfLegends),
			StartTimeScheduled: &grid.DateTimeFilter{LTE: &now},
		},
	}, grid.NewForm[grid.Series](grid.Scalars("id", "startTimeScheduled")))
	if err != nil {
		return nil, fmt.Errorf("Central Data: %w", err)
	}
	return page.Nodes(), nil
}

// FetchSeriesState retrieves a completed DraftSeries from the GRID Series State API.
func FetchSeriesState(ctx context.Context, apiKey, seriesID string) (DraftSeries, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		return DraftSeries{}, fmt.Errorf("GRID_API_KEY is required")
	}
	if strings.TrimSpace(seriesID) == "" {
		return DraftSeries{}, fmt.Errorf("series ID is required")
	}
	client := grid.NewClient(key, grid.WithTimeout(15*time.Second))
	state, err := grid.SeriesStateWithForm(ctx, client, seriesID, DraftForm)
	if err != nil {
		return DraftSeries{}, fmt.Errorf("Series State for %s: %w", seriesID, err)
	}
	return state, nil
}

// CompareDrafts verifies exact parity between a live GRID Series State response and an archived series
// across game counts, all ordered draft actions, and per-team dragon counts and first-dragon credit.
func CompareDrafts(series MatchSeries, apiState, archiveState DraftSeries) (LiveParityResult, error) {
	if len(apiState.Games) != len(archiveState.Games) {
		return LiveParityResult{}, fmt.Errorf("API and archive game counts differ (%d vs %d)", len(apiState.Games), len(archiveState.Games))
	}
	if len(apiState.Games) != len(series.Games) {
		return LiveParityResult{}, fmt.Errorf("API game count (%d) differs from index (%d)", len(apiState.Games), len(series.Games))
	}

	totalActions := 0
	teamTotals := 0
	for i, game := range apiState.Games {
		otherGame := archiveState.Games[i]
		if len(game.Actions) != len(otherGame.Actions) {
			return LiveParityResult{}, fmt.Errorf("API and archive draft action counts differ in Game %d", game.Number)
		}
		for j, action := range game.Actions {
			other := otherGame.Actions[j]
			if action.Number != other.Number || action.Kind != other.Kind ||
				action.Drafter.ID != other.Drafter.ID || action.Champion.ID != other.Champion.ID {
				return LiveParityResult{}, fmt.Errorf("API and archive differ at Game %d action %d", game.Number, action.Number)
			}
			totalActions++
		}
		archiveTeams := map[string]DraftTeam{}
		for _, team := range otherGame.Teams {
			archiveTeams[team.ID] = team
		}
		for _, team := range game.Teams {
			other, ok := archiveTeams[team.ID]
			if !ok {
				return LiveParityResult{}, fmt.Errorf("API and archive team IDs differ in Game %d", game.Number)
			}
			fromAPI, err := team.Dragons()
			if err != nil {
				return LiveParityResult{}, err
			}
			fromArchive, err := other.Dragons()
			if err != nil {
				return LiveParityResult{}, err
			}
			if fromAPI != fromArchive {
				return LiveParityResult{}, fmt.Errorf("API and archive dragon totals differ in Game %d for team %s", game.Number, team.ID)
			}
			teamTotals++
		}
	}
	return LiveParityResult{
		Checked:                true,
		Matched:                true,
		OrderedActionsMatched:  totalActions,
		TeamGameDragonsMatched: teamTotals,
	}, nil
}
