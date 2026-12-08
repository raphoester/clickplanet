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

func TestEveryBoardSeatsTheCountriesItsLatticeMisses(t *testing.T) {
	for _, name := range []string{"d150", "d120", "d100", "d90", "d79"} {
		board, err := cpboards.Named(cpboards.Files(), name)
		require.NoError(t, err)
		g, err := ground.Load(board)
		require.NoError(t, err)

		for _, flag := range []ground.Flag{"va", "mc", "sm", "li", "gi", "mv", "tv", "sg", "mt", "bb"} {
			_, ok := g.Capital(flag)
			assert.True(t, ok, "%s has no capital on %s", flag, name)
		}
	}
}

func TestAFlagWithNoGroundHasNoCapital(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d150")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)

	_, ok := g.Capital("nc")
	assert.False(t, ok, "New Caledonia is no flag of Country Clicker's, and d150 misses it")
}

func TestADiscOfTwoRingsHoldsEighteenTilesInland(t *testing.T) {
	g := d100(t)
	kyiv, _ := g.Capital("ua")

	disc := g.Disc(kyiv, 2)

	assert.Len(t, disc, 18, "19 tiles with the centre")
	assert.NotContains(t, disc, kyiv)
	assert.ElementsMatch(t, g.Neighbours(kyiv), disc[:6], "the nearest ring first")
	assert.Len(t, g.Disc(kyiv, 1), 6)
}

func TestNearWalksTheStepsOfATakeBridgesIncluded(t *testing.T) {
	g := d100(t)
	kyiv, _ := g.Capital("ua")
	far := g.Disc(kyiv, 5)[len(g.Disc(kyiv, 4))]

	assert.True(t, g.Near(kyiv, 0, func(tile ground.Tile) bool { return tile == kyiv }))
	assert.True(t, g.Near(kyiv, 5, func(tile ground.Tile) bool { return tile == far }))
	assert.False(t, g.Near(kyiv, 4, func(tile ground.Tile) bool { return tile == far }))
}

func TestSpreadCountsTheStepsFromTheNearestTile(t *testing.T) {
	g := d100(t)
	kyiv, _ := g.Capital("ua")

	away := g.Spread([]ground.Tile{kyiv}, 2)

	assert.Equal(t, 0, away[kyiv-1])
	for _, tile := range g.Disc(kyiv, 1) {
		assert.Equal(t, 1, away[tile-1])
	}
	reached := 0
	for _, steps := range away {
		if steps >= 0 {
			reached++
		}
	}
	assert.Equal(t, 19, reached)
}

func TestAnInlandTileIsNotOnTheEdge(t *testing.T) {
	g := d100(t)
	kyiv, _ := g.Capital("ua")

	assert.False(t, g.OnEdge(kyiv))
}

func d100(t *testing.T) *ground.Ground {
	t.Helper()
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	return g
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

func TestACapitalsShieldsScaleWithTheBoard(t *testing.T) {
	for _, board := range []struct {
		name    string
		shields int
	}{
		{name: "d150", shields: 14},
		{name: "d120", shields: 22},
		{name: "d100", shields: 32},
		{name: "d90", shields: 40},
		{name: "d79", shields: 50},
	} {
		manifest, err := cpboards.Named(cpboards.Files(), board.name)
		require.NoError(t, err)
		g, err := ground.Load(manifest)
		require.NoError(t, err)

		assert.Equal(t, board.shields, g.CapitalShields(), "%s: 50 shields on 27,259 tiles, scaled", board.name)
	}
}
