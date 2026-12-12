package match

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

func sightBoard(t *testing.T) *ground.Ground {
	t.Helper()
	board, err := cpboards.Named(cpboards.Files(), "d150")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	return g
}

func TestBoxSightFollowsPlacementLootAndRestore(t *testing.T) {
	g := sightBoard(t)
	m := &Match{ground: g, rules: rules.Rules{Loot: rules.TheLoot()}, seats: []Seat{{}}}
	check := func(tiles ...ground.Tile) {
		t.Helper()
		require.Equal(t, len(tiles), m.Boxes())
		steps := m.boxes.distances(g)
		for i, distance := range g.Spread(tiles, lootSight) {
			if int(steps[i]) != distance+1 {
				t.Fatalf("tile %d sees a box %d steps away, want %d", i+1, int(steps[i])-1, distance)
			}
		}
	}
	paris, _ := g.Capital("fr")
	near := g.Touching(paris)[0]
	check()
	m.PutBox(paris)
	check(paris)
	m.PutBox(near)
	m.PutBox(near)
	check(paris, near)
	assert.Zero(t, testing.AllocsPerRun(10, func() { m.boxes.distances(g) }))

	saved := m.boxes.snapshot()
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // seeded loot.
	m.open(0, paris, random)
	check(near)
	m.open(0, near, random)
	check()
	assert.Equal(t, []ground.Tile{min(paris, near), max(paris, near)}, saved)
	require.NoError(t, m.restoreLoot(Kept{Boxes: saved}, time.Time{}))
	check(paris, near)
}

func TestTurnsShareBuffersButKeepTheirOwnFrontAndBombRange(t *testing.T) {
	g := sightBoard(t)
	paris, _ := g.Capital("fr")
	next := g.Touching(paris)[0]
	m := &Match{ground: g, owners: make([]Owner, g.Tiles()), tiles: []int{1, 1}}
	m.owners[paris-1], m.owners[next-1] = 1, 2
	for _, owner := range []Owner{1, 2, 1} {
		home, enemy := paris, next
		if owner == 2 {
			home, enemy = next, paris
		}
		front := m.frontier(owner)
		neutral := slices.DeleteFunc(slices.Clone(g.Touching(home)), func(tile ground.Tile) bool { return tile == enemy })
		assert.Equal(t, append(neutral, enemy), front.reach, "the bot scores neutral tiles before enemy tiles")
		var walked []ground.Tile
		front.within(g, 3, func(tile ground.Tile) { walked = append(walked, tile) })
		assert.Equal(t, []ground.Tile{home}, front.land, "the next rule still needs the nation's original land")
		var want []ground.Tile
		for i, steps := range g.Spread(front.land, 3) {
			if steps > 0 {
				want = append(want, ground.Tile(i+1))
			}
		}
		slices.Sort(walked)
		assert.Equal(t, want, walked)
	}
}
