//go:build testing

package world

import (
	"errors"
	"log/slog"
	"reflect"
	"testing"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab/terrain"
)

// Exercise the live adapter on the real board, including capitals and a
// shield that arrives after the route is planned. No map store is started.
func TestRegulatedWorldOutbreak(t *testing.T) {
	boards := embedded_board.New(mapdata.FS(), mapdata.Carries(), func(string) bool { return true }, slog.New(slog.DiscardHandler))
	if err := boards.Load(); err != nil {
		t.Fatal(err)
	}
	g, err := boards.Ground("earth-2")
	if err != nil {
		t.Fatal(err)
	}
	region, err := terrain.Region(g)
	if err != nil {
		t.Fatal(err)
	}
	origin := region.Epicentre
	var shield uint32
	b := Board{Stage: clicks.World.On(1), Epoch: opening.Epoch, Ground: g, Read: func(id uint32) clicks.TileSnapshot {
		tile := clicks.TileSnapshot{ID: id}
		if id == origin {
			tile.Owner = "fr"
		}
		if id == shield {
			tile.Shields = 1
		}
		return tile
	}}
	f, err := New(b, organism.OutbreakRules())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Erupt(opening, origin); err != nil {
		t.Fatal(err)
	}
	shield = b.Neighbours(origin)[0]
	bank := 60
	spend := func() bool { bank--; return true }
	at := Target{Opening: opening, Tile: origin}
	for range organism.OpeningBeats {
		if f.Strike(at, spend).Hit || bank != 60 {
			t.Fatal("opening spent a world click")
		}
		f.Beat(200)
	}
	seen := f.Snapshot()
	if seen.Opening != opening || seen.Regulation.Opening != len(seen.Cells) || len(seen.Cells) >= organism.OpeningSize || len(seen.Cells) < 400 || !f.Covered(origin) || f.Covered(shield) {
		t.Fatal("opening coverage", len(seen.Cells))
	}
	var edge Target
	for _, c := range seen.Cells {
		if b.Site(c.ID) == organism.Protected {
			t.Fatalf("covered protected tile %d", c.ID)
		}
		if c.Open {
			edge = Target{Opening: opening, Tile: c.ID, Born: c.Born}
		}
	}
	if edge.Tile == 0 {
		t.Fatal("missing edge")
	}
	flags := []clicks.FlagTiles{{Flag: "fr", Tiles: 1}}
	raw := clicks.Tally{Countries: flags}
	if id := g.Borders().LandmassOf(origin); id != clicks.NoLandmass {
		raw.Landmasses = []clicks.LandmassTiles{{Landmass: id, Flags: flags}}
	}
	if id := g.Provinces().ProvinceOf(origin); id != clicks.NoProvince {
		raw.Provinces = []clicks.ProvinceTiles{{Province: id, Flags: flags}}
	}
	if held, err := f.Held(raw); err != nil || len(held.Countries) != 0 {
		t.Fatal("covered claim", held, err)
	}
	set := organism.DefaultSettings()
	set.Paused = true
	if err := f.Tune(opening, set); err != nil {
		t.Fatal(err)
	}
	f.Beat(500)
	if f.Strike(edge, spend).Hit || bank != 60 || f.Snapshot().Beat != seen.Beat {
		t.Fatal("paused event advanced")
	}
	set.Paused = false
	set.Contain = true
	set.Strength = 200
	if err := f.Tune(opening, set); err != nil {
		t.Fatal(err)
	}
	for range organism.Armor {
		if !f.Strike(edge, spend).Hit {
			t.Fatal("contained event refused a strike")
		}
	}
	f.Beat(1000)
	if bank != 60-organism.Armor || f.Covered(edge.Tile) || len(f.Snapshot().Cells) >= len(seen.Cells) {
		t.Fatal("containment did not hold")
	}
	if !f.Stop(opening) {
		t.Fatal("stop")
	}
	if held, err := f.Held(raw); err != nil || !reflect.DeepEqual(held, raw) {
		t.Fatal("claim was not returned", held, err)
	}
	shield = 0
	next := opening
	next.Seq++
	if err := f.Erupt(next, origin); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(f.Tune(opening, set), ErrVersion) || f.Stop(opening) || f.Snapshot().Regulation.Settings != organism.DefaultSettings() {
		t.Fatal("stale command crossed runs")
	}
}

// The operator may leave the origin blank on either world. The estimate
// must match the first wave if the underlying map has not changed.
func TestPreviewOnShippedWorlds(t *testing.T) {
	if testing.Short() {
		t.Skip("full boards")
	}
	boards := embedded_board.New(mapdata.FS(), mapdata.Carries(), func(string) bool { return true }, slog.New(slog.DiscardHandler))
	if err := boards.Load(); err != nil {
		t.Fatal(err)
	}
	for i, name := range []clicks.BoardName{"earth-1", "earth-2"} {
		t.Run(string(name), func(t *testing.T) {
			g, err := boards.Ground(name)
			if err != nil {
				t.Fatal(err)
			}
			blocked := false
			b := Board{
				Stage: clicks.World.On(clicks.BoardID(i + 1)), Epoch: opening.Epoch, Ground: g,
				Read:      func(id uint32) clicks.TileSnapshot { return clicks.TileSnapshot{ID: id} },
				Protected: func(uint32) bool { return blocked },
			}
			f, err := New(b, organism.OutbreakRules())
			if err != nil {
				t.Fatal(err)
			}
			preview, err := f.Preview(0)
			if err != nil || !f.across(preview.Regulatory.Origin, preview.Regulatory.Spore) || preview.ProjectedArea != organism.OpeningSize || f.Active() {
				t.Fatal(preview, err)
			}
			blocked = true
			if _, err := f.Preview(0); !errors.Is(err, organism.ErrFootprint) || f.Active() {
				t.Fatal("no suitable ground", err)
			}
			if err := f.Erupt(opening, preview.Regulatory.Origin); err == nil || f.Active() {
				t.Fatal("a preview reserved a protected origin")
			}
			blocked = false
			if err := f.Erupt(opening, preview.Regulatory.Origin); err != nil {
				t.Fatal(err)
			}
			for range organism.OpeningBeats {
				f.Beat(0)
			}
			if f.Header().Area != preview.ProjectedArea || f.Header().Remaining != 0 ||
				f.Header().Spore != preview.Regulatory.Spore || f.Header().Hearts != 12 || f.Header().Counter != organism.CounterBeats {
				t.Fatal("opening differed from its preview", f.Header())
			}
		})
	}
}
