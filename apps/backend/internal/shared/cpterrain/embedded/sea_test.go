package embedded

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
)

func seaOf(t *testing.T, name string) (*sea, []uint32) {
	t.Helper()
	board, err := cpboards.Named(cpboards.Files(), name)
	require.NoError(t, err)
	geography, sea, err := loadGeography(board)
	require.NoError(t, err)
	require.Equal(t, board.Manifest.Tiles, geography.Stats().Tiles)
	_, tileOf, _, err := tilesOf(board)
	require.NoError(t, err)
	return sea, tileOf
}

func TestEachLatticePointIsTheTileThatHoldsItOrTheSea(t *testing.T) {
	for _, name := range []string{cpboards.Fixture, "siege-1"} {
		sea, tileOf := seaOf(t, name)

		for id, tile := range tileOf {
			require.Equal(t, tile, sea.tileAt(canonicalID(id)), "%s's point %d", name, id)
		}
	}
}

func TestEveryLatticePointTouches6AcrossTheFacesAndTheCorners5(t *testing.T) {
	sea, tileOf := seaOf(t, cpboards.Fixture)

	for id := range canonicalID(len(tileOf)) {
		places := sea.placesOf(id)
		for _, place := range places {
			require.Equal(t, id, sea.ids[place.face].of(sea.shape.cols, place.i, place.j), "point %d on face %d", id, place.face)
		}
		around := sea.around(places[0])
		if id < cornerCount {
			require.Len(t, around, 5, "corner %d", id)
		} else {
			require.Len(t, around, 6, "point %d", id)
		}
		for _, next := range around {
			back := sea.around(next)
			require.True(t, slices.ContainsFunc(back, func(p latticePoint) bool { return p.id == id }), "%d and %d", id, next.id)
		}
	}
}

func TestAWaveReachesTheTilesNextToItsSeaInItsReach(t *testing.T) {
	ground, err := Shipped(cpboards.Fixture)
	require.NoError(t, err)
	geography := ground.Geography()
	spacing := geography.Spacing()
	reach := 4 * spacing

	waves := 0
	for _, point := range fibonacciPoints(2000) {
		near, arc := geography.Nearest(point)
		if arc <= spacing || arc >= 2*spacing {
			continue
		}
		waves++

		sea := ground.Shore().Sea(point, near, reach)
		coast := sea.Coast

		require.NotEmpty(t, coast)
		require.NotEmpty(t, sea.Points)
		for _, at := range sea.Points {
			assert.Less(t, math.Acos(min(along(at, point.Unit()), 1)), reach, "the sea it fills is in its reach")
			_, off := geography.Nearest(at)
			assert.Greater(t, off, spacing/4, "no tile is its sea")
		}
		assert.Contains(t, coast, cpterrain.Landfall{Tile: near, Arc: arcTo(geography, point, near)}, "the tile nearest the point")
		assert.True(t, slices.IsSortedFunc(coast, func(a, b cpterrain.Landfall) int { return int(a.Tile) - int(b.Tile) }))
		for _, landfall := range coast {
			assert.Less(t, landfall.Arc, reach)
			assert.InDelta(t, arcTo(geography, point, landfall.Tile), landfall.Arc, 1e-12)
			assert.Less(t, len(geography.Neighbours(landfall.Tile)), cpterrain.MaxDegree, "tile %d touches the sea", landfall.Tile)
		}
	}
	assert.Greater(t, waves, 50)
}

func TestNoWaveReachesACoastFromLandOrBeyondItsReach(t *testing.T) {
	ground, err := Shipped(cpboards.Fixture)
	require.NoError(t, err)
	geography := ground.Geography()
	spacing := geography.Spacing()

	onLand, farOut := 0, 0
	for _, point := range fibonacciPoints(2000) {
		near, arc := geography.Nearest(point)
		switch {
		case arc < spacing/4:
			onLand++
			assert.Equal(t, cpterrain.Sea{}, ground.Shore().Sea(point, near, 4*spacing))
		case arc > 3*spacing:
			farOut++
			assert.Empty(t, ground.Shore().Sea(point, near, 2*spacing).Coast)
		}
	}
	assert.Positive(t, onLand)
	assert.Positive(t, farOut)
}

func arcTo(geography *cpterrain.Geography, point cpterrain.Vec3, tile uint32) float64 {
	at, _ := geography.Position(tile)
	return math.Acos(min(max(along(at, point.Unit()), -1), 1))
}

func fibonacciPoints(n int) []cpterrain.Vec3 {
	points := make([]cpterrain.Vec3, n)
	golden := math.Pi * (3 - math.Sqrt(5))
	for k := range n {
		y := 1 - 2*(float64(k)+0.5)/float64(n)
		r := math.Sqrt(1 - y*y)
		points[k] = cpterrain.Vec3{X: r * math.Cos(golden*float64(k)), Y: y, Z: r * math.Sin(golden*float64(k))}
	}
	return points
}
