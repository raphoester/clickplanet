package match_test

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

var rival = match.Player{Guest: "guest-2", Name: "Guest 1234"}

// war is a match of one seat a nation, the host's France against nations more: it plays from a minute after start, and
// no tick plays its bots unless a test ticks it.
func war(t *testing.T, g *ground.Ground, nations, shields int, guests ...match.Player) *match.Match {
	t.Helper()
	r := defaultRules()
	r.Seats, r.SeatsPerNation, r.CapitalShields = nations, 1, shields
	return warOf(t, g, r, guests...)
}

// warOf is a war on rules of one seat a nation.
func warOf(t *testing.T, g *ground.Ground, r rules.Rules, guests ...match.Player) *match.Match {
	t.Helper()
	m, err := match.New(match.ID(uuid.New()), g, r, host, "fr", start)
	require.NoError(t, err)
	flags := []ground.Flag{"de", "es"}
	for i, guest := range guests {
		require.NoError(t, m.Join(guest, flags[i], start))
	}
	require.True(t, m.Tick(start.Add(time.Minute), seeded()).Started)
	return m
}

// march clicks the host's way to the tile next to target, one click every 300 ms from at, along the shortest way over
// the board. It answers the time after its last click.
func march(t *testing.T, g *ground.Ground, m *match.Match, target ground.Tile, at time.Time) time.Time {
	t.Helper()
	for range 500 {
		path := way(g, m.Snapshot().Owners, 1, target)
		require.NotEmpty(t, path, "no way to tile %d", target)
		if len(path) == 1 {
			return at
		}
		at = at.Add(300 * time.Millisecond)
		_, err := click(m, host.Guest, path[0], at)
		require.NoError(t, err)
	}
	t.Fatalf("no way to tile %d in 500 clicks", target)
	return at
}

// way is the tiles from owner's land to target, target last, its first one next to the land.
func way(g *ground.Ground, owners []match.Owner, owner match.Owner, target ground.Tile) []ground.Tile {
	from := map[ground.Tile]ground.Tile{}
	var queue []ground.Tile
	for i, held := range owners {
		if held == owner {
			tile := ground.Tile(i + 1)
			from[tile] = 0
			queue = append(queue, tile)
		}
	}
	for len(queue) > 0 {
		tile := queue[0]
		queue = queue[1:]
		if tile == target {
			var path []ground.Tile
			for ; owners[tile-1] != owner; tile = from[tile] {
				path = append([]ground.Tile{tile}, path...)
			}
			return path
		}
		for _, next := range g.Touching(tile) {
			if _, seen := from[next]; !seen {
				from[next] = tile
				queue = append(queue, next)
			}
		}
	}
	return nil
}

func TestEachCapitalStartsWithItsShields(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)

	snapshot := m.Snapshot()

	want := make([]match.Strike, 0, 2)
	for _, nation := range snapshot.Nations {
		want = append(want, match.Strike{Tile: nation.Capital, Shields: 10})
	}
	assert.ElementsMatch(t, want, snapshot.Shields)
}

func TestAClickOnAShieldedCapitalStrikesAShieldAndTheLastClickTakesIt(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 2)
	enemy := m.Snapshot().Nations[1]
	at := march(t, g, m, enemy.Capital, start.Add(time.Minute))

	first, err := click(m, host.Guest, enemy.Capital, at.Add(time.Second))
	require.NoError(t, err)
	second, err := click(m, host.Guest, enemy.Capital, at.Add(2*time.Second))
	require.NoError(t, err)
	third, err := click(m, host.Guest, enemy.Capital, at.Add(3*time.Second))
	require.NoError(t, err)

	assert.True(t, first.Struck)
	assert.Equal(t, enemy.Owner(), first.Owner)
	assert.Equal(t, 1, first.Shields)
	assert.True(t, second.Struck)
	assert.Equal(t, 0, second.Shields)
	assert.Equal(t, first.Count, second.Count, "a strike is no take")
	assert.False(t, third.Struck)
	assert.Equal(t, match.Owner(1), third.Owner)
	assert.Equal(t, first.Count+1, third.Count)
	assert.Equal(t, []int{1}, third.Out, "the enemy held its capital alone")
	assert.False(t, third.Ended, "a third nation stands")
	assert.True(t, m.Snapshot().Nations[1].Out)
}

func TestTheLastNationStandingWinsAtOnce(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 0)
	enemy := m.Snapshot().Nations[1]
	at := march(t, g, m, enemy.Capital, start.Add(time.Minute))

	take, err := click(m, host.Guest, enemy.Capital, at.Add(time.Second))

	require.NoError(t, err)
	assert.True(t, take.Ended)
	assert.Equal(t, match.Ended, m.Phase())
	result := m.Result()
	assert.Equal(t, match.LastStanding, result.Reason)
	assert.Equal(t, 0, result.Winner)
	_, err = click(m, host.Guest, g.Touching(enemy.Capital)[0], at.Add(2*time.Second))
	require.ErrorIs(t, err, match.ErrNotPlaying)
}

