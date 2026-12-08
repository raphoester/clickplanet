package match_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
)

func TestAClickThatSplitsANationsLandBlanksThePartCutFromItsCapital(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 5, rival)
	berlin, _ := g.Capital("de")
	land := corridor(t, g, m, berlin, 8)
	m.Hold(1, land[1:]...)
	m.PutBox(land[7])
	middle := land[4]
	m.Hold(0, blankBeside(t, g, m, middle))

	take, err := click(m, host.Guest, middle, start.Add(time.Minute+time.Second))

	require.NoError(t, err)
	assert.ElementsMatch(t, land[5:], take.Cut)
	snapshot := m.Snapshot()
	assert.Equal(t, take.Version, snapshot.Version, "the cut is the click's own version")
	for _, tile := range land[1:4] {
		assert.Equal(t, match.Owner(2), snapshot.Owners[tile-1])
	}
	assert.Equal(t, match.Owner(1), snapshot.Owners[middle-1])
	for _, tile := range land[5:] {
		assert.Equal(t, match.Owner(0), snapshot.Owners[tile-1])
	}
	assert.Equal(t, 4, snapshot.Nations[1].Tiles)
	assert.False(t, snapshot.Nations[1].Out)
	assert.Contains(t, snapshot.Shields, match.Strike{Tile: berlin, Shields: 5})
	assert.Contains(t, snapshot.Boxes, land[7], "a box on a tile cut stays on the map")
	kept := m.Kept(start.Add(time.Minute + time.Second))
	assert.Equal(t, 1, kept.Players[0].Takes, "a tile cut counts as no take")
	assert.Zero(t, kept.Players[1].Takes)
}

func TestATakeAtTheTipOfTheLandCutsNothing(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	berlin, _ := g.Capital("de")
	land := corridor(t, g, m, berlin, 6)
	m.Hold(1, land[1:]...)
	tip := land[5]
	m.Hold(0, blankBeside(t, g, m, tip))

	take, err := click(m, host.Guest, tip, start.Add(time.Minute+time.Second))

	require.NoError(t, err)
	assert.Empty(t, take.Cut)
	assert.Equal(t, 5, m.Snapshot().Nations[1].Tiles)
}

func TestABombCutsTheBombersOwnLandBeyondItsBlast(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 5)
	paris, _ := g.Capital("fr")
	land := corridor(t, g, m, paris, 10)
	m.Hold(0, land[1:]...)
	m.Give(0, match.Charges{Bombs: 1})

	blast, err := m.Drop(host.Guest, land[5])

	require.NoError(t, err)
	assert.ElementsMatch(t, land[3:8], blast.Cleared)
	assert.ElementsMatch(t, land[8:], blast.Cut)
	assert.Empty(t, blast.Out)
	snapshot := m.Snapshot()
	assert.Equal(t, blast.Version, snapshot.Version)
	for _, tile := range land[:3] {
		assert.Equal(t, match.Owner(1), snapshot.Owners[tile-1])
	}
	for _, tile := range land[3:] {
		assert.Equal(t, match.Owner(0), snapshot.Owners[tile-1])
	}
	assert.Equal(t, 3, snapshot.Nations[0].Tiles)
}

func TestABridgeKeepsTheLandAcrossItLinked(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	paris, _ := g.Capital("fr")
	way, island := acrossABridge(t, g, m, paris)
	m.Hold(0, way[1:]...)
	m.Hold(0, island.end, island.side, island.other)
	m.Hold(1, island.enemy)

	take, err := click(m, rival.Guest, island.side, start.Add(time.Minute+time.Second))

	require.NoError(t, err)
	assert.Empty(t, take.Cut, "the island holds to Paris across the bridge")
	owners := m.Snapshot().Owners
	assert.Equal(t, match.Owner(1), owners[island.end-1])
	assert.Equal(t, match.Owner(1), owners[island.other-1])
	assert.Equal(t, match.Owner(2), owners[island.side-1])
}

