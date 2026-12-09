package ground_test

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

func equatorRow(t *testing.T) *ground.Geography {
	t.Helper()

	positions := make([]float32, 0, 9)
	for _, a := range []float64{0, 0.1, 0.2} {
		positions = append(positions, float32(math.Cos(a)), float32(math.Sin(a)), 0)
	}

	geography, err := ground.NewGeography(positions, []ground.Edge{
		{From: 1, To: 2}, {From: 2, To: 1}, {From: 2, To: 3}, {From: 3, To: 2},
	})
	require.NoError(t, err)

	return geography
}

func TestWithinIsACircleOfArcAroundThePoint(t *testing.T) {
	geography := equatorRow(t)

	assert.Equal(t, []uint32{1, 2}, geography.Within(ground.Vec3{X: 1}, 0.15))
	assert.Equal(t, []uint32{1, 2, 3}, geography.Within(ground.Vec3{X: 5}, 0.25), "any length of centre will do")
	assert.Empty(t, geography.Within(ground.Vec3{}, 1))
}

func TestWithinReachesTilesNoEdgeLeadsTo(t *testing.T) {
	positions := make([]float32, 0, 6)
	for _, a := range []float64{0, 0.05} {
		positions = append(positions, float32(math.Cos(a)), float32(math.Sin(a)), 0)
	}
	across, err := ground.NewGeography(positions, nil)
	require.NoError(t, err)

	assert.Equal(t, []uint32{1, 2}, across.Within(ground.Vec3{X: 1}, 0.1),
		"two islands with water between them are both in the blast")
}

func TestWithinATileIsTheTileItsRingsAndTheTilesTheCircleReachesPastThem(t *testing.T) {
	g := d100(t)
	kyiv, _ := g.Capital("ua")

	circle := g.Within(kyiv, g.Radius(2))

	assert.Subset(t, circle, append(g.Disc(kyiv, 2), kyiv))
	assert.Subset(t, append(g.Disc(kyiv, 3), kyiv), circle)
	assert.GreaterOrEqual(t, len(circle), 19)
	assert.LessOrEqual(t, len(circle), 23)
	assert.Len(t, g.Within(kyiv, g.Radius(1)), 7)
	assert.Empty(t, g.Within(0, 1), "there is no tile 0")
}

func TestOnEveryBoardACircleHoldsItsRingsAndLandAcrossTheWater(t *testing.T) {
	for _, name := range []string{"d79", "d90", "d100", "d120", "d150"} {
		board, err := cpboards.Named(cpboards.Files(), name)
		require.NoError(t, err)
		g, err := ground.Load(board)
		require.NoError(t, err)

		missed, across := 0, 0
		for tile := ground.Tile(1); uint32(tile) <= g.Tiles(); tile++ {
			circle := g.Within(tile, g.Radius(2))
			for _, hit := range g.Disc(tile, 2) {
				if !slices.Contains(circle, hit) {
					missed++
				}
			}
			if across == 0 && !subset(circle, append(g.Disc(tile, 8), tile)) {
				across++
			}
		}

		assert.Zero(t, missed, "%s: a circle misses tiles of its two rings", name)
		assert.Positive(t, across, "%s: no circle holds land that 8 steps do not reach", name)
	}
}

func subset(tiles, of []ground.Tile) bool {
	for _, tile := range tiles {
		if !slices.Contains(of, tile) {
			return false
		}
	}
	return true
}