func TestATakenCapitalKnocksItsNationOutAndHandsItsLandToTheTaker(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	germany := m.Snapshot().Nations[1]
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	land := unheld(m, g.Disc(germany.Capital, 2))
	m.Hold(1, land...)

	take, err := click(m, host.Guest, germany.Capital, at.Add(time.Second))

	require.NoError(t, err)
	require.Len(t, take.KnockOuts, 1)
	knockOut := take.KnockOuts[0]
	assert.Equal(t, 1, knockOut.Nation)
	assert.Equal(t, 0, knockOut.By)
	assert.Equal(t, 0, knockOut.Seat)
	assert.Equal(t, germany.Capital, knockOut.Capital)
	assert.Equal(t, take.Version+1, knockOut.Version)
	assert.ElementsMatch(t, land, knockOut.Taken)
	assert.Equal(t, []int{1}, take.Out)
	assert.False(t, take.Ended, "a third nation stands")
	snapshot := m.Snapshot()
	assert.Equal(t, knockOut.Version, snapshot.Version)
	for _, tile := range land {
		assert.Equal(t, match.Owner(1), snapshot.Owners[tile-1])
	}
	assert.True(t, snapshot.Nations[1].Out)
	assert.Zero(t, snapshot.Nations[1].Tiles)
	kept := m.Kept(at)
	assert.Equal(t, take.Count, kept.Players[0].Takes, "the land handed over counts as no take")
	for _, hold := range kept.Holds {
		if slices.Contains(land, hold.Tile) {
			assert.Equal(t, 0, hold.Seat, "the seat that took the capital holds it")
		}
	}
	_, err = click(m, rival.Guest, g.Touching(germany.Capital)[0], at.Add(2*time.Second))
	require.ErrorIs(t, err, match.ErrOut)
}

func TestACapitalABombBlankedFallsToTheNextTakeOfAnotherNation(t *testing.T) {
	g := boardGround(t)
	m, germany, at := bombedCapital(t, g)
	beside := g.Touching(germany.Capital)[0]
	m.Hold(0, beside)

	take, err := click(m, host.Guest, germany.Capital, at.Add(time.Second))

	require.NoError(t, err)
	require.Len(t, take.KnockOuts, 1)
	assert.Equal(t, 1, take.KnockOuts[0].Nation)
	assert.NotEmpty(t, take.KnockOuts[0].Taken)
	assert.True(t, m.Snapshot().Nations[1].Out)
}

func TestANationTakesBackTheCapitalABombBlanked(t *testing.T) {
	g := boardGround(t)
	m, germany, at := bombedCapital(t, g)
	m.Hold(1, g.Touching(germany.Capital)[0])

	take, err := click(m, rival.Guest, germany.Capital, at.Add(time.Second))

	require.NoError(t, err)
	assert.Empty(t, take.KnockOuts)
	assert.False(t, m.Snapshot().Nations[1].Out)
}

// bombedCapital is a war of three in which the host's bomb blanked Germany's capital, Germany holding land further.
func bombedCapital(t *testing.T, g *ground.Ground) (*match.Match, match.NationCount, time.Time) {
	t.Helper()
	m := war(t, g, 3, 0, rival)
	germany := m.Snapshot().Nations[1]
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	near := g.Disc(germany.Capital, 2)
	var far []ground.Tile
	for _, tile := range unheld(m, g.Disc(germany.Capital, 4)) {
		if !slices.Contains(near, tile) {
			far = append(far, tile)
		}
	}
	m.Hold(1, far...)
	m.Give(0, match.Charges{Bombs: 1})
	blast, err := m.Drop(host.Guest, germany.Capital)
	require.NoError(t, err)
	require.Contains(t, blast.Cleared, germany.Capital)
	require.Empty(t, blast.KnockOuts, "a bomb knocks out no nation")
	require.False(t, m.Snapshot().Nations[1].Out)
	return m, germany, at
}

// unheld is the tiles no nation holds.
func unheld(m *match.Match, tiles []ground.Tile) []ground.Tile {
	owners := m.Snapshot().Owners
	var blank []ground.Tile
	for _, tile := range tiles {
		if owners[tile-1] == 0 {
			blank = append(blank, tile)
		}
	}
	return blank
}

func TestAMatchThatRunsItsTimeEndsByTime(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)

	moment := m.Tick(start.Add(11*time.Minute), seeded())

	require.True(t, moment.Ended)
	assert.Equal(t, match.TimeUp, m.Result().Reason)
}