func TestASpreadThatCutsAnEnemysLandBlanksItInItsClaim(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	berlin, _ := g.Capital("de")
	land := corridor(t, g, m, berlin, 8)
	m.Hold(1, land[1:]...)
	beside := blankBeside(t, g, m, land[4])
	m.Hold(0, blankBeside(t, g, m, beside))
	m.Give(0, match.Charges{Spreads: 1})

	changes, err := m.Click(host.Guest, beside, match.Use{Spread: true}, start.Add(time.Minute+time.Second), seeded())

	require.NoError(t, err)
	require.NotNil(t, changes[0].Take)
	assert.Empty(t, changes[0].Take.Cut, "the take of a blank tile cuts nothing")
	require.NotNil(t, changes[1].Claim)
	claim := changes[1].Claim
	taken := make([]ground.Tile, 0, len(claim.Takes))
	for _, take := range claim.Takes {
		taken = append(taken, take.Tile)
	}
	first := slices.IndexFunc(land, func(tile ground.Tile) bool { return slices.Contains(taken, tile) })
	require.Positive(t, first, "the spread takes the corridor")
	var beyond []ground.Tile
	for _, tile := range land[first+1:] {
		if !slices.Contains(taken, tile) {
			beyond = append(beyond, tile)
		}
	}
	require.NotEmpty(t, beyond)
	assert.ElementsMatch(t, beyond, claim.Cut)
	owners := m.Snapshot().Owners
	for _, tile := range beyond {
		assert.Equal(t, match.Owner(0), owners[tile-1])
	}
}

func TestABombThatBlanksACapitalWipesItsNationOut(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	germany := m.Snapshot().Nations[1]
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	land := corridor(t, g, m, germany.Capital, 6)
	m.Hold(1, land[1:]...)
	m.Give(0, match.Charges{Bombs: 1})

	blast, err := m.Drop(host.Guest, germany.Capital)

	require.NoError(t, err)
	require.Contains(t, blast.Cleared, germany.Capital)
	var rest []ground.Tile
	for _, tile := range land[1:] {
		if !slices.Contains(blast.Cleared, tile) {
			rest = append(rest, tile)
		}
	}
	require.NotEmpty(t, rest)
	assert.ElementsMatch(t, rest, blast.Cut, "a blank capital links no land")
	assert.Empty(t, blast.KnockOuts, "a bomb knocks out no nation")
	assert.Equal(t, []int{1}, blast.Out)
	snapshot := m.Snapshot()
	assert.True(t, snapshot.Nations[1].Out)
	assert.Zero(t, snapshot.Nations[1].Tiles)
	_, err = click(m, rival.Guest, g.Touching(germany.Capital)[0], at.Add(time.Second))
	require.ErrorIs(t, err, match.ErrOut)
}

func TestATakenCapitalBlanksItsNationsLand(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	germany := m.Snapshot().Nations[1]
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	land := corridor(t, g, m, germany.Capital, 6)
	m.Hold(1, land[1:]...)

	take, err := click(m, host.Guest, germany.Capital, at.Add(time.Second))

	require.NoError(t, err)
	require.Len(t, take.KnockOuts, 1)
	knockOut := take.KnockOuts[0]
	assert.Equal(t, rules.Blank, knockOut.Land)
	assert.ElementsMatch(t, land[1:], knockOut.Cleared)
	assert.Empty(t, knockOut.Taken)
	assert.Empty(t, knockOut.Cut)
	assert.Empty(t, take.Cut, "the knock-out blanks the land, after the take")
	assert.Equal(t, take.Version+1, knockOut.Version)
	assert.Equal(t, []int{1}, take.Out)
	snapshot := m.Snapshot()
	assert.Equal(t, match.Owner(1), snapshot.Owners[germany.Capital-1], "the taker keeps the capital")
	for _, tile := range land[1:] {
		assert.Equal(t, match.Owner(0), snapshot.Owners[tile-1])
	}
	assert.True(t, snapshot.Nations[1].Out)
	assert.Equal(t, take.Count, m.Kept(at).Players[0].Takes, "the land blanked counts as no take")
}

