//go:build testing

package world

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

// Use the same board and continent index as the legacy two-front test.
func checkMultipleFronts(t *testing.T, base *Front) {
	t.Helper()
	controls := organism.DefaultSettings()
	if base.board.Ground.Name() == "earth-2" {
		checkFortifiedOpening(t, base)
		checkPolarOpening(t, base)
		checkShieldPreference(t, base)
		dense := *base
		dense.board.Epoch = 2345678912
		dense.board.Read = func(id uint32) TileSnapshot {
			claim := TileSnapshot{ID: id, Settled: true}
			if id*2654435761%100 < 2 {
				claim.Shields = 1
			}
			return claim
		}
		preview, err := dense.Preview(Placement{Fronts: 5})
		if err != nil || preview.ProjectedHeld != 5*organism.ColonySize || dense.Active() {
			t.Fatal("automatic sites on occupied ground with scattered shields", preview, err)
		}
	}
	for n := uint32(1); n <= organism.MaxFronts; n++ {
		f := *base
		p, err := f.Preview(Placement{Fronts: n})
		if err != nil || p.ProjectedArea != int(n)*organism.ColonySize || p.ProjectedHeld != 0 || f.Active() {
			t.Fatalf("%d-front preview: %+v, %v", n, p, err)
		}
		r := p.Regulatory
		order := Order{Action: "start", Fronts: n, Origin: r.Origin, Spore: r.Spore, ExtraTiles: r.ExtraSpores, Controls: &controls}
		if n == organism.MaxFronts {
			checkFiveSites(t, &f, p, order)
		}
		if err := f.Control(opening, order); err != nil {
			t.Fatalf("%d-front start: %v", n, err)
		}
		for beat := 0; beat <= organism.OpeningBeats; beat++ {
			if beat != 0 {
				f.Beat(0)
			}
			before := f.Header()
			if before.Spore != r.Spore || !slices.Equal(before.ExtraSpores, r.ExtraSpores) {
				t.Fatal("lost published destinations", before)
			}
			for _, id := range r.ExtraSpores {
				if f.Covered(id) != (beat >= organism.SporeBeat) {
					t.Fatal("wrong landing beat", id, beat)
				}
			}
			if beat == 2 || beat == 6 || beat == organism.OpeningBeats {
				save := f.Save()
				if n == 5 {
					checkDamagedLandings(t, base, save, beat)
				}
				data, err := Encode(&save)
				if err != nil {
					t.Fatal(err)
				}
				state, err := Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				f = *base
				if err := f.Restore(state, opening); err != nil || !reflect.DeepEqual(before, f.Header()) {
					t.Fatal("lost state on reload", n, beat, err)
				}
			}
		}
		if h := f.Header(); h.Area != p.ProjectedArea || h.Hearts != 6*int(n) || h.Counter != organism.CounterBeats {
			t.Fatal("opening differed from its preview", n, h)
		}
		if !reflect.DeepEqual(p.ExtraPins, f.Status().ExtraPins) {
			t.Fatal("lost coordinates after the opening")
		}
	}
}

func checkShieldPreference(t *testing.T, base *Front) {
	t.Helper()
	f := *base
	var shielded uint32
	f.board.Read = func(id uint32) TileSnapshot {
		tile := TileSnapshot{ID: id, Settled: true}
		if id == shielded {
			tile.Shields = 1
		}
		return tile
	}
	first, err := f.Preview(Placement{Fronts: 1})
	if err != nil {
		t.Fatal(err)
	}
	id := first.Regulatory.Origin
	plan, err := organism.PlanColony(openingBoard{f.board}, id)
	if err != nil {
		t.Fatal(err)
	}
	// A shield at the edge leaves the original centre eligible.
	shielded = plan.Tiles[len(plan.Tiles)-1]
	pick, err := f.Preview(Placement{Fronts: 1})
	if err != nil || pick.Regulatory.Origin == id || pick.ProjectedShielded != 0 {
		t.Fatal("automatic placement ignored a less defended site", err)
	}
	manual, err := f.Preview(Placement{Fronts: 1, Origin: id})
	if err != nil || manual.Regulatory.Origin != id || manual.ProjectedShielded != 1 {
		t.Fatal("shield preference replaced a manual origin", err)
	}
}

func checkPolarOpening(t *testing.T, base *Front) {
	t.Helper()
	const ice = 804712
	f := *base
	f.board.Epoch = ice - 1 // First site sampled on an otherwise empty map.
	borders := f.board.Ground.Borders()
	pin, err := f.Preview(Placement{Fronts: 1, Origin: ice})
	if err != nil || pin.Regulatory.Origin != ice || borders.CountryOf(ice) != "aq" {
		t.Fatal("operator should still be able to choose a viable polar site", err)
	}
	preview, err := f.Preview(Placement{Fronts: 5})
	if err != nil {
		t.Fatal(err)
	}
	r := preview.Regulatory
	for _, id := range append([]uint32{r.Origin, r.Spore}, r.ExtraSpores...) {
		if borders.CountryOf(id) == "aq" {
			t.Fatal("automatic placement chose Antarctica")
		}
	}
}

