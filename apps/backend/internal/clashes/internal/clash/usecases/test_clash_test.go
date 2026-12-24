package usecases_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

func (g *game) holders() map[clash.AccountID][]clash.TileID {
	return map[clash.AccountID][]clash.TileID{
		ada: g.planet.heldBy(ada), bob: g.planet.heldBy(bob), cleo: g.planet.heldBy(cleo), dan: g.planet.heldBy(dan),
	}
}

func TestRetiringATestClashNeverMovesTiles(t *testing.T) {
	g := newGame(t)
	g.planet.forbidden = t
	before := g.holders()
	settling := g.legacyClash(cleo, "fr", 2)
	g.seat(settling, dan, clash.Bet{Epicentre: 4000, Count: 1})
	g.readyAll(settling)
	require.NoError(t, g.lock.Execute(g.ctx(), cleo, settling))
	require.NoError(t, g.tick())
	g.clock.Advance(5 * time.Second)
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhasePlaying, g.phase(settling))
	g.matches.end(settling, "de", "fr")
	open := g.legacyClash(eve, "it", 0)

	g.drained = []clash.Kind{clash.KindTest}
	g.boot()
	for range 3 {
		require.NoError(t, g.drain.Execute(g.ctx()))
	}

	assert.Equal(t, clash.PhaseCancelled, g.phase(open))
	assert.Equal(t, clash.SwitchedOff, g.clash(open).Cancel)
	assert.Contains(t, []clash.Phase{clash.PhaseFinished, clash.PhaseCancelled}, g.phase(settling))
	assert.Equal(t, before, g.holders(), "no tile changed holder")
	assert.Equal(t, 0, g.outbox(), "a test clash cancelled by the switch tells no world line")
}

func (g *game) legacyClash(organiser clash.AccountID, country clash.Country, count uint32) clash.ID {
	g.t.Helper()
	region, err := g.held.RegionOf(g.ctx(), organiser, country, 173)
	require.NoError(g.t, err)
	id := clash.NewID()
	snapshot := clash.Snapshot{
		ID: id, Kind: clash.KindTest, Version: 1, Organiser: organiser,
		Board: region.Board, Province: region.Province, Centre: region.Centre,
		OpeningBet: count, TeamSize: 1, Game: clash.GamePlane, Phase: clash.PhaseOpen, OpenedAt: g.clock.Now(),
		Players: []clash.Player{{Account: organiser, Country: country, Bet: clash.Bet{Epicentre: region.Centre, Count: count}}},
	}
	require.NoError(g.t, g.store.Save(g.ctx(), clash.ClashOf(snapshot)))
	return id
}
