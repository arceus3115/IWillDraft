package griddata

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDraftFormSelectsIndexedSessionAndNormalizesSequence(t *testing.T) {
	feed := strings.NewReader(`{"sequenceNumber":1,"events":[{"includesFullState":true,"seriesState":{"id":"match","valid":true,"finished":true,"games":[{"sequenceNumber":1,"finished":true,"draftActions":[{"sequenceNumber":"8"},{"sequenceNumber":7}]}]}}]}
{"sequenceNumber":2,"events":[{"includesFullState":false,"seriesState":{"id":"partial"}}]}
{"sequenceNumber":1,"events":[{"includesFullState":true,"seriesState":{"id":"match","valid":false,"finished":true}}]}`)
	raw, err := ScanFinalState(feed, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	state, err := DraftForm.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	actions := state.Games[0].Actions
	if actions[0].Number != 7 || actions[1].Number != 8 {
		t.Fatalf("mixed sequence encodings were not ordered: %v", actions)
	}
}

func TestLoadArchiveStreamsZstdFeed(t *testing.T) {
	if _, err := exec.LookPath("zstd"); err != nil {
		t.Skip("zstd binary not found in PATH")
	}

	root := t.TempDir()
	zstPath := filepath.Join(root, "lol", "events_s1_grid.jsonl.zst")
	if err := os.MkdirAll(filepath.Dir(zstPath), 0o755); err != nil {
		t.Fatal(err)
	}

	jsonl := `{"sequenceNumber":1,"events":[{"id":"e1","type":"series-started-game","includesFullState":true,"seriesState":{"id":"s1","valid":true,"finished":true,"games":[{"id":"g1","sequenceNumber":1,"finished":true,"teams":[{"id":"t1","name":"Cloud9 Kia","side":"blue","objectives":[{"id":"slayDragon","completionCount":2,"completedFirst":true}]},{"id":"t2","name":"FlyQuest","side":"red","objectives":[{"id":"slayDragon","completionCount":1,"completedFirst":false}]}],"draftActions":[{"sequenceNumber":7,"type":"pick","drafter":{"id":"t1"},"draftable":{"id":"Azir","name":"Azir"}}]}]}}]}` + "\n"

	cmd := exec.Command("zstd", "-q", "-o", zstPath)
	cmd.Stdin = strings.NewReader(jsonl)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to create test zstd fixture: %v (%s)", err, string(out))
	}

	series := MatchSeries{
		ID:   "s1",
		File: "lol/events_s1_grid.jsonl.zst",
		Games: []MatchGame{
			{ID: "g1", Number: 1, Session: 1},
		},
	}

	observed := 0
	state, err := LoadArchive(context.Background(), root, series, func(ev ArchiveEvent) error {
		observed++
		return nil
	})
	if err != nil {
		t.Fatalf("LoadArchive failed: %v", err)
	}
	if observed != 1 || state.ID != "s1" || len(state.Games) != 1 {
		t.Fatalf("unexpected decoded state: observed=%d state=%#v", observed, state)
	}
	dragons, err := state.Games[0].Teams[0].Dragons()
	if err != nil || dragons.Count != 2 || !dragons.First {
		t.Fatalf("unexpected dragon summary: %#v, err=%v", dragons, err)
	}
}
