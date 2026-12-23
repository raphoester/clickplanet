//go:build testing

package world

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

var opening = MapVersion{Epoch: 17, Seq: 3}

// Two flags occupy a third country's land. The last site in the core is
// unclaimed. The outside has a capital, a shield, a lock and a fresh claim.
func fixture(t *testing.T) (Board, []TileSnapshot) {
	t.Helper()
	owners := []string{"", "fr", "fr", "fr", "de", "de", "de", "", "", "", "fr", "de", ""}
	tiles := make([]TileSnapshot, len(owners))
	for i, owner := range owners {
		tiles[i] = TileSnapshot{ID: uint32(i), Settled: owner != ""}
	}
	tiles[10].Shields = 1
	tiles[11].Locked = true
	borders, err := cpterrain.NewBorders("test", []uint16{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, []string{"", "be"})
	if err != nil {
		t.Fatal(err)
	}
	edges := []cpterrain.Edge{}
	for id := uint32(2); id <= 7; id++ {
		edges = append(edges, cpterrain.Edge{From: 1, To: id})
	}
	for id := uint32(8); id <= 12; id++ {
		edges = append(edges, cpterrain.Edge{From: 2, To: id})
	}
	ground := cpterrain.LinkedGround(borders, cpterrain.NewCapitals(map[string]uint32{"be": 9}), edges)
	board := Board{
		World: true, Epoch: opening.Epoch, Ground: ground,
		Read:      func(id uint32) TileSnapshot { return tiles[id] },
		Protected: func(id uint32) bool { return id == 12 },
	}
	return board, tiles
}

func start(t *testing.T, b Board) *Front {
	t.Helper()
	f, err := New(b, organism.DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Start(opening, 1); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestHeartEnergyChangesReachTheMapWithoutAHit(t *testing.T) {
	b, _ := fixture(t)
	f := start(t, b)
	cells := make(map[uint32]organism.Tissue)
	for _, cell := range f.Snapshot().Cells {
		cells[cell.ID] = cell
		if cell.ID != 1 && cell.Capacity != 0 {
			t.Fatalf("ordinary tissue carries an energy meter: %+v", cell)
		}
	}
	if young := cells[1]; young.HP != 18 || young.Capacity != 36 {
		t.Fatalf("wrong young heart: %+v", young)
	}
	h := f.invasion.Hearts[1]
	for _, test := range []struct {
		reserve, capacity int
		mature            bool
	}{{1, 36, false}, {1, 144, true}, {52, 144, true}} {
		h.Reserve, h.Mature = test.reserve, test.mature
		delta := f.Changes(cells, nil)
		if len(delta.Cells) != 1 || delta.Cells[0].ID != 1 || delta.Cells[0].HP != test.reserve || delta.Cells[0].Capacity != test.capacity {
			t.Fatalf("wrong energy update: %+v", delta.Cells)
		}
		cells[1] = delta.Cells[0]
		if again := f.Changes(cells, nil); len(again.Cells) != 0 {
			t.Fatal("sent unchanged heart energy")
		}
	}
}

func TestWorldOnlyAndExclusions(t *testing.T) {
	b, tiles := fixture(t)
	for _, id := range []uint32{0, 9, 10, 11, 12, 13} {
		if b.Site(id) != organism.Protected {
			t.Fatalf("unprotected tile %d", id)
		}
	}
	if b.Site(7) != organism.Vacant || b.Site(2) != organism.Settled {
		t.Fatal("read geography instead of holder")
	}
	arena := b
	arena.World = false
	if _, err := New(arena, organism.DefaultRules()); !errors.Is(err, ErrBoard) {
		t.Fatal(err)
	}
	f := start(t, b)
	for range 40 {
		f.Beat(10)
	}
	if !f.Covered(8) || len(f.invasion.Cells) != 8 {
		t.Fatal("incorrect expansion", f.invasion.Tiles())
	}
	f.Stop(opening)
	tiles[2].Locked = true
	if err := f.Start(MapVersion{Epoch: 17, Seq: 100}, 1); !errors.Is(err, organism.ErrSeed) || f.Active() {
		t.Fatal("partial launch over a locked territory")
	}
}

func TestFailedMatureOpeningLeavesTheWorldAlone(t *testing.T) {
	b, tiles := fixture(t)
	before := slices.Clone(tiles)
	f, err := New(b, organism.DefaultRules())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.StartMature(opening, 1); !errors.Is(err, organism.ErrMatureSite) {
		t.Fatal("the site has space for a young heart only", err)
	}
	if f.Active() || !slices.Equal(tiles, before) || f.Snapshot().Opening != (MapVersion{}) {
		t.Fatal("failed opening changed a claim or consumed a map version")
	}
	if err := f.Start(opening, 1); err != nil {
		t.Fatal("could not launch at a valid site with the same version", err)
	}
}

func TestStrikeRejectsStaleAndUnpaidTargets(t *testing.T) {
	b, _ := fixture(t)
	f := start(t, b)
	paid := 0
	pay := func() bool { paid++; return true }
	if _, ok := f.Target(1); ok {
		t.Fatal("centre exposed")
	}
	target, ok := f.Target(2)
	if !ok {
		t.Fatal("missing edge")
	}
	frame := f.Snapshot()
	if frame.Opening != opening || len(frame.Cells) != 7 || frame.Cells[1].Born != target.Born || !frame.Cells[1].Open {
		t.Fatal("a client cannot address the exposed target")
	}
	frame.Cells[1].HP = 0
	if f.Snapshot().Cells[1].HP != organism.Armor {
		t.Fatal("a snapshot aliases authoritative tissue")
	}
	if f.Strike(target, func() bool { return false }).Hit {
		t.Fatal("dry bank hit")
	}
	for i := range organism.Armor {
		impact := f.Strike(target, pay)
		if !impact.Hit || impact.Liberated != (i == organism.Armor-1) {
			t.Fatalf("strike %d: %+v", i, impact)
		}
	}
	if f.Strike(target, pay).Hit || paid != organism.Armor {
		t.Fatal("paid twice for a freed tile")
	}
	f.Beat(2)
	if f.invasion.Power != organism.Smooth(0, 5/organism.Period.Seconds(), organism.Period, 5*time.Second) {
		t.Fatal("unpaid activity, missing clicks or counted a strike twice")
	}
	f.Beat(0)
	replacement, ok := f.Target(2)
	if !ok || replacement.Born == target.Born || f.Strike(target, pay).Hit {
		t.Fatal("late strike hit a regrown lobe")
	}
	if err := f.Start(opening, 1); !errors.Is(err, ErrRunning) {
		t.Fatal(err)
	}
	if !f.Stop(opening) || f.Active() {
		t.Fatal("did not stop manually")
	}
	if err := f.Start(opening, 1); !errors.Is(err, ErrVersion) {
		t.Fatal("reused an old opening")
	}
	if err := f.Start(MapVersion{Epoch: 18, Seq: 8}, 1); !errors.Is(err, ErrVersion) {
		t.Fatal("stale epoch accepted")
	}
	if err := f.Start(MapVersion{Epoch: 17, Seq: 8}, 1); err != nil {
		t.Fatal(err)
	}
	if f.Stop(opening) || f.Strike(target, pay).Hit || paid != organism.Armor {
		t.Fatal("previous event affected new one")
	}
}

func TestReferenceRateFrozenForTheEvent(t *testing.T) {
	b, _ := fixture(t)
	rules := organism.DefaultRules()
	f, err := New(b, rules)
	if err != nil {
		t.Fatal(err)
	}
	for range 72 * time.Hour / organism.Period {
		f.Beat(3)
	}
	want := (rules.Typical + 2) / 2
	if err := f.Start(opening, 1); err != nil {
		t.Fatal(err)
	}
	baseline := f.invasion.Rules.Typical
	if math.Abs(baseline-want) > 1e-8 {
		t.Fatalf("three-day average %g, expected %g", baseline, want)
	}
	for range 100 {
		f.Beat(20)
	}
	if f.invasion.Rules.Typical != baseline || f.history.Average <= baseline {
		t.Fatal("the invasion moved its own reference")
	}
}
