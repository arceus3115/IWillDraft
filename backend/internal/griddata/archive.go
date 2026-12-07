package griddata

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"

	grid "github.com/arceus3115/grid-framework"
)

const dragonObjectiveID = "slayDragon"

// DraftForm decodes and normalizes a completed seriesState payload from either GRID API or archive.
var DraftForm = grid.Transform(grid.NewForm[DraftSeries](grid.Select(
	grid.Scalar("id"), grid.Scalar("finished"), grid.Scalar("valid"),
	grid.Field("games",
		grid.Scalar("id"), grid.Scalar("sequenceNumber"), grid.Scalar("finished"),
		grid.Field("teams", grid.Scalar("id"), grid.Scalar("name"), grid.Scalar("side"),
			grid.Field("objectives", grid.Scalar("id"), grid.Scalar("completionCount"), grid.Scalar("completedFirst")),
		),
		grid.Field("draftActions",
			grid.Scalar("sequenceNumber"), grid.Scalar("type"),
			grid.Field("drafter", grid.Scalar("id")),
			grid.Field("draftable", grid.Scalar("id"), grid.Scalar("name")),
		),
	),
)), func(series DraftSeries) (DraftSeries, error) {
	if series.ID == "" || !series.Valid || !series.Finished || len(series.Games) == 0 {
		return DraftSeries{}, fmt.Errorf("series state lacks a valid completed series")
	}
	slices.SortFunc(series.Games, func(a, b DraftGame) int { return a.Number - b.Number })
	for _, game := range series.Games {
		slices.SortFunc(game.Actions, func(a, b DraftAction) int { return int(a.Number - b.Number) })
	}
	return series, nil
})

// Dragons extracts a team's total dragon captures and first-dragon credit.
func (t DraftTeam) Dragons() (DragonSummary, error) {
	for _, objective := range t.Objectives {
		if objective.ID == dragonObjectiveID {
			count, err := objective.Count.Int64()
			if err != nil || count < 0 {
				return DragonSummary{}, fmt.Errorf("invalid dragon count for team %s", t.ID)
			}
			return DragonSummary{Count: int(count), First: objective.First}, nil
		}
	}
	return DragonSummary{}, nil
}

// ScanFinalState streams a GRID JSONL feed for the requested session, invokes observe on each
// non-null event state, and returns the final full seriesState snapshot.
func ScanFinalState(source io.Reader, indexSession int, observe func(ArchiveEvent) error) (json.RawMessage, error) {
	reader := bufio.NewScanner(source)
	reader.Buffer(make([]byte, 128<<10), 32<<20)
	var final json.RawMessage
	session, prior := 1, 0
	for reader.Scan() {
		var envelope struct {
			Sequence int            `json:"sequenceNumber"`
			Events   []ArchiveEvent `json:"events"`
		}
		if err := json.Unmarshal(reader.Bytes(), &envelope); err != nil {
			return nil, err
		}
		if envelope.Sequence == 1 && prior > 0 {
			session++
		}
		prior = envelope.Sequence
		if session != indexSession {
			continue
		}
		for _, event := range envelope.Events {
			if len(event.State) == 0 || string(event.State) == "null" {
				continue
			}
			if event.Full {
				final = event.State
			}
			if observe != nil {
				if err := observe(event); err != nil {
					return nil, err
				}
			}
		}
	}
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if final == nil {
		return nil, fmt.Errorf("session %d lacks a full series state", indexSession)
	}
	return final, nil
}

// LoadArchive decompresses a series .jsonl.zst archive on the fly using zstd without writing
// anything to disk and decodes the validated DraftSeries.
func LoadArchive(ctx context.Context, root string, series MatchSeries, observe func(ArchiveEvent) error) (DraftSeries, error) {
	if len(series.Games) == 0 {
		return DraftSeries{}, fmt.Errorf("series %s has no indexed games", series.ID)
	}
	cmd := exec.CommandContext(ctx, "zstd", "-dc", filepath.Join(root, series.File))
	output, err := cmd.StdoutPipe()
	if err != nil {
		return DraftSeries{}, err
	}
	if err := cmd.Start(); err != nil {
		return DraftSeries{}, err
	}
	final, readErr := ScanFinalState(output, series.Games[0].Session, observe)
	if readErr != nil {
		output.Close()
		cmd.Wait()
		return DraftSeries{}, readErr
	}
	if err := cmd.Wait(); err != nil {
		return DraftSeries{}, err
	}
	draft, err := DraftForm.Decode(final)
	if err != nil {
		return DraftSeries{}, err
	}
	if draft.ID != series.ID || len(draft.Games) != len(series.Games) {
		return DraftSeries{}, fmt.Errorf("archive disagrees with index on series ID or game count")
	}
	return draft, nil
}
