package match_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// front is a war of France, the host's, against the rival's Germany, with a tile of France's next to Paris and a tile
// of Germany's next to it: the rival reaches the tile, and its bomb too.
func front(t *testing.T, g *ground.Ground) (*match.Match, ground.Tile) {
	t.Helper()
	return frontOf(t, g, 0)
}

// frontOf is a front whose capitals hold these shields: a bomb that blanks Paris cuts France's whole land.
func frontOf(t *testing.T, g *ground.Ground, shields int) (*match.Match, ground.Tile) {
	t.Helper()
	m := war(t, g, 2, shields, rival)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.Hold(0, tile)
	for _, next := range g.Touching(tile) {
		if next != paris {
			m.Hold(1, next)
			break
		}
	}
	return m, tile
}

func shieldsOn(m *match.Match, tile ground.Tile) int {
	for _, shielded := range m.Snapshot().Shields {
		if shielded.Tile == tile {
			return shielded.Shields
		}
	}
	return 0
}

func TestABoxCanHoldShieldsUpToShieldPerBox(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.Seats, r.SeatsPerNation = 2, 1
	r.Loot.Weights = rules.Weights{Shield: 1}
	m := warOf(t, g, r)
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	m.PutBox(tile)

	loot := lootOf(use(t, m, host.Guest, tile, match.Use{}, played))

	require.Len(t, loot, 1)
	assert.Equal(t, match.Shield, loot[0].Kind)
	assert.GreaterOrEqual(t, loot[0].Gained, 1)
	assert.LessOrEqual(t, loot[0].Gained, r.Loot.ShieldPerBox)
	assert.Equal(t, match.Charges{Shields: loot[0].Gained}, m.Snapshot().Seats[0].Charges)
}

func TestAShieldGoesOnATileOfTheNationAndSpendsOne(t *testing.T) {
	g := boardGround(t)
	m, tile := front(t, g)
	m.Give(0, match.Charges{Shields: 2})
	version := m.Snapshot().Version

	placement, err := m.PlaceShield(host.Guest, tile)

	require.NoError(t, err)
	assert.Equal(t, match.Placement{
		Tile: tile, Seat: 0, Version: version + 1, Shields: 1, Charges: match.Charges{Shields: 1},
	}, placement)
	assert.Equal(t, 1, shieldsOn(m, tile))
	assert.Equal(t, match.Charges{Shields: 1}, m.Snapshot().Seats[0].Charges)
}

func TestAShieldIsRefusedOffTheNationsLandAtTheCapOrWithNoneHeld(t *testing.T) {
	g := boardGround(t)
	most, held := rules.TheLoot().ShieldPerTile, rules.TheLoot().ShieldHeld
	for name, refused := range map[string]struct {
		guest string
		held  int
		fill  bool
		at    func(m *match.Match, tile ground.Tile) ground.Tile
		want  error
	}{
		"no seat": {"guest-9", held, false, mine, match.ErrNotSeated},
		"off the board": {
			host.Guest, held, false, func(*match.Match, ground.Tile) ground.Tile { return ground.Tile(g.Tiles() + 1) },
			match.ErrOffBoard,
		},
		"neutral ground": {
			host.Guest, held, false, func(m *match.Match, tile ground.Tile) ground.Tile { return unheldNextTo(g, m, tile) },
			match.ErrNotYourTile,
		},
		"an enemy's tile": {
			host.Guest, held, false, func(m *match.Match, _ ground.Tile) ground.Tile { return m.Snapshot().Nations[1].Capital },
			match.ErrNotYourTile,
		},
		"a tile at its cap": {host.Guest, held, true, mine, match.ErrTileFull},
		"none held":         {host.Guest, 0, false, mine, match.ErrNoShield},
	} {
		t.Run(name, func(t *testing.T) {
			m, tile := front(t, g)
			m.Give(0, match.Charges{Shields: refused.held})
			if refused.fill {
				for range most {
					require.NoError(t, placed(m, host.Guest, tile))
				}
			}
			before := m.Snapshot()

			err := placed(m, refused.guest, refused.at(m, tile))

			require.ErrorIs(t, err, refused.want)
			assert.Equal(t, before.Shields, m.Snapshot().Shields, "a refused shield goes nowhere")
			assert.Equal(t, before.Seats, m.Snapshot().Seats, "a refused shield is kept")
			assert.Equal(t, before.Version, m.Snapshot().Version)
		})
	}
}

func mine(_ *match.Match, tile ground.Tile) ground.Tile {
	return tile
}

func TestACapitalAboveTheCapTakesNoShield(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")
	m.Give(0, match.Charges{Shields: 1})

	_, err := m.PlaceShield(host.Guest, paris)

	require.ErrorIs(t, err, match.ErrTileFull)
	assert.Equal(t, 10, shieldsOn(m, paris))
}

func TestAShieldIsRefusedBeforeTheMatchPlaysAndOnceTheNationIsOut(t *testing.T) {
	g := boardGround(t)
	lobby := newMatch(t, g)
	paris, _ := g.Capital("fr")
	_, err := lobby.PlaceShield(host.Guest, paris)
	require.ErrorIs(t, err, match.ErrNotPlaying)

	m := war(t, g, 3, 0, rival)
	berlin := m.Snapshot().Nations[1].Capital
	m.Give(1, match.Charges{Shields: 1})
	at := march(t, g, m, berlin, played)
	_, err = click(m, host.Guest, berlin, at.Add(time.Second))
	require.NoError(t, err)
	require.True(t, m.Snapshot().Nations[1].Out)

	_, err = m.PlaceShield(rival.Guest, berlin)
	require.ErrorIs(t, err, match.ErrOut)
}

