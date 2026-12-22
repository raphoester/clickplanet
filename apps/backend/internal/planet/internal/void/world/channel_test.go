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
