package ground_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

// tail grows land a tile at a time from its last tile, each new tile touching no other tile of it.
func tail(t *testing.T, g *ground.Ground, land []ground.Tile, from ground.Tile, tiles int) []ground.Tile {
	t.Helper()
	grown := make([]ground.Tile, 0, tiles)
	for range tiles {
		next := ground.Tile(0)
		for _, other := range g.Touching(from) {
			touched := 0
			for _, near := range g.Touching(other) {
				if slices.Contains(land, near) {
					touched++
				}
			}
			if !slices.Contains(land, other) && touched == 1 {
				next = other
				break
			}
		}
		require.NotZero(t, next, "no tile grows the tail from %d", from)
		land, grown, from = append(land, next), append(grown, next), next
	}
	return grown
}

func TestAJointCutsTheLandPastIt(t *testing.T) {
	g := d100(t)
	kyiv, _ := g.Capital("ua")
	land := append([]ground.Tile{kyiv}, g.Disc(kyiv, 1)...)
	root := land[1]
	grown := tail(t, g, land, root, 4)
	land = append(land, grown...)

	var joints ground.Joints
	joints.Clear(g.Tiles())
	joints.Read(g, kyiv, func(tile ground.Tile) bool { return slices.Contains(land, tile) })

	assert.Equal(t, len(land)-1, joints.Cut(kyiv), "the root's loss cuts every other tile")
	assert.Equal(t, 4, joints.Cut(root))
	assert.Equal(t, []int{3, 2, 1, 0}, []int{
		joints.Cut(grown[0]), joints.Cut(grown[1]), joints.Cut(grown[2]), joints.Cut(grown[3]),
	})
	assert.Zero(t, joints.Cut(land[2]), "the ring holds through the root")
}

func TestJointsKeepEveryLandReadUntilCleared(t *testing.T) {
	g := d100(t)
	kyiv, _ := g.Capital("ua")
	paris, _ := g.Capital("fr")
	ukraine := append([]ground.Tile{kyiv}, g.Disc(kyiv, 1)...)
	france := []ground.Tile{paris, g.Neighbours(paris)[0]}

	var joints ground.Joints
	joints.Clear(g.Tiles())
	joints.Read(g, kyiv, func(tile ground.Tile) bool { return slices.Contains(ukraine, tile) })
	joints.Read(g, paris, func(tile ground.Tile) bool { return slices.Contains(france, tile) })

	assert.Equal(t, 6, joints.Cut(kyiv))
	assert.Equal(t, 1, joints.Cut(paris))
	joints.Clear(g.Tiles())
	assert.Zero(t, joints.Cut(kyiv))
	assert.Zero(t, joints.Cut(paris))
}