// corridor is a way of length tiles from root over blank land, root first: a shortest way on the lattice, so no tile of
// it touches another but the ones beside it, and none but root ends a bridge.
func corridor(t *testing.T, g *ground.Ground, m *match.Match, root ground.Tile, length int) []ground.Tile {
	t.Helper()
	owners := m.Snapshot().Owners
	from := map[ground.Tile]ground.Tile{root: 0}
	ring := []ground.Tile{root}
	for range length - 1 {
		var next []ground.Tile
		for _, tile := range ring {
			for _, other := range g.Neighbours(tile) {
				if _, seen := from[other]; seen || owners[other-1] != 0 || len(g.Touching(other)) != len(g.Neighbours(other)) {
					continue
				}
				from[other] = tile
				next = append(next, other)
			}
		}
		ring = next
	}
	require.NotEmpty(t, ring, "no way of %d tiles from tile %d", length, root)
	var way []ground.Tile
	for tile := ring[0]; tile != 0; tile = from[tile] {
		way = append([]ground.Tile{tile}, way...)
	}
	return way
}

// blankBeside is a blank tile next to tile, of no capital and no bridge.
func blankBeside(t *testing.T, g *ground.Ground, m *match.Match, tile ground.Tile) ground.Tile {
	t.Helper()
	owners := m.Snapshot().Owners
	for _, other := range g.Neighbours(tile) {
		if owners[other-1] == 0 && len(g.Touching(other)) == len(g.Neighbours(other)) {
			return other
		}
	}
	t.Fatalf("no blank tile beside %d", tile)
	return 0
}

// island is land across a bridge: the bridge's end, two tiles beside it that touch each other, and a blank tile beside
// the first of those for an enemy.
type island struct {
	end, side, other, enemy ground.Tile
}

// acrossABridge is the nearest bridge from root's landmass to another, with the way to it over blank land, root first.
func acrossABridge(t *testing.T, g *ground.Ground, m *match.Match, root ground.Tile) ([]ground.Tile, island) {
	t.Helper()
	owners := m.Snapshot().Owners
	home := landmass(g, root)
	from := map[ground.Tile]ground.Tile{root: 0}
	queue := []ground.Tile{root}
	for len(queue) > 0 {
		tile := queue[0]
		queue = queue[1:]
		for _, end := range g.Touching(tile)[len(g.Neighbours(tile)):] {
			if home.Contains(end) || owners[end-1] != 0 {
				continue
			}
			if found, ok := islandAt(g, owners, end); ok {
				var way []ground.Tile
				for at := tile; at != 0; at = from[at] {
					way = append([]ground.Tile{at}, way...)
				}
				return way, found
			}
		}
		for _, next := range g.Neighbours(tile) {
			if _, seen := from[next]; !seen && owners[next-1] == 0 {
				from[next] = tile
				queue = append(queue, next)
			}
		}
	}
	t.Fatal("no bridge to another landmass")
	return nil, island{}
}

func islandAt(g *ground.Ground, owners []match.Owner, end ground.Tile) (island, bool) {
	plain := func(tile ground.Tile) bool {
		return owners[tile-1] == 0 && len(g.Touching(tile)) == len(g.Neighbours(tile))
	}
	for _, side := range g.Neighbours(end) {
		for _, other := range g.Neighbours(end) {
			if side == other || !plain(side) || !plain(other) || !slices.Contains(g.Neighbours(side), other) {
				continue
			}
			for _, enemy := range g.Neighbours(side) {
				if enemy != end && enemy != other && plain(enemy) {
					return island{end: end, side: side, other: other, enemy: enemy}, true
				}
			}
		}
	}
	return island{}, false
}

// landmass is every tile the lattice links to tile.
func landmass(g *ground.Ground, tile ground.Tile) *cpcolls.Set[ground.Tile] {
	seen := cpcolls.NewSet(tile)
	queue := []ground.Tile{tile}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, next := range g.Neighbours(at) {
			if !seen.Contains(next) {
				seen.Add(next)
				queue = append(queue, next)
			}
		}
	}
	return seen
}
