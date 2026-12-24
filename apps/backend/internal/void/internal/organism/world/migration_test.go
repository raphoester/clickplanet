//go:build testing

package world

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

func TestMigrationRangesOnEarth(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	g, err := embedded.Shipped("earth-2")
	if err != nil {
		t.Fatal(err)
	}
	const (
		iowa       = 137445
		antarctica = 784143
	)
	index := continents(g)
	var shield uint32
	b := Board{Ground: g, land: func() landIndex { return index }, Read: func(id uint32) TileSnapshot {
		site := TileSnapshot{ID: id, Settled: true}
		if id == shield {
			site.Shields = 1
		}
		return site
	}}
	regional := 0
	for seed := uint32(2000); seed < 2100; seed++ {
		overseas := seed%5 == 3
		sites := b.LandingSites(iowa, seed, overseas)
		if len(sites) == 0 || len(sites) > 32 || !slices.Equal(sites, b.LandingSites(iowa, seed, overseas)) {
			t.Fatalf("unstable or empty sample for %d", seed)
		}
		short := b.Proximity(iowa, sites[0]) >= .93
		if short {
			regional++
		}
		for _, id := range sites {
			if short == overseas || g.Borders().CountryOf(id) == "aq" {
				t.Fatal("returned the wrong band or a polar destination")
			}
			km := 6371 * math.Acos(b.Proximity(iowa, id))
			if short {
				if km < 900 || km > 2400 {
					t.Fatalf("regional search offered a %.0f km jump", km)
				}
			} else if km < 4090 || km > 9000 || index.roots[id] == index.roots[iowa] {
				t.Fatalf("overseas search offered %d at %.0f km", id, km)
			}
		}
	}
	if regional != 80 {
		t.Fatalf("%d of 100 searches were regional", regional)
	}
	exits := b.LandingSites(antarctica, 2001, false)
	if len(exits) == 0 {
		t.Fatal("no way out of Antarctica")
	}
	for _, id := range exits {
		if g.Borders().CountryOf(id) == "aq" || index.roots[id] == index.roots[antarctica] || b.Proximity(antarctica, id) <= .16 {
			t.Fatalf("invalid exit from Antarctica to %d", id)
		}
	}
	shield = exits[0]
	if slices.Contains(b.LandingSites(antarctica, 2001, false), shield) {
		t.Fatal("shielded site returned as a candidate")
	}
}