func TestASeatOfANationWipedOutCanNeitherClickNorBomb(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 0, rival)
	germany := m.Snapshot().Nations[1]
	require.Equal(t, ground.Flag("de"), germany.Flag)
	m.Give(1, match.Charges{Bombs: 1})
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	_, err := click(m, host.Guest, germany.Capital, at.Add(time.Second))
	require.NoError(t, err)

	_, err = click(m, rival.Guest, g.Touching(germany.Capital)[0], at.Add(2*time.Second))
	require.ErrorIs(t, err, match.ErrOut)
	_, err = m.Drop(rival.Guest, germany.Capital)
	require.ErrorIs(t, err, match.ErrOut)
	assert.Equal(t, match.Playing, m.Phase())
}

func TestABombBlanksEveryHeldTileInItsTwoRingsButStrikesAShieldedOne(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 3)
	paris, _ := g.Capital("fr")
	m.Hold(0, g.Disc(paris, 3)...)
	m.Give(0, match.Charges{Bombs: 1})

	blast, err := m.Drop(host.Guest, paris)

	require.NoError(t, err)
	assert.Equal(t, []match.Strike{{Tile: paris, Shields: 2}}, blast.Struck)
	assert.ElementsMatch(t, g.Disc(paris, 2), blast.Cleared, "the 18 tiles of its two rings, the capital kept")
	assert.Equal(t, 0, blast.Charges.Bombs)
	assert.Empty(t, blast.Out)
	snapshot := m.Snapshot()
	for _, tile := range blast.Cleared {
		assert.Equal(t, match.Owner(0), snapshot.Owners[tile-1])
	}
	_, err = m.Drop(host.Guest, paris)
	require.ErrorIs(t, err, match.ErrNoBomb)
}

func TestNoBombIsHeldBeforeABoxGivesOne(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")

	_, err := m.Drop(host.Guest, paris)

	require.ErrorIs(t, err, match.ErrNoBomb)
	assert.Equal(t, match.Charges{}, m.Snapshot().Seats[0].Charges)
}

func TestABombFurtherThanItsRangeFromTheNationsLandIsRefused(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")
	m.Give(0, match.Charges{Bombs: 1})
	steps := g.Spread([]ground.Tile{paris}, 6)
	var far, edge ground.Tile
	for i, away := range steps {
		switch away {
		case 6:
			far = ground.Tile(i + 1)
		case 5:
			edge = ground.Tile(i + 1)
		}
	}
	require.NotZero(t, far)
	require.NotZero(t, edge)

	_, err := m.Drop(host.Guest, far)
	require.ErrorIs(t, err, match.ErrFar)
	assert.Equal(t, 1, m.Snapshot().Seats[0].Charges.Bombs, "a refused bomb is kept")
	_, err = m.Drop(host.Guest, edge)
	require.NoError(t, err)
}

func TestTheBotsDropTheBombsTheyHoldOnEnemyLand(t *testing.T) {
	g := boardGround(t)
	m, random := started(t, g)
	for seat, view := range m.Snapshot().Seats {
		if view.Bot {
			m.Give(seat, match.Charges{Bombs: 1})
		}
	}

	blasts := 0
	for second := range 120 {
		for _, change := range m.Tick(start.Add(time.Minute+time.Duration(second)*time.Second), random).Changes {
			if change.Blast == nil {
				continue
			}
			blasts++
			bomber := m.Snapshot().Seats[change.Blast.Seat]
			assert.True(t, bomber.Bot)
			assert.NotEmpty(t, append(change.Blast.Cleared, strikes(change.Blast.Struck)...), "a bot drops where it hurts")
		}
	}

	assert.Positive(t, blasts)
}

func TestAKeptWarRestoresItsShieldsChargesBlanksAndTheNationsOut(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 1, rival, match.Player{Guest: "guest-3", Name: "Guest 5555"})
	germany := m.Snapshot().Nations[1]
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	for n := range 2 {
		_, err := click(m, host.Guest, germany.Capital, at.Add(time.Duration(n+1)*time.Second))
		require.NoError(t, err)
	}
	m.Give(0, match.Charges{Bombs: 1, Spreads: 2})
	paris, _ := g.Capital("fr")
	blast, err := m.Drop(host.Guest, g.Touching(paris)[0])
	require.NoError(t, err)
	require.Contains(t, blast.Struck, match.Strike{Tile: paris, Shields: 0})
	require.Equal(t, match.Playing, m.Phase())
	now := at.Add(3 * time.Second)
	kept := m.Kept(now)
	kept.Cleared = blast.Cleared

	restored, err := kept.Restore(g, now.Add(time.Hour))

	require.NoError(t, err)
	before, after := m.Snapshot(), restored.Snapshot()
	assert.Equal(t, before.Owners, after.Owners)
	assert.Equal(t, before.Shields, after.Shields)
	assert.Equal(t, before.Nations, after.Nations)
	assert.Equal(t, before.Seats, after.Seats)
	assert.Equal(t, match.Charges{Spreads: 2}, after.Seats[0].Charges)
}

func strikes(struck []match.Strike) []ground.Tile {
	tiles := make([]ground.Tile, 0, len(struck))
	for _, strike := range struck {
		tiles = append(tiles, strike.Tile)
	}
	return tiles
}
