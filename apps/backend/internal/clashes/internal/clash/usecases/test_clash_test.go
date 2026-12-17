package usecases_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/create_clash_usecase"
)

func newTestGame(t *testing.T) *game {
	t.Helper()
	g := newGame(t)
	g.switchTo(clash.KindTest, []clash.Kind{clash.KindReal})
	g.planet.forbidden = t
	return g
}

func (g *game) switchTo(kind clash.Kind, drained []clash.Kind) {
	g.kind, g.drained = kind, drained
	g.boot()
}

func (g *game) holders() map[clash.AccountID][]clash.TileID {
	return map[clash.AccountID][]clash.TileID{
		ada: g.planet.heldBy(ada), bob: g.planet.heldBy(bob), cleo: g.planet.heldBy(cleo), dan: g.planet.heldBy(dan),
	}
}

func TestATestClashPlaysToTheEndAndMovesNoTile(t *testing.T) {
	g := newTestGame(t)
	before := g.holders()

	id := g.open(cleo, 1, 5)
	require.Equal(t, clash.KindTest, g.clash(id).Kind)
	g.seat(id, dan, clash.Bet{Epicentre: 4000, Count: 3})
	require.NoError(t, g.change.Execute(g.ctx(), cleo, id, clash.GameLoop, 2))
	require.NoError(t, g.change.Execute(g.ctx(), cleo, id, clash.GameLoop, 1))
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), cleo, id))
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhaseLocked, g.phase(id))
	assert.Equal(t, []clash.TileID{3000, 3001, 3002}, g.clash(id).Players[0].Stake, "the stake shows the tiles held")
	g.clock.Advance(5 * time.Second)
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhasePlaying, g.phase(id))
	assert.Equal(t, clash.GameLoop, g.matches.game(id))

	g.matches.end(id, "fr", "de")
	require.NoError(t, g.tick())

	ended := g.clash(id)
	assert.Equal(t, clash.PhaseFinished, ended.Phase)
	assert.Equal(t, []clash.Gift{{From: dan, To: cleo, Tiles: 2}}, ended.Gifts)
	assert.Equal(t, before, g.holders(), "no tile changed holder")
	assert.Zero(t, g.planet.held())
	live, test := g.openedAndEnded()
	assert.Equal(t, 0, live, "no world line")
	assert.Equal(t, 2, test, "the room opens and closes")
}

func TestATestClashOpensWithNoLevelNoRegionAndAShortBet(t *testing.T) {
	live := newGame(t)
	_, err := live.create.Execute(live.ctx(), create_clash_usecase.Request{
		Organiser: cleo, Province: 173, Game: clash.GamePlane, TeamSize: 1, Count: 5,
	})
	require.ErrorIs(t, err, clash.ErrLevel)

	g := newTestGame(t)
	id := g.open(eve, 1, 5)
	require.NoError(t, g.ready.Execute(g.ctx(), eve, id), "eve holds no tile: nothing moves, so it may still be ready")
	assert.False(t, g.clash(id).Players[0].Short)
}

func TestATestClashCancelledGivesNothingBackToPlanet(t *testing.T) {
	g := newTestGame(t)
	id := g.open(cleo, 1, 2)
	g.seat(id, dan, clash.Bet{Epicentre: 4000, Count: 1})
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), cleo, id))
	require.NoError(t, g.tick())
	_, err := g.cancel.Execute(g.ctx(), id)
	require.NoError(t, err)
	require.NoError(t, g.tick())

	assert.Equal(t, clash.PhaseCancelled, g.phase(id))
	live, test := g.openedAndEnded()
	assert.Equal(t, 0, live)
	assert.Equal(t, 2, test)
}

func TestATestClashNeverMovesTilesAfterTheSwitchGoesOn(t *testing.T) {
	g := newTestGame(t)
	before := g.holders()
	settling := g.open(cleo, 1, 2)
	g.seat(settling, dan, clash.Bet{Epicentre: 4000, Count: 1})
	g.readyAll(settling)
	require.NoError(t, g.lock.Execute(g.ctx(), cleo, settling))
	require.NoError(t, g.tick())
	g.clock.Advance(5 * time.Second)
	require.NoError(t, g.tick())
	require.Equal(t, clash.PhasePlaying, g.phase(settling))
	g.matches.end(settling, "de", "fr")
	open := g.open(eve, 1, 0)

	g.switchTo(clash.KindReal, []clash.Kind{clash.KindTest})
	for range 3 {
		require.NoError(t, g.drain.Execute(g.ctx()))
	}

	assert.Equal(t, clash.PhaseCancelled, g.phase(open))
	assert.Equal(t, clash.SwitchedOff, g.clash(open).Cancel)
	assert.Contains(t, []clash.Phase{clash.PhaseFinished, clash.PhaseCancelled}, g.phase(settling))
	assert.Equal(t, before, g.holders(), "no tile changed holder")
	assert.Equal(t, 0, g.outbox(), "a test clash cancelled by the switch tells no world line")
}

func TestAtTestARealClashIsCancelledAndItsLocksGivenBack(t *testing.T) {
	g := newGame(t)
	playing := g.duel()

	g.switchTo(clash.KindTest, []clash.Kind{clash.KindReal})
	for range 3 {
		require.NoError(t, g.drain.Execute(g.ctx()))
	}

	assert.Equal(t, clash.PhaseCancelled, g.phase(playing))
	assert.Zero(t, g.planet.held(), "ada's and bob's locks given back")
}

func TestATestClashTellsItsRoomEveryFact(t *testing.T) {
	g := newTestGame(t)
	id := g.open(cleo, 1, 2)
	g.seat(id, dan, clash.Bet{Epicentre: 4000, Count: 1})
	require.NoError(t, g.change.Execute(g.ctx(), cleo, id, clash.GameLoop, 1))
	g.readyAll(id)
	require.NoError(t, g.lock.Execute(g.ctx(), cleo, id))
	require.NoError(t, g.tick())
	_, err := g.cancel.Execute(g.ctx(), id)
	require.NoError(t, err)
	require.NoError(t, g.tick())

	facts := g.roomFacts()
	told := make([]string, 0, len(facts))
	for _, fact := range facts {
		told = append(told, string(fact.ProtoReflect().Descriptor().Name()))
	}
	assert.Equal(t, []string{"ClashPlayerJoined", "ClashBetChanged", "ClashBetChanged", "ClashRulesChanged", "ClashBetsLocked", "ClashEnded"}, told)
	ended, ok := facts[5].(*clashesv1.ClashEnded)
	require.True(t, ok)
	assert.True(t, ended.GetTest())
}