func TestAClickStrikesAPlacedShieldAsACapitalsAndTheLastClickTakesTheTile(t *testing.T) {
	g := boardGround(t)
	m, tile := front(t, g)
	m.Give(0, match.Charges{Shields: 2})
	for range 2 {
		require.NoError(t, placed(m, host.Guest, tile))
	}

	first, err := click(m, rival.Guest, tile, played)
	require.NoError(t, err)
	second, err := click(m, rival.Guest, tile, played.Add(time.Second))
	require.NoError(t, err)
	third, err := click(m, rival.Guest, tile, played.Add(2*time.Second))
	require.NoError(t, err)

	assert.True(t, first.Struck)
	assert.Equal(t, match.Owner(1), first.Owner)
	assert.Equal(t, 1, first.Shields)
	assert.True(t, second.Struck)
	assert.Equal(t, 0, second.Shields)
	assert.False(t, third.Struck)
	assert.Equal(t, match.Owner(2), third.Owner)
	assert.Equal(t, 0, shieldsOn(m, tile))
}

func TestABombOnAPlacedShieldStrikesOneAndTheTileKeepsItsFlag(t *testing.T) {
	g := boardGround(t)
	m, tile := frontOf(t, g, 5)
	m.Give(0, match.Charges{Shields: 2})
	for range 2 {
		require.NoError(t, placed(m, host.Guest, tile))
	}
	m.Give(1, match.Charges{Bombs: 1})

	blast, err := m.Drop(rival.Guest, tile)

	require.NoError(t, err)
	assert.Contains(t, blast.Struck, match.Strike{Tile: tile, Shields: 1})
	assert.NotContains(t, blast.Cleared, tile)
	assert.Equal(t, match.Owner(1), m.Snapshot().Owners[tile-1])
	assert.Equal(t, 1, shieldsOn(m, tile))
}

func TestAKnockOutTakesThePlacedShieldsOffTheLandItBlanksOrHandsOver(t *testing.T) {
	g := boardGround(t)
	for land, owner := range map[rules.KnockOut]match.Owner{rules.Blank: 0, rules.ToTaker: 1} {
		t.Run(string(land), func(t *testing.T) {
			r := defaultRules()
			r.Seats, r.SeatsPerNation, r.CapitalShields, r.KnockOut = 3, 1, 0, land
			m := warOf(t, g, r, rival)
			germany := m.Snapshot().Nations[1]
			at := march(t, g, m, germany.Capital, start.Add(time.Minute))
			tiles := unheld(m, g.Disc(germany.Capital, 2))
			m.Hold(1, tiles...)
			m.Give(1, match.Charges{Shields: 1})
			require.NoError(t, placed(m, rival.Guest, tiles[0]))

			take, err := click(m, host.Guest, germany.Capital, at.Add(time.Second))

			require.NoError(t, err)
			require.Len(t, take.KnockOuts, 1)
			assert.Equal(t, owner, m.Snapshot().Owners[tiles[0]-1])
			assert.Zero(t, shieldsOn(m, tiles[0]))
		})
	}
}

func TestAKeptMatchRestoresThePlacedShields(t *testing.T) {
	g := boardGround(t)
	m, tile := front(t, g)
	m.Give(0, match.Charges{Shields: 3})
	require.NoError(t, placed(m, host.Guest, tile))
	require.NoError(t, placed(m, host.Guest, tile))
	kept := m.Kept(played)

	restored, err := kept.Restore(g, played.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, m.Snapshot().Shields, restored.Snapshot().Shields)
	assert.Equal(t, match.Charges{Shields: 1}, restored.Snapshot().Seats[0].Charges)
}

func TestAKeptShieldOnNeutralGroundDoesNotRestore(t *testing.T) {
	g := boardGround(t)
	m, tile := front(t, g)
	kept := m.Kept(played)
	kept.Shields = append(kept.Shields, match.Strike{Tile: unheldNextTo(g, m, tile), Shields: 1})

	_, err := kept.Restore(g, played)

	require.ErrorIs(t, err, match.ErrNotRestorable)
}

func placed(m *match.Match, guest string, tile ground.Tile) error {
	_, err := m.PlaceShield(guest, tile)
	return err //nolint:wrapcheck // the test reads the match's error.
}

// unheldNextTo is a tile of no nation next to tile.
func unheldNextTo(g *ground.Ground, m *match.Match, tile ground.Tile) ground.Tile {
	owners := m.Snapshot().Owners
	for _, next := range g.Touching(tile) {
		if owners[next-1] == 0 {
			return next
		}
	}
	return 0
}

func TestALandCutOffLosesTheShieldsPlacedOnIt(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	berlin, _ := g.Capital("de")
	land := corridor(t, g, m, berlin, 8)
	m.Hold(1, land[1:]...)
	m.Give(1, match.Charges{Shields: 2})
	for _, tile := range []ground.Tile{land[2], land[6]} {
		_, err := m.PlaceShield(rival.Guest, tile)
		require.NoError(t, err)
	}
	middle := land[4]
	m.Hold(0, blankBeside(t, g, m, middle))

	take, err := click(m, host.Guest, middle, start.Add(time.Minute+time.Second))

	require.NoError(t, err)
	assert.Contains(t, take.Cut, land[6])
	assert.Zero(t, shieldsOn(m, land[6]), "a tile cut loses the shields placed on it")
	assert.Equal(t, 1, shieldsOn(m, land[2]), "the land still linked to its capital keeps its shields")
}
