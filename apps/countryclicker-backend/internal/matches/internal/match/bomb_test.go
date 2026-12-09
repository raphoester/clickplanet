package match_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
)

func acrossTheWater(t *testing.T, g *ground.Ground, radius float64) (ground.Tile, ground.Tile) {
	t.Helper()
	for tile := ground.Tile(1); uint32(tile) <= g.Tiles(); tile++ {
		walked := g.Disc(tile, 8)
		for _, hit := range g.Within(tile, radius) {
			if hit != tile && !slices.Contains(walked, hit) {
				return tile, hit
			}
		}
	}
	require.Fail(t, "no tile has land within the radius that 8 steps do not reach")
	return 0, 0
}

func TestABombBlanksTheLandAcrossTheWaterInsideItsCircle(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 3)
	aim, island := acrossTheWater(t, g, m.BombRadius())
	m.Hold(0, aim, island)
	m.Give(0, match.Charges{Bombs: 1})

	blast, err := m.Drop(host.Guest, aim)

	require.NoError(t, err)
	assert.Contains(t, blast.Cleared, aim)
	assert.Contains(t, blast.Cleared, island, "no step leads to it, and the ring the page draws covers it")
}
