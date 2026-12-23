package shoreline

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
)

// OriginalChart reconstructs the ordering of version 1 saves. Only tides need
// the old bridge order, but checking each saved lane against the original walk
// also distinguishes a retired crossing from a damaged save.
func OriginalChart(board *clicks.Ground) []organism.Passage {
	// Undo only the seven landing changes to bridges-ea57ae09.json.
	previous := map[[2]uint32][2]uint32{
		{1000114, 1000115}: {2178, 1000114},
		{25416, 25588}:     {25588, 28126},
		{122963, 123162}:   {123162, 124082},
		{140430, 140892}:   {135477, 140430},
		{136466, 136726}:   {136726, 139956},
		{341515, 342257}:   {334796, 342257},
		{1003047, 1003203}: {1002241, 1003203},
	}
	var chart []organism.Passage
	for a := uint32(1); a <= board.Tiles(); a++ {
		for _, b := range board.Bridges().Across(a) {
			if a >= b {
				continue
			}
			ends := [2]uint32{a, b}
			if old, ok := previous[ends]; ok && board.Name() == "earth-2" {
				ends = old
			}
			chart = append(chart, walk(board.Geography(), ends[0], ends[1], func(uint32, uint32) bool { return true }))
		}
	}
	slices.SortFunc(chart, func(a, b organism.Passage) int { return slices.Compare(a[0][:], b[0][:]) })
	return chart
}
