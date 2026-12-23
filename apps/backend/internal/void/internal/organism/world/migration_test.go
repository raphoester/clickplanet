//go:build testing

package world

import (
	"reflect"
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

func TestWorldMigrationOnlyHandsOverItsOwnLine(t *testing.T) {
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
	if trip.From == 0 || header.Remaining != 0 || len(header.Colonies) != 2 || !f.across(trip.From, trip.To) {
		t.Fatalf("no independent continental destination: %+v", header)
	}
	// A foreign colony cannot reconnect overland. Include both ends of a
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
	if f.Covered(trip.From) || !f.Covered(trip.To) || len(f.Header().Colonies) != 3 {
		t.Fatal("failed to transplant on clear ground")
	}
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
		if len(status.Colonies) != 3 {
			t.Fatalf("unexpected colony count: %+v", status.Colonies)
		}
		if status.Colonies[2].Hearts < 2 {
			continue
		}
		if !reflect.DeepEqual(f.Snapshot(), replay.Snapshot()) || !reflect.DeepEqual(f.Header(), replay.Header()) {
			t.Fatal("resumed shoot diverged")
		}
		for _, c := range status.Colonies {
			phase := "advancing"
			if c.Site == parent {
				phase = "defending"
			}
			if c.Phase != phase || c.Pin == nil {
				t.Fatalf("wrong handover: %+v", status.Colonies)
			}
		}
		return
	}
	t.Fatal("a settled daughter never took over")
}
