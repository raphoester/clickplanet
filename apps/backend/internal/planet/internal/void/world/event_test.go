//go:build testing

package world

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_territories_handler/territories_query"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var opening = clicks.MapVersion{Epoch: 17, Seq: 3}

// Two flags occupy a third country's land. The last site in the core is
// unclaimed. The outside has a capital, a shield, a lock and a fresh claim.
func fixture(t *testing.T) (Board, []clicks.TileSnapshot) {
	t.Helper()
	owners := []string{"", "fr", "fr", "fr", "de", "de", "de", "", "", "", "fr", "de", ""}
	tiles := make([]clicks.TileSnapshot, len(owners))
	for i, owner := range owners {
		tiles[i] = clicks.TileSnapshot{ID: uint32(i), Owner: owner}
	}
	tiles[2].Holder = cpsession.AccountID{10}
	tiles[10].Shields = 1
	tiles[11].Lock = clicks.LockID{12}
	borders, err := clicks.NewBorders("test", []uint16{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, []string{"", "be"})
	if err != nil {
		t.Fatal(err)
	}
	edges := []clicks.Edge{}
	for id := uint32(2); id <= 7; id++ {
		edges = append(edges, clicks.Edge{From: 1, To: id})
	}
	for id := uint32(8); id <= 12; id++ {
		edges = append(edges, clicks.Edge{From: 2, To: id})
	}
	ground := clicks.LinkedGround(borders, clicks.NewCapitals(map[string]uint32{"be": 9}), edges)
	board := Board{
		Stage: clicks.World.On(1), Epoch: opening.Epoch, Ground: ground,
		Read:      func(id uint32) clicks.TileSnapshot { return tiles[id] },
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
		delta := f.Changes(cells, nil, 0)
		if len(delta.Cells) != 1 || delta.Cells[0].ID != 1 || delta.Cells[0].HP != test.reserve || delta.Cells[0].Capacity != test.capacity {
			t.Fatalf("wrong energy update: %+v", delta.Cells)
		}
		cells[1] = delta.Cells[0]
		if again := f.Changes(cells, nil, 0); len(again.Cells) != 0 {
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
	arena.Stage.Map = "arena"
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
	tiles[2].Lock = clicks.LockID{1}
	if err := f.Start(clicks.MapVersion{Epoch: 17, Seq: 100}, 1); !errors.Is(err, organism.ErrSeed) || f.Active() {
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
	if f.Active() || !slices.Equal(tiles, before) || f.Snapshot().Opening != (clicks.MapVersion{}) {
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
	if err := f.Start(clicks.MapVersion{Epoch: 18, Seq: 8}, 1); !errors.Is(err, ErrVersion) {
		t.Fatal("stale epoch accepted")
	}
	if err := f.Start(clicks.MapVersion{Epoch: 17, Seq: 8}, 1); err != nil {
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

// Exercise Planet's actual read path. The calling module still sees the
// existing territory contract, with no synthetic flag or extra dependency.
type visibleMap struct{ held clicks.Tally }

func (v visibleMap) Tally() (clicks.MapVersion, clicks.Tally) { return opening, v.held }
func (visibleMap) ShieldTally() []clicks.FlagShields {
	return []clicks.FlagShields{{Flag: "fr", Shields: 1}}
}
func (visibleMap) OutFlags() []clicks.OutFlag { return nil }

func TestTerritoriesHideAndReturnTheOriginalClaim(t *testing.T) {
	b, tiles := fixture(t)
	before := slices.Clone(tiles)
	f := start(t, b)
	counts := []clicks.FlagTiles{{Flag: "fr", Tiles: 4}, {Flag: "de", Tiles: 4}}
	raw := clicks.Tally{Countries: counts, Landmasses: []clicks.LandmassTiles{{Landmass: 1, Flags: counts}}, Provinces: []clicks.ProvinceTiles{{Province: 1, Flags: counts}}}
	check := func(fr, de uint32) {
		t.Helper()
		held, err := f.Held(raw)
		if err != nil {
			t.Fatal(err)
		}
		view := visibleMap{held}
		answer := territories_query.NewMemoryQuery(view, view, view, clicks.PlayedOn(b.Ground)).Territories()
		if answer.GetTiles() != 12 || len(answer.GetTerritories()) != 2 || answer.GetTerritories()[1].GetShields() != 1 {
			t.Fatalf("wrong world view: %v", answer)
		}
		for i, r := range answer.GetTerritories() {
			expected := []uint32{de, fr}[i]
			if r.GetTiles() != expected || len(r.GetGrounds()) != 1 || r.GetGrounds()[0].GetCountryId() != "be" || r.GetGrounds()[0].GetTiles() != expected ||
				held.Provinces[0].Flags[1-i].Tiles != expected {
				t.Fatalf("wrong land or owner: %v", answer)
			}
		}
		if !slices.Equal(tiles, before) || counts[0].Tiles != 4 || counts[1].Tiles != 4 {
			t.Fatal("modified the map or raw tally")
		}
	}
	check(1, 1)
	target, _ := f.Target(2)
	for range organism.Armor {
		f.Strike(target, func() bool { return true })
	}
	check(2, 1)
	f.Stop(opening)
	check(4, 4)
	if got, err := f.Held(raw); err != nil || !reflect.DeepEqual(got, raw) {
		t.Fatal("tally after the event")
	}
	f = start(t, b)
	if _, err := f.Held(clicks.Tally{}); !errors.Is(err, ErrTally) {
		t.Fatal("masked a stale tally")
	}
}
