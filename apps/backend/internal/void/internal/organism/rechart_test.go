package organism

import (
	"errors"
	"slices"
	"testing"
)

func TestRechartMatchesShoresInsteadOfSlotNumbers(t *testing.T) {
	before := []Passage{{{1, 2}, {3, 4}}, {{5, 6}, {7, 8}}, {{9, 10}}}
	after := []Passage{{{9, 10}}, {{21, 22}, {23, 24}}, {{5, 6}, {17, 18}}}
	kept := savedLane{Index: 2, Ends: [2]uint32{5, 6}, Filament: Filament{From: 6, To: 5, Remaining: 3}}
	cut := savedLane{Index: 4, Ends: [2]uint32{9, 10}, Cut: 193}
	s := &Checkpoint{
		SeaClock: 200,
		Tides:    []savedTide{{Index: 0, Paid: 2}, {Index: 1, Paid: 1, Departure: 202}},
		Lanes: []savedLane{
			{Index: 0, Ends: [2]uint32{1, 2}, Filament: Filament{From: 1, To: 2}},
			kept,
			{Index: 3, Ends: [2]uint32{7, 8}, Filament: Filament{From: 7, To: 8, Remaining: Budding}},
			cut,
		},
	}
	upgrade, rollback := CrossingMaps(before, after)
	got, err := upgrade.Upgrade(s)
	if err != nil {
		t.Fatal(err)
	}
	if got.SeaClock != 200 || !slices.Equal(got.Tides, []savedTide{{Index: 2, Paid: 1, Departure: 202}}) {
		t.Fatal("moved an old launch to another beach", got.Tides)
	}
	if s.Lanes[1] != kept || s.Lanes[3] != cut || s.Tides[1].Index != 1 {
		t.Fatal("modified original save")
	}
	kept.Index, cut.Index = 3, 0
	if !slices.Equal(got.Lanes, []savedLane{kept, cut}) {
		t.Fatal("lost a crossing or moved a retired strand", got.Lanes)
	}
	added := savedLane{Index: 1, Ends: [2]uint32{21, 22}, Cut: 202}
	got.Lanes = append(got.Lanes, added)
	native := rollback.ForRollback(got)
	if !slices.Equal(got.Lanes, []savedLane{s.Lanes[1], s.Lanes[3]}) || !slices.Equal(got.Tides, s.Tides[1:]) {
		t.Fatal("rollback corrupted the original routes", got.Lanes, got.Tides)
	}
	if !slices.Equal(native.On(got).Lanes, []savedLane{kept, cut, added}) {
		t.Fatal("new crossing lost")
	}
}

func TestRechartRefusesCorruptSlotsEvenOnRetiredRoutes(t *testing.T) {
	old := []Passage{{{1, 2}}}
	upgrade, _ := CrossingMaps(old, nil)
	for _, s := range []Checkpoint{
		{Tides: []savedTide{{Index: -1}}},
		{Tides: []savedTide{{Index: 1}}},
		{Lanes: []savedLane{{Index: 1, Ends: [2]uint32{1, 2}}}},
		{Lanes: []savedLane{{Index: 0, Ends: [2]uint32{1, 3}}}},
	} {
		if _, err := upgrade.Upgrade(&s); !errors.Is(err, ErrCheckpoint) {
			t.Fatal("damaged route accepted", err)
		}
	}
}
