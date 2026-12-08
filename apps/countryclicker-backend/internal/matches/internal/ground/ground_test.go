package ground_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

func TestTheSmallBoardRebuildsItsTilesAndItsCapitals(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "small")
	require.NoError(t, err)

	g, err := ground.Load(board)
	require.NoError(t, err)

	assert.Equal(t, board.Manifest.Tiles, g.Tiles())
	paris, ok := g.Capital("fr")
	require.True(t, ok, "France has no capital on small")
	assert.True(t, g.Valid(paris))
	assert.NotEmpty(t, g.Touching(paris))
	assert.Greater(t, len(g.Flags()), 100)
}

func TestEveryTileTouchesTheTilesThatTouchIt(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "small")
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
	board, err := cpboards.Named(cpboards.Files(), "small")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)

	_, ok := g.Capital("va")
	assert.False(t, ok)
}
