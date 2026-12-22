//go:build testing

package world

import (
	"errors"
	"log/slog"
	"math"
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
			tile.Shields = 2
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
		if c.ID != origin && b.Site(c.ID) == organism.Protected {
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
			preview, err := f.Preview(Placement{})
			if err != nil || !f.across(preview.Regulatory.Origin, preview.Regulatory.Spore) || preview.ProjectedArea != organism.OpeningSize || f.Active() {
				t.Fatal(preview, err)
			}
			checkPlacement(t, f, preview)
			checkMultipleFronts(t, f)
			blocked = true
			if _, err := f.Preview(Placement{}); !errors.Is(err, organism.ErrFootprint) || f.Active() {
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

func checkPlacement(t *testing.T, f *Front, preview Status) {
	t.Helper()
	first, second := preview.Regulatory.Origin, preview.Regulatory.Spore
	pair := Placement{Fronts: 2, OriginPin: preview.OriginPin, SporePin: preview.SporePin}
	if pair.OriginPin == nil || pair.SporePin == nil {
		t.Fatal("missing coordinates")
	}
	if f.board.Ground.Name() == "earth-2" {
		// Paris has a protected capital and New York is on the coast.
		// Neither city centre has room for a mature heart right on the pin.
		cities := Placement{
			Fronts: 2, OriginPin: &clicks.Pin{Latitude: 48.8566, Longitude: 2.3522},
			SporePin: &clicks.Pin{Latitude: 40.7128, Longitude: -74.006},
		}
		chosen, err := f.Preview(cities)
		if err != nil {
			t.Fatal("city placement", err)
		}
		for _, site := range [][2]*clicks.Pin{{cities.OriginPin, chosen.OriginPin}, {cities.SporePin, chosen.SporePin}} {
			a, b := site[0].Point(), site[1].Point()
			km := math.Acos(a.X*b.X+a.Y*b.Y+a.Z*b.Z) * 6371
			if !(km > 0 && km <= 75) {
				t.Fatal("outside the requested area", km)
			}
		}
	}
	for _, p := range []Placement{pair, {Origin: first, Spore: second}, {Origin: first, SporePin: preview.SporePin}} {
		got, err := f.Preview(p)
		if err != nil || !reflect.DeepEqual(got, preview) {
			t.Fatal("two explicit sites changed", p, got, err)
		}
	}
	got, err := f.Preview(Placement{SporePin: pair.SporePin})
	if err != nil || got.Regulatory.Spore != second || !f.across(got.Regulatory.Origin, second) {
		t.Fatal("lost chosen landing with automatic origin", got, err)
	}
	for _, tc := range []struct {
		p   Placement
		err error
	}{
		{Placement{Fronts: 6}, ErrOrder},
		{Placement{Fronts: 1, Spore: second}, ErrOrder},
		{Placement{Fronts: 1, SporePin: pair.SporePin}, ErrOrder},
		{Placement{Origin: first, OriginPin: pair.OriginPin}, ErrCoordinates},
		{Placement{Spore: second, SporePin: pair.SporePin}, ErrCoordinates},
		{Placement{OriginPin: &clicks.Pin{Latitude: math.NaN()}}, ErrCoordinates},
		{Placement{SporePin: &clicks.Pin{Longitude: math.Inf(-1)}}, ErrCoordinates},
		{Placement{OriginPin: &clicks.Pin{Latitude: -91}}, ErrCoordinates},
		{Placement{SporePin: &clicks.Pin{Longitude: 181}}, ErrCoordinates},
		{Placement{Origin: first, Spore: first}, ErrCrossing},
		{Placement{OriginPin: &clicks.Pin{}}, ErrOrigin}, // Gulf of Guinea
		{Placement{Spore: f.board.Ground.Tiles() + 1}, ErrLanding},
	} {
		if _, err := f.Preview(tc.p); !errors.Is(err, tc.err) || f.Active() {
			t.Fatal("invalid preview", tc.p, err)
		}
	}
	solo, err := f.Preview(Placement{Fronts: 1, OriginPin: pair.OriginPin})
	if err != nil || solo.Regulatory.Origin != first || solo.ProjectedArea != organism.ColonySize || solo.Regulatory.Spore != 0 || solo.SporePin != nil || f.Active() {
		t.Fatal("single preview", solo, err)
	}
	controls := organism.DefaultSettings()
	for _, order := range []Order{
		{Action: "start", Fronts: 1, Origin: first, Spore: second, Controls: &controls},
		{Action: "start", Fronts: 2, Origin: first, Controls: &controls},
		{Action: "start", Fronts: 3, Origin: first, Spore: second, Controls: &controls},
		{Action: "start", Fronts: 2, Origin: first, Spore: first, Controls: &controls},
	} {
		if err := f.Control(opening, order); err == nil || f.Active() {
			t.Fatal("invalid launch", order)
		}
	}
}
