package match_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
)

var rival = match.Player{Guest: "guest-2", Name: "Guest 1234"}

// war is a match of one seat a nation, the host's France against nations more: it plays from a minute after start, and
// no tick plays its bots unless a test ticks it.
func war(t *testing.T, g *ground.Ground, nations, shields int, guests ...match.Player) *match.Match {
	t.Helper()
	r := defaultRules()
	r.Seats, r.SeatsPerNation, r.CapitalShields = nations, 1, shields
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
		_, err := m.Click(host.Guest, path[0], at)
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

	first, err := m.Click(host.Guest, enemy.Capital, at.Add(time.Second))
	require.NoError(t, err)
	second, err := m.Click(host.Guest, enemy.Capital, at.Add(2*time.Second))
	require.NoError(t, err)
	third, err := m.Click(host.Guest, enemy.Capital, at.Add(3*time.Second))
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

	take, err := m.Click(host.Guest, enemy.Capital, at.Add(time.Second))

	require.NoError(t, err)
	assert.True(t, take.Ended)
	assert.Equal(t, match.Ended, m.Phase())
	result := m.Result()
	assert.Equal(t, match.LastStanding, result.Reason)
	assert.Equal(t, 0, result.Winner)
	_, err = m.Click(host.Guest, g.Touching(enemy.Capital)[0], at.Add(2*time.Second))
	require.ErrorIs(t, err, match.ErrNotPlaying)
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
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	_, err := m.Click(host.Guest, germany.Capital, at.Add(time.Second))
	require.NoError(t, err)
	m.Tick(start.Add(3*time.Minute), seeded())

	_, err = m.Click(rival.Guest, g.Touching(germany.Capital)[0], start.Add(3*time.Minute))
	require.ErrorIs(t, err, match.ErrOut)
	_, err = m.Drop(rival.Guest, germany.Capital)
	require.ErrorIs(t, err, match.ErrOut)
	assert.Equal(t, 0, m.Snapshot().Seats[1].Bombs, "an out seat is granted no bomb")
	assert.Equal(t, match.Playing, m.Phase())
}

func TestEverySeatGetsABombEachTwoMinutesUpToWhatItHolds(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)

	assert.False(t, m.Tick(start.Add(2*time.Minute+59*time.Second), seeded()).Granted)
	moment := m.Tick(start.Add(3*time.Minute), seeded())

	assert.True(t, moment.Granted)
	grant := m.Granted()
	assert.Equal(t, []int{1, 1}, grant.Bombs)
	assert.Equal(t, start.Add(5*time.Minute), grant.Next)
	m.Tick(start.Add(5*time.Minute), seeded())
	assert.Equal(t, 1, m.Snapshot().Seats[0].Bombs, "a seat holds one at most")
	m.Tick(start.Add(9*time.Minute), seeded())
	_, next := m.NextBomb()
	assert.False(t, next, "the grant at 10 minutes would come at the end")
}

func TestABombBlanksEveryHeldTileInItsCircleButStrikesAShieldedOne(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 3, rival)
	paris, _ := g.Capital("fr")
	at := start.Add(time.Minute)
	for _, next := range g.Touching(paris) {
		at = at.Add(300 * time.Millisecond)
		_, err := m.Click(host.Guest, next, at)
		require.NoError(t, err)
	}
	m.Tick(start.Add(3*time.Minute), seeded())
	tilesBefore := m.Snapshot().Nations[0].Tiles

	blast, err := m.Drop(host.Guest, paris)

	require.NoError(t, err)
	assert.Equal(t, []match.Strike{{Tile: paris, Shields: 2}}, blast.Struck)
	assert.Len(t, blast.Cleared, tilesBefore-1, "every tile but the shielded capital")
	assert.Equal(t, 0, blast.Bombs)
	assert.Empty(t, blast.Out)
	snapshot := m.Snapshot()
	assert.Equal(t, 1, snapshot.Nations[0].Tiles)
	for _, tile := range blast.Cleared {
		assert.Equal(t, match.Owner(0), snapshot.Owners[tile-1])
	}
	_, err = m.Drop(host.Guest, paris)
	require.ErrorIs(t, err, match.ErrNoBomb)
}

func TestABombBeforeTheFirstGrantIsRefused(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	paris, _ := g.Capital("fr")

	_, err := m.Drop(host.Guest, paris)

	require.ErrorIs(t, err, match.ErrNoBomb)
}

func TestNoBombHeldPlaysNoBombs(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.BombsHeld = 0
	m, err := match.New(match.ID(uuid.New()), g, r, host, "fr", start)
	require.NoError(t, err)
	m.Tick(start.Add(time.Minute), seeded())
	m.Tick(start.Add(4*time.Minute), seeded())

	assert.Equal(t, 0, m.Snapshot().Seats[0].Bombs)
	_, next := m.NextBomb()
	assert.False(t, next)
}

func TestTheBotsDropTheirBombsOnEnemyLand(t *testing.T) {
	g := boardGround(t)
	m, random := started(t, g)

	blasts := 0
	for second := range 200 {
		for _, change := range m.Tick(start.Add(time.Minute+time.Duration(second)*time.Second), random).Changes {
			if change.Blast == nil {
				continue
			}
			blasts++
			bomber := m.Snapshot().Seats[change.Blast.Seat]
			assert.True(t, bomber.Bot)
			assert.NotEmpty(t, change.Blast.Cleared, "a bot drops where it clears land")
		}
	}

	assert.Equal(t, 11, blasts, "each of the 11 bots drops the bomb of the grant at 2 minutes")
}

func TestAKeptWarRestoresItsShieldsBombsBlanksAndTheNationsOut(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 3, 1, rival, match.Player{Guest: "guest-3", Name: "Guest 5555"})
	germany := m.Snapshot().Nations[1]
	at := march(t, g, m, germany.Capital, start.Add(time.Minute))
	for click := range 2 {
		_, err := m.Click(host.Guest, germany.Capital, at.Add(time.Duration(click+1)*time.Second))
		require.NoError(t, err)
	}
	require.True(t, m.Tick(start.Add(3*time.Minute), seeded()).Granted)
	paris, _ := g.Capital("fr")
	blast, err := m.Drop(host.Guest, g.Touching(paris)[0])
	require.NoError(t, err)
	require.Contains(t, blast.Struck, match.Strike{Tile: paris, Shields: 0})
	require.Equal(t, match.Playing, m.Phase())
	now := start.Add(3*time.Minute + time.Second)
	kept := m.Kept(now)
	kept.Cleared = blast.Cleared

	later := now.Add(time.Hour)
	restored, err := kept.Restore(g, later)

	require.NoError(t, err)
	before, after := m.Snapshot(), restored.Snapshot()
	assert.Equal(t, before.Owners, after.Owners)
	assert.Equal(t, before.Shields, after.Shields)
	assert.Equal(t, before.Nations, after.Nations)
	assert.Equal(t, before.Seats, after.Seats)
	assert.Equal(t, later.Add(before.NextBomb.Sub(now)), after.NextBomb, "the bombs' clock paused with the match's")
	assert.False(t, restored.Tick(later.Add(time.Minute+58*time.Second), seeded()).Granted)
	assert.True(t, restored.Tick(later.Add(time.Minute+59*time.Second), seeded()).Granted)
}
