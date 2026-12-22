package trial_test

import (
	"bytes"
	"encoding/csv"
	"errors"
	"flag"
	"slices"
	"testing"
	"time"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/simulate/internal/trial"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/terrain"
)

func TestTrialInputs(t *testing.T) {
	for _, args := range [][]string{{"-seconds", "0"}, {"-seed", "-1"}, {"-players", "26"}, {"-effort", "20,101"}, {"-hearts", "7"}, {"-runs", "0"}, {"extra"}} {
		if _, err := trial.Parse(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	if _, err := trial.Parse([]string{"-help"}); !errors.Is(err, flag.ErrHelp) {
		t.Fatal(err)
	}
	for _, invalid := range []string{"6", "0=120", "-1=120", "5=49", "6=201", "15=200", "5=NaN"} {
		if _, err := trial.Parse([]string{"-scenario", "outbreak", "-seconds", "30", "-retune", invalid}); err == nil {
			t.Fatalf("accepted retune %q", invalid)
		}
	}
	if _, err := trial.Parse([]string{"-scenario", "campaign", "-retune", "6=200"}); err == nil {
		t.Fatal("an operator command entered a legacy campaign")
	}
}

func TestChangePowerDuringCombatOrMissTheOpportunity(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	a, err := terrain.Europe()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		retune  string
		applied bool
		want    int
	}{{"6=200", true, 200}, {"165=200", false, 100}} {
		p, err := trial.Parse([]string{"-scenario", "outbreak", "-seconds", "240", "-style", "focused", "-players", "25", "-pattern", "rally", "-effort", "100", "-seed", "8101", "-runs", "1", "-retune", tc.retune})
		if err != nil {
			t.Fatal(err)
		}
		for r, err := range p.Play(a) {
			if err != nil {
				t.Fatal(err)
			}
			if r.Retuned != tc.applied || r.Regulation.Strength != tc.want || r.InitialStrength != 100 || r.Final != 0 {
				t.Fatal(tc.retune, r.Retuned, r.Regulation, r.Final)
			}
		}
	}
}

// Full banks and simultaneous arrivals on both continents. Check that
// the initial rush can do lasting damage without ending the event in seconds.
func TestContractionKeepsCoordinatedRushesBeatable(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	board, err := terrain.Europe()
	if err != nil {
		t.Fatal(err)
	}
	p, err := trial.Parse([]string{
		"-scenario", "outbreak", "-players", "25", "-style", "focused", "-pattern", "rally",
		"-effort", "40,60,100", "-seed", "33201", "-runs", "9", "-seconds", "195",
	})
	if err != nil {
		t.Fatal(err)
	}
	const opening = organism.OpeningBeats * organism.Period
	times := make(map[int][]time.Duration)
	for r, err := range p.Play(board) {
		if err != nil {
			t.Fatal(err)
		}
		times[r.Effort] = append(times[r.Effort], r.Duration-opening)
		if r.Initial != organism.OpeningSize || r.InitialHearts != 12 || r.MaxRise > 60 || r.Early >= r.Initial {
			t.Fatalf("unexpected opening, early damage or growth budget: %+v", r)
		}
	}
	// The trial ends after three minutes of combat. With only 10 attackers the
	// majority of outbreaks should still be alive at that point.
	for _, tc := range []struct {
		effort    int
		low, high time.Duration
	}{{40, 180, 180}, {60, 135, 180}, {100, 65, 135}} {
		group := times[tc.effort]
		if len(group) != 9 {
			t.Fatalf("effort %d: got %d trials", tc.effort, len(group))
		}
		slices.Sort(group)
		median := group[len(group)/2]
		if median < tc.low*time.Second || median > tc.high*time.Second {
			t.Fatalf("effort %d: median %v outside %d–%d seconds: %v", tc.effort, median, tc.low, tc.high, group)
		}
	}
}

func TestTrialMatrixAndReproducibleCSV(t *testing.T) {
	a := &lab.Area{Centre: 1, Tiles: []lab.Tile{{ID: 1, Links: []uint32{2, 3, 4, 5, 6, 7}}}}
	for id := uint32(2); id <= 7; id++ {
		a.Tiles = append(a.Tiles, lab.Tile{ID: id, Links: []uint32{1}})
	}
	if err := a.Prepare(); err != nil {
		t.Fatal(err)
	}
	p, err := trial.Parse([]string{"-scenario", "contact", "-players", "1, 2", "-style", "mixed,focused", "-effort", "20,40", "-pattern", "sessions,rally", "-runs", "2", "-seed", "3001", "-seconds", "5"})
	if err != nil {
		t.Fatal(err)
	}
	var first, again bytes.Buffer
	for _, b := range []*bytes.Buffer{&first, &again} {
		if err := trial.WriteCSV(b, p.Play(a)); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(first.Bytes(), again.Bytes()) {
		t.Fatal("the same seed produced different CSV")
	}
	rows, err := csv.NewReader(&first).ReadAll()
	if err != nil || len(rows) != 33 {
		t.Fatalf("rows %d, error %v", len(rows), err)
	}
	for _, key := range []string{"initial_hearts", "births", "limit_seconds", "seed", "clicks", "strikes", "income", "typical"} {
		if !slices.Contains(rows[0], key) {
			t.Fatal("missing", key)
		}
	}
	for i, row := range rows[1:] {
		expected := []string{"3001", "3002"}[i%2]
		if row[slices.Index(rows[0], "seed")] != expected || row[slices.Index(rows[0], "initial_hearts")] != "1" {
			t.Fatalf("unmatched seeds or opening in %v", row)
		}
	}
	if err := trial.WriteCSV(&again, p.Play(nil)); !errors.Is(err, lab.ErrOptions) {
		t.Fatal("lost match error", err)
	}
}