func TestWorldSeedPreservesTheParentAndReplaysTheDaughter(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	g, err := embedded.Shipped("earth-2")
	if err != nil {
		t.Fatal(err)
	}
	var shield, armed, locked uint32
	f, err := New(Board{World: true, Epoch: opening.Epoch, Ground: g, Read: func(id uint32) TileSnapshot {
		site := TileSnapshot{ID: id, Settled: true, Locked: id == locked}
		if id == shield {
			site.Shields = 1
		}
		return site
	}, Armed: func(id uint32) bool { return id == armed }}, organism.OutbreakRules())
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := g.Geography().Nearest(cpterrain.Pin{Latitude: 39, Longitude: -98}.Point())
	if err = f.Erupt(opening, origin); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1200 && f.invasion.Migration().From == 0; i++ {
		f.Beat(15)
	}
	header := f.Header()
	trip := header.Migration
	if trip.From == 0 || header.Remaining != 0 || len(header.Colonies) != 2 {
		t.Fatalf("no independent migration: %+v", header)
	}
	dot := f.board.Proximity(trip.From, trip.To)
	regional := dot >= .93 && dot <= .99
	if !regional && (!f.across(trip.From, trip.To) || dot <= .16) {
		t.Fatalf("unexpected flight distance: %v", trip)
	}
	// A distant colony cannot reconnect overland. Include both ends of a
	// component with a sea link when checking the maximum rescue distance.
	const steps = organism.MaxBridge + 1
	near := trip.To
	for range steps {
		for _, next := range f.board.Neighbours(near) {
			if f.board.Proximity(next, trip.To) < f.board.Proximity(near, trip.To) {
				near = next
				break
			}
		}
	}
	if got := f.board.BridgeCandidates([][]uint32{{trip.From}, {trip.To}, {near}}, steps); !reflect.DeepEqual(got, []bool{false, true, true}) {
		t.Fatalf("wrong land search bounds: %v", got)
	}
	if got := f.board.BridgeCandidates([][]uint32{{trip.From, trip.To}, {near}}, steps); !reflect.DeepEqual(got, []bool{true, true}) {
		t.Fatal("ignored the far end of a connected component")
	}
	parent := f.invasion.Hearts[trip.From].Home
	if parent != origin && parent != header.Spore {
		t.Fatal("lost the original lineage")
	}
	for trip.Remaining > 1 {
		f.Beat(15)
		trip = f.invasion.Migration()
	}
	// A late protection anywhere on the footprint wins. A rejected
	// destination cannot cause a second draw on the same beat.
	before := f.Save()
	t.Logf("seeding beat=%d, parent=%+v", f.invasion.Beat, f.invasion.Hearts[trip.From])
	neighbour := f.board.Neighbours(trip.To)[0]
	for _, barrier := range []*uint32{&shield, &armed, &locked} {
		blocked := *f
		*barrier = neighbour
		if err = blocked.Rewind(before, opening); err != nil {
			t.Fatal(err)
		}
		blocked.Beat(15)
		if !blocked.Covered(trip.From) || blocked.Covered(trip.To) || blocked.Header().Migration.From != 0 {
			t.Fatal("ignored a protected landing")
		}
		*barrier = 0
	}
	f.Beat(15)
	if !f.Covered(trip.From) || !f.Covered(trip.To) || len(f.Header().Colonies) != 3 || f.invasion.Hearts[trip.To].Reserve != 108 {
		t.Fatal("failed to seed on clear ground")
	}
	// Use the very same landing and the public targeting rules for these
	// branches. Each impact consumes one click before the next pulse.
	landed := f.Save()
	t.Run("two full banks and an isolation", func(t *testing.T) {
		run := *f
		if err := run.Rewind(landed, opening); err != nil {
			t.Fatal(err)
		}
		// Breadth first from the heart, always hitting the closest open
		// site. No shields, bonuses, manual damage or simulated pauses.
		targets := []uint32{trip.To}
		for i := 0; i < len(targets); i++ {
			for _, near := range run.board.Neighbours(targets[i]) {
				if run.Covered(near) && !slices.Contains(targets, near) {
					targets = append(targets, near)
				}
			}
		}
		strike := func() {
			t.Helper()
			for _, id := range targets {
				if target, ok := run.Target(id); ok && run.Strike(target, func() bool { return true }).Hit {
					return
				}
			}
			t.Fatal("no exposed target")
		}
		for range 120 {
			strike()
		}
		child := run.invasion.Hearts[trip.To]
		if child == nil || child.Reserve != 12 || !run.invasion.Exposed(trip.To) {
			t.Fatalf("wrong remainder after two full banks: %+v", child)
		}
		run.Beat(0)
		if child.Reserve != 12 || child.AidFrom != 0 {
			t.Fatalf("remote aid reached a severed heart: %+v", child)
		}
		for range 12 {
			strike()
		}
		if run.Covered(trip.To) || !run.Covered(trip.From) {
			t.Fatal("killing the independent heart also affected its parent")
		}
	})
	// Save with a paid, partly assembled shoot. The next purchases and
	// eventual second birth must agree even after a new process loads it.
	for range 10 {
		f.Beat(15)
	}
	state := f.Save()
	data, err := Encode(&state)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	replay := *f
	if err = replay.Rewind(decoded, opening); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 650; i++ {
		f.Beat(15)
		replay.Beat(15)
		status := f.Status()
		if len(status.Colonies) < 3 {
			t.Fatalf("unexpected colony count: %+v", status.Colonies)
		}
		if status.Colonies[2].Hearts < 2 {
			continue
		}
		t.Logf("daughter's second heart after %d beats", i+11)
		if !reflect.DeepEqual(f.Snapshot(), replay.Snapshot()) || !reflect.DeepEqual(f.Header(), replay.Header()) {
			t.Fatal("resumed shoot diverged")
		}
		for _, c := range status.Colonies[:3] {
			phase := "advancing"
			if c.Site == parent {
				phase = "growing"
			}
			if c.Phase != phase || c.Pin == nil {
				t.Fatalf("wrong handover: %+v", status.Colonies)
			}
		}
		return
	}
	t.Fatal("a settled daughter never took over")
}