func checkFortifiedOpening(t *testing.T, base *Front) {
	t.Helper()
	f := *base
	var late, armed, locked uint32
	f.board.Read = func(id uint32) TileSnapshot {
		tile := TileSnapshot{ID: id, Settled: true, Shields: 2}
		if id == late {
			tile.Shields++
		}
		if id == locked {
			tile.Locked = true
		}
		return tile
	}
	f.board.Armed = func(id uint32) bool { return id == armed }
	p, err := f.Preview(Placement{Fronts: 3, OriginPin: &cpterrain.Pin{Latitude: 37.0898, Longitude: -90.2257}})
	if err != nil || p.ProjectedShielded != 1200 || p.ProjectedHeld != 1200 {
		t.Fatal("shielded origin with automatic landings", p, err)
	}
	r := p.Regulatory
	armed = r.Origin
	if _, err := f.Preview(Placement{Fronts: 1, Origin: armed}); !errors.Is(err, ErrOrigin) {
		t.Fatal("accepted an armed tile", err)
	}
	armed, locked = 0, r.Origin
	if _, err := f.Preview(Placement{Fronts: 1, Origin: locked}); !errors.Is(err, ErrOrigin) {
		t.Fatal("accepted a locked tile", err)
	}
	locked = 0
	c := organism.DefaultSettings()
	if err := f.Control(opening, Order{Action: "start", Fronts: 3, Origin: r.Origin, Spore: r.Spore, ExtraTiles: r.ExtraSpores, Controls: &c}); err != nil {
		t.Fatal(err)
	}
	late = r.Spore
	f.Beat(0)
	saved := f.Save()
	if len(saved.Live.OpeningShields) != p.ProjectedArea {
		t.Fatal("did not preserve the launch shield levels")
	}
	if err := f.Restore(saved, opening); err != nil {
		t.Fatal(err)
	}
	for beat := 1; beat < organism.OpeningBeats; beat++ {
		f.Beat(0)
	}
	if f.Covered(late) || !f.Covered(r.ExtraSpores[0]) || f.Header().Area != 800 {
		t.Fatal("one new shield should block just that landing", f.Header())
	}
	saved = f.Save()
	if len(saved.Live.OpeningShields) != 0 {
		t.Fatal("kept the shield snapshot after the wave")
	}
	if err := f.Restore(saved, opening); err != nil {
		t.Fatal(err)
	}
	for range organism.CounterBeats + 5 {
		f.Beat(200)
	}
	if f.Header().Area > 800 || f.Covered(late) {
		t.Fatal("ordinary expansion ignored shields after reload")
	}
}

func checkDamagedLandings(t *testing.T, base *Front, save State, beat int) {
	t.Helper()
	extra := save.Live.ExtraLandings
	original := extra[2]
	defer func() { extra[2] = original }()
	extra[2].Tile = extra[0].Tile
	if err := base.Restore(save, opening); !errors.Is(err, organism.ErrCheckpoint) {
		t.Fatal("duplicate site survived reload", beat, err)
	}
	extra[2] = original
	extra[2].Consumed++
	if err := base.Restore(save, opening); !errors.Is(err, organism.ErrCheckpoint) {
		t.Fatal("invalid progress survived reload", beat, err)
	}
}

func checkFiveSites(t *testing.T, f *Front, p Status, o Order) {
	t.Helper()
	if len(p.ExtraPins) != 3 || len(o.ExtraTiles) != 3 {
		t.Fatal("missing extra fronts")
	}
	mixed := Placement{
		Fronts: 5, Origin: o.Origin, SporePin: p.SporePin,
		ExtraSites: []Site{{Tile: o.ExtraTiles[0]}, {Pin: p.ExtraPins[1]}, {Tile: o.ExtraTiles[2]}},
	}
	if got, err := f.Preview(mixed); err != nil || !reflect.DeepEqual(p, got) {
		t.Fatal("manual placements changed", got, err)
	}
	mixed.Origin, mixed.SporePin = 0, nil
	if got, err := f.Preview(mixed); err != nil || !slices.Equal(got.Regulatory.ExtraSpores, o.ExtraTiles) {
		t.Fatal("an automatic site displaced a manual one", err)
	}
	for _, invalid := range []Placement{
		{Fronts: 2, ExtraSites: []Site{{}}},
		{Fronts: 3, ExtraSites: []Site{{Tile: o.Origin, Pin: p.OriginPin}}},
		{Fronts: 4, ExtraSites: []Site{{Tile: o.Origin}, {Tile: o.Origin}}},
		{Fronts: 3, ExtraSites: []Site{{Tile: f.board.Ground.Tiles() + 1}}},
	} {
		if _, err := f.Preview(invalid); err == nil {
			t.Fatal("accepted invalid multi-front preview", invalid)
		}
	}
	for _, ids := range [][]uint32{o.ExtraTiles[:2], {o.Origin, o.Spore, o.Origin}, {0, 0, 0}, append(slices.Clone(o.ExtraTiles), o.Origin)} {
		bad := o
		bad.ExtraTiles = ids
		if err := f.Control(opening, bad); err == nil || f.Active() {
			t.Fatal("partial launch", ids)
		}
	}
	tooMany := o
	tooMany.Fronts = 6
	tooMany.ExtraTiles = append(slices.Clone(o.ExtraTiles), 1)
	if err := f.Control(opening, tooMany); !errors.Is(err, ErrOrder) || f.Active() {
		t.Fatal("accepted sixth front", err)
	}
	// A new exclusion between preview and confirmation rejects the entire launch.
	trial := *f
	blocked := o.ExtraTiles[2]
	trial.board.Protected = func(id uint32) bool { return id == blocked }
	if err := trial.Control(opening, o); !errors.Is(err, organism.ErrFootprint) || trial.Active() {
		t.Fatal("did not recheck last site", err)
	}
	blocked = 0
	if err := trial.Control(opening, o); err != nil {
		t.Fatal(err)
	}
	blocked = o.ExtraTiles[2]
	for beat := 1; beat <= organism.OpeningBeats; beat++ {
		trial.Beat(0)
		if beat == organism.SporeBeat {
			blocked = 0
		}
	}
	if h := trial.Header(); h.Area != 4*organism.ColonySize || h.Hearts != 24 || trial.Covered(o.ExtraTiles[2]) {
		t.Fatal("late shield moved a landing or cancelled its neighbours", h)
	}
}
