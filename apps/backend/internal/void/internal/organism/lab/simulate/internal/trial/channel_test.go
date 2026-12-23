package trial_test

import (
	"bytes"
	"encoding/csv"
	"slices"
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab/simulate/internal/trial"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab/terrain"
)

func TestChannelCSVSeparatesCuttingFromClearing(t *testing.T) {
	a, err := terrain.Europe()
	if err != nil {
		t.Fatal(err)
	}
	run := func(seconds string) [][]string {
		t.Helper()
		p, err := trial.Parse([]string{"-scenario", "channel", "-style", "focused", "-players", "10", "-effort", "0,20,50", "-pattern", "rally", "-seconds", seconds, "-runs", "1", "-seed", "8601"})
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := trial.WriteCSV(&b, p.Play(a)); err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(&b).ReadAll()
		if err != nil || len(rows) != 4 {
			t.Fatal(err, len(rows))
		}
		return rows
	}
	rows := run("30")
	get := func(row int, name string) string { return rows[row][slices.Index(rows[0], name)] }
	if get(1, "landings_6s") != "24" || get(1, "first_gap_s") != "0.00" || get(1, "links_30s") != "24" {
		t.Fatal("unopposed", rows[1])
	}
	if get(2, "landings_6s") == "0" || get(2, "first_gap_s") == "0.00" || get(2, "gb_final") != get(2, "gb_30s") {
		t.Fatal("two attackers", rows[2])
	}
	if get(3, "landings_6s") != "0" || get(3, "gb_final") != "0" || get(3, "first_gap_s") != "6.00" {
		t.Fatal("five attackers", rows[3])
	}
	rows = run("4")
	if get(1, "landings_6s") != "" || get(1, "gb_30s") != "" {
		t.Fatal("unobserved times counted as zero", rows[1])
	}
}
