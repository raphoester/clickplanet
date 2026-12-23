//go:build testing

package world

import (
	"log/slog"
	"slices"
	"testing"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/shoreline"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

func TestWorldCoasts(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	reg := embedded_board.New(mapdata.FS(), mapdata.Carries(), func(string) bool { return true }, slog.New(slog.DiscardHandler))
	if err := reg.Load(); err != nil {
		t.Fatal(err)
	}
	g, err := reg.Ground("earth-2")
	if err != nil {
		t.Fatal(err)
	}
	var shielded uint32
	board := Board{Stage: clicks.World.On(1), Epoch: opening.Epoch, Ground: g, Read: func(id uint32) clicks.TileSnapshot {
		s := clicks.TileSnapshot{ID: id, Owner: g.Borders().CountryOf(id)}
		if id == shielded {
			s.Shields = 1
		}
		return s
	}}
	f, err := New(board, organism.OutbreakRules())
	if err != nil {
		t.Fatal(err)
	}
	chart := f.board.Passages()
	if len(chart) != g.Bridges().Count() || len(chart) == 0 {
		t.Fatal("missing route", len(chart))
	}
	seen := cpcolls.NewSet[[2]uint32]()
	shore := g.Shore()
	for _, strip := range chart {
		if len(strip) == 0 || len(strip) > organism.MaxFilaments || !slices.Contains(g.Bridges().Across(strip[0][0]), strip[0][1]) {
			t.Fatal("invalid crossing", strip)
		}
		// On Earth 2 every single-pair passage ends on a one-tile island.
		// Two continuous shores must offer more than one possible target.
		if len(strip) == 1 && len(board.Neighbours(strip[0][0])) > 0 && len(board.Neighbours(strip[0][1])) > 0 {
			t.Fatal("single point of failure between two coasts", strip)
		}
		local := cpcolls.NewSet[uint32]()
		for i, p := range strip {
			shared := false
			for _, water := range shore.Waters(strip[0][0]) {
				if slices.Contains(shore.Waters(strip[0][1]), water) && slices.Contains(shore.Waters(p[0]), water) && slices.Contains(shore.Waters(p[1]), water) {
					shared = true
				}
			}
			if !shared {
				t.Fatal("strand left its original body of water", strip[0], p)
			}
			if slices.Contains(board.Neighbours(p[0]), p[1]) {
				t.Fatal("sea link on land", p)
			}
			for _, id := range p {
				if id == 0 || local.Contains(id) || len(board.Neighbours(id)) == clicks.MaxDegree {
					t.Fatal("inland or duplicate anchor", id)
				}
				local.Add(id)
			}
			if i > 0 && !slices.ContainsFunc(strip[:i], func(q [2]uint32) bool {
				return slices.Contains(board.Neighbours(q[0]), p[0]) && slices.Contains(board.Neighbours(q[1]), p[1])
			}) {
				t.Fatal("unpaired coastal walk", p)
			}
			if p[0] > p[1] {
				p[0], p[1] = p[1], p[0]
			}
			if seen.Contains(p) {
				t.Fatal("duplicate filament", p)
			}
			seen.Add(p)
		}
	}
	for _, local := range [][2]uint32{{136209, 136465}, {136466, 136726}} {
		if !slices.Contains(g.Bridges().Across(local[0]), local[1]) {
			t.Fatal("missing local Lake of the Woods crossing", local)
		}
	}
	for _, jump := range [][2]uint32{{136726, 139956}, {136465, 139955}, {123162, 124082}} {
		if seen.Contains(jump) {
			t.Fatal("cross-lake passage", jump)
		}
		for _, water := range shore.Waters(jump[0]) {
			if slices.Contains(shore.Waters(jump[1]), water) {
				t.Fatal("separate lakes merged in the coast index", jump)
			}
		}
	}
	// Take the same route as the calibrated rehearsal on the uncropped
	// board. One UK claim acquires a shield just before landfall.
	if err = f.start(opening, func(g organism.Ground, r organism.Rules, ids ...uint32) (*organism.Invasion, error) {
		return organism.EruptLocal(g, r, ids[0])
	}, []uint32{79722}); err != nil {
		t.Fatal(err)
	}
	var wave []organism.Filament
	for range 300 {
		f.Beat(3)
		wave = f.invasion.Filaments()
		if len(wave) == organism.MaxFilaments && wave[0].Remaining == 1 {
			break
		}
	}
	if len(wave) != organism.MaxFilaments || wave[0].Remaining != 1 {
		t.Fatal("no broad natural wave", wave)
	}
	// A paid wave on an unaffected coast must continue on the exact same
	// beat, even though distant bridge replacements changed its save slots.
	original := shoreline.OriginalChart(g)
	if len(original) != 1422 || original[232][0] != [2]uint32{136726, 139956} || len(slices.Concat(original...)) != 3999 {
		t.Fatal("version 1 bridge order changed")
	}
	removed := 0
	for _, strip := range original {
		if !slices.Contains(g.Bridges().Across(strip[0][0]), strip[0][1]) {
			removed++
		}
	}
	if removed != 7 || len(chart) != len(original) {
		t.Fatal("unexpected bridge replacements", removed, len(chart))
	}
	legacy := f.Save()
	if legacy.Format != 1 || legacy.Coastal == nil {
		t.Fatal("missing backward-compatible save")
	}
	// A server from before the change sees only the old fields.
	prior := f.board
	prior.chart = original
	if _, err = organism.Restore(openingBoard{prior}, g.Tiles(), legacy.Live); err != nil {
		t.Fatal("previous build cannot restore wave", err)
	}
	legacy.Coastal = nil
	if err = f.Restore(legacy, opening); err != nil || !slices.Equal(wave, f.invasion.Filaments()) {
		t.Fatal("lost a wave on upgrade", err)
	}
	current := f.Save()
	if current.Coastal == nil {
		t.Fatal("unsaved upgrade")
	}
	if err = f.Restore(current, opening); err != nil || !slices.Equal(wave, f.invasion.Filaments()) {
		t.Fatal("upgrade ran twice", err)
	}
	shielded = wave[1].To
	f.Beat(3)
	landed := f.Snapshot()
	if f.Covered(shielded) || len(landed.Filaments) != len(wave)-1 {
		t.Fatal("ignored new shield", landed.Filaments)
	}
	id := wave[0].To
	target, ok := f.Target(id)
	if !ok || target.Born != landed.Beat {
		t.Fatal("landing has no new birth stamp", target)
	}
	paid := 0
	debit := func() bool { paid++; return true }
	for range organism.Armor {
		if !f.Strike(target, debit).Hit {
			t.Fatal("unattackable anchor")
		}
	}
	if f.Strike(target, debit).Hit || paid != 3 || f.Covered(id) || len(f.Snapshot().Filaments) != len(wave)-2 {
		t.Fatal("stale strike or phantom root")
	}
	if !f.Stop(opening) || len(f.Snapshot().Filaments) != 0 {
		t.Fatal("stop left supply")
	}
}
