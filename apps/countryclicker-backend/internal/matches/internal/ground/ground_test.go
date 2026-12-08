package ground_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

func TestTheBoardRebuildsItsTilesAndItsCapitals(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)

	g, err := ground.Load(board)
	require.NoError(t, err)

	assert.Equal(t, board.Manifest.Tiles, g.Tiles())
	paris, ok := g.Capital("fr")
	require.True(t, ok, "France has no capital on d100")
	assert.True(t, g.Valid(paris))
	assert.NotEmpty(t, g.Touching(paris))
	assert.Greater(t, len(g.Flags()), 100)
}

func TestEveryTileTouchesTheTilesThatTouchIt(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)

	for tile := ground.Tile(1); uint32(tile) <= g.Tiles(); tile++ {
		for _, other := range g.Touching(tile) {
			assert.Contains(t, g.Touching(other), tile, "%d touches %d, not back", tile, other)
		}
	}
}

func TestAFlagWithNoGroundHasNoCapital(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)

	_, ok := g.Capital("va")
	assert.False(t, ok)
}

func TestABombOfSixRingsClearsAboutAHundredAndThirtyTilesInland(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	kyiv, _ := g.Capital("ua")

	blast := g.Blast(kyiv, g.Radius(6))

	assert.Contains(t, blast, kyiv)
	for _, neighbour := range g.Touching(kyiv) {
		assert.Contains(t, blast, neighbour)
	}
	assert.InDelta(t, 131, len(blast), 25, "π × 6² × 2/√3 tiles, give or take the coast")
}

func TestABlastOffTheBoardClearsNothing(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)

	assert.Empty(t, g.Blast(0, g.Radius(6)))
}

func TestTwoCapitalsAreTheirGreatCircleApart(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	paris, _ := g.Capital("fr")
	berlin, _ := g.Capital("de")

	assert.InDelta(t, 880, g.Apart(paris, berlin), 100)
	assert.InDelta(t, 0, g.Apart(paris, paris), 1e-9)
}

func TestTheKnobsThatCountTilesScaleWithTheBoard(t *testing.T) {
	for _, board := range []struct {
		name    string
		shields int
		rings   float64
	}{
		{name: "d150", shields: 14, rings: 4},
		{name: "d120", shields: 22, rings: 5},
		{name: "d100", shields: 32, rings: 6},
		{name: "d90", shields: 40, rings: 7},
		{name: "d79", shields: 50, rings: 8},
	} {
		manifest, err := cpboards.Named(cpboards.Files(), board.name)
		require.NoError(t, err)
		g, err := ground.Load(manifest)
		require.NoError(t, err)

		assert.Equal(t, board.shields, g.CapitalShields(), "%s: 50 shields on 27,259 tiles, scaled", board.name)
		assert.InDelta(t, board.rings, g.BombRings(), 0, "%s: about 600 km of ground", board.name)
		assert.InDelta(t, 600, g.Radius(g.BombRings())*ground.EarthKm, 80, "%s: a blast's radius in km", board.name)
	}
}
