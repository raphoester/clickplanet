package ground_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

func capitalsOf(t *testing.T, g *ground.Ground, flags ...ground.Flag) []ground.Tile {
	t.Helper()
	capitals := make([]ground.Tile, len(flags))
	for i, flag := range flags {
		capital, ok := g.Capital(flag)
		require.True(t, ok, flag)
		capitals[i] = capital
	}
	return capitals
}

func TestACapitalBetweenTheOthersFrontsThemAll(t *testing.T) {
	g := d100(t)

	fronts := g.Fronts(capitalsOf(t, g, "fr", "ad", "ie", "de"))

	assert.Equal(t, []int{3, 1, 1, 1}, fronts)
}

func TestCapitalsInALineFrontTheirNeighboursOnly(t *testing.T) {
	g := d100(t)

	fronts := g.Fronts(capitalsOf(t, g, "pt", "fr", "de", "by"))

	assert.Equal(t, []int{1, 2, 2, 1}, fronts)
}

func TestTwoCapitalsFrontEachOther(t *testing.T) {
	g := d100(t)

	assert.Equal(t, []int{1, 1}, g.Fronts(capitalsOf(t, g, "nz", "fr")))
	assert.Equal(t, []int{0}, g.Fronts(capitalsOf(t, g, "fr")))
}
