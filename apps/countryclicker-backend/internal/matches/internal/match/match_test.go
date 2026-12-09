package match_test

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

var start = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func boardGround(t *testing.T) *ground.Ground {
	t.Helper()
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	return g
}

func defaultRules() rules.Rules {
	return rules.Rules{
		Seats:            12,
		SeatsPerNation:   3,
		Length:           10 * time.Minute,
		Countdown:        time.Minute,
		RematchCountdown: 20 * time.Second,
		ClicksPerSec:     4,
		ClickBurst:       8,
		Bots:             rules.Normal,
		CapitalShields:   10,
		NearKm:           1500,
		Size:             rules.Medium,
		KnockOut:         rules.Blank,
		Loot:             rules.TheLoot(),
	}
}

// click is a plain click of the guest's: its take.
func click(m *match.Match, guest string, tile ground.Tile, at time.Time) (match.Take, error) {
	changes, err := m.Click(guest, tile, match.Use{}, at, seeded())
	if err != nil {
		return match.Take{}, err
	}
	return *changes[0].Take, nil
}

var host = match.Player{Guest: "guest-1", Name: "Guest 4821"}

func newMatch(t *testing.T, g *ground.Ground) *match.Match {
	t.Helper()
	m, err := match.New(match.ID(uuid.New()), g, defaultRules(), host, "fr", start)
	require.NoError(t, err)
	return m
}

func started(t *testing.T, g *ground.Ground) (*match.Match, *rand.Rand) {
	t.Helper()
	m := newMatch(t, g)
	random := seeded()
	moment := m.Tick(start.Add(time.Minute), random)
	require.True(t, moment.Started)
	return m, random
}

func TestARoomWaitsForItsCountdown(t *testing.T) {
	m := newMatch(t, boardGround(t))

	moment := m.Tick(start.Add(59*time.Second), seeded())

	assert.False(t, moment.Started)
	assert.Equal(t, match.Countdown, m.Phase())
	snapshot := m.Snapshot()
	assert.Len(t, snapshot.Seats, 1)
	assert.Equal(t, 12, snapshot.Settings.Seats)
	assert.Equal(t, start.Add(time.Minute), snapshot.CountdownEnds)
}

func TestBotsFillEverySeatOnceTheCountdownEnds(t *testing.T) {
	g := boardGround(t)
	m, _ := started(t, g)

	snapshot := m.Snapshot()
	assert.Equal(t, match.Playing, snapshot.Phase)
	require.Len(t, snapshot.Seats, 12)
	require.Len(t, snapshot.Nations, 4)
	assert.Equal(t, ground.Flag("fr"), snapshot.Nations[0].Flag)
	assert.False(t, snapshot.Seats[0].Bot)
	perNation := make([]int, 4)
	for _, seat := range snapshot.Seats[1:] {
		assert.True(t, seat.Bot, "seat %d", seat.Index)
		perNation[seat.Nation]++
	}
	assert.Equal(t, []int{2, 3, 3, 3}, perNation)
	flags := make([]ground.Flag, 0, 4)
	for _, nation := range snapshot.Nations {
		assert.NotContains(t, flags, nation.Flag)
		flags = append(flags, nation.Flag)
		assert.Equal(t, match.Owner(nation.Index+1), snapshot.Owners[nation.Capital-1])
		assert.Equal(t, 1, nation.Tiles)
	}
	assert.Equal(t, start.Add(11*time.Minute), snapshot.EndsAt)
}

func TestAClickTakesATileNextToTheNationsLand(t *testing.T) {
	g := boardGround(t)
	m, _ := started(t, g)
	paris, _ := g.Capital("fr")
	next := g.Touching(paris)[0]

	take, err := click(m, host.Guest, next, start.Add(time.Minute+time.Second))

	require.NoError(t, err)
	assert.Equal(t, match.Take{Tile: next, Owner: 1, Seat: 0, Version: 1, Count: 1}, take)
}

func TestAClickFarFromTheNationsLandIsRefused(t *testing.T) {
	g := boardGround(t)
	m, _ := started(t, g)
	far, _ := g.Capital("au")

	_, err := click(m, host.Guest, far, start.Add(time.Minute+time.Second))

	require.ErrorIs(t, err, match.ErrOutOfReach)
}

func TestAClickOnTheNationsOwnTileIsRefused(t *testing.T) {
	g := boardGround(t)
	m, _ := started(t, g)
	paris, _ := g.Capital("fr")

	_, err := click(m, host.Guest, paris, start.Add(time.Minute+time.Second))

	require.ErrorIs(t, err, match.ErrHeld)
}

func TestAClickBeforeTheMatchStartsIsRefused(t *testing.T) {
	g := boardGround(t)
	m := newMatch(t, g)
	paris, _ := g.Capital("fr")

	_, err := click(m, host.Guest, g.Touching(paris)[0], start.Add(time.Second))

	require.ErrorIs(t, err, match.ErrNotPlaying)
}

func TestAClickByAGuestWithNoSeatIsRefused(t *testing.T) {
	g := boardGround(t)
	m, _ := started(t, g)
	paris, _ := g.Capital("fr")

	_, err := click(m, "someone-else", g.Touching(paris)[0], start.Add(time.Minute+time.Second))

	require.ErrorIs(t, err, match.ErrNotSeated)
}

func TestClicksPastTheCapAreRefused(t *testing.T) {
	g := boardGround(t)
	m, _ := started(t, g)
	at := start.Add(time.Minute + time.Second)

	refused := 0
	for range 20 {
		frontier := m.Snapshot()
		tile := reachable(g, frontier.Owners, 1)
		if _, err := click(m, host.Guest, tile, at); err != nil {
			require.ErrorIs(t, err, match.ErrTooFast)
			refused++
		}
	}

	assert.Equal(t, 12, refused)
}

func TestTheBotsGrowTheirLand(t *testing.T) {
	g := boardGround(t)
	m, random := started(t, g)

	takes := 0
	for second := range 10 {
		takes += len(m.Tick(start.Add(time.Minute+time.Duration(second)*time.Second), random).Changes)
	}

	assert.Greater(t, takes, 50)
	land := 0
	for _, nation := range m.Snapshot().Nations {
		land += nation.Tiles
	}
	assert.Greater(t, land, 15)
}

func TestTheNationWithTheMostTilesWins(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.Bots = rules.Easy
	m, err := match.New(match.ID(uuid.New()), g, r, host, "fr", start)
	require.NoError(t, err)
	random := seeded()
	require.True(t, m.Tick(start.Add(time.Minute), random).Started)
	at := start.Add(time.Minute)
	for range 200 {
		at = at.Add(300 * time.Millisecond)
		m.Tick(at, random)
		tile := reachable(g, m.Snapshot().Owners, 1)
		_, _ = click(m, host.Guest, tile, at)
	}

	moment := m.Tick(start.Add(11*time.Minute), random)

	require.True(t, moment.Ended)
	assert.Equal(t, match.Ended, m.Phase())
	result := m.Result()
	require.Len(t, result.Ranking, 4)
	assert.Equal(t, result.Ranking[0].Index, result.Winner)
	assert.True(t, slices.IsSortedFunc(result.Ranking, func(a, b match.NationCount) int { return b.Tiles - a.Tiles }))
}

func TestAFlagWithNoGroundOnTheBoardOpensNoRoom(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d150")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	r := defaultRules()
	r.Size = rules.Tiny

	_, err = match.New(match.ID(uuid.New()), g, r, host, "nc", start)

	require.ErrorIs(t, err, match.ErrNoGround)
}

func seeded() *rand.Rand {
	return rand.New(rand.NewPCG(1, 2)) //nolint:gosec // bots, not secrets.
}

func reachable(g *ground.Ground, owners []match.Owner, owner match.Owner) ground.Tile {
	for i, held := range owners {
		if held != owner {
			continue
		}
		for _, tile := range g.Touching(ground.Tile(i + 1)) {
			if owners[tile-1] != owner {
				return tile
			}
		}
	}
	return 0
}

func TestTheBotsNationsAreNearTheHumansCapitals(t *testing.T) {
	g := boardGround(t)
	paris, _ := g.Capital("fr")
	for seed := range uint64(20) {
		m := newMatch(t, g)

		m.Tick(start.Add(time.Minute), rand.New(rand.NewPCG(seed, seed))) //nolint:gosec // bots, not secrets.

		for _, nation := range m.Snapshot().Nations[1:] {
			assert.LessOrEqual(t, g.Apart(paris, nation.Capital), 1500.0, "seed %d: %s", seed, nation.Flag)
		}
	}
}

func TestAHumanFarFromEveryoneGetsTheNearestNations(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.NearKm = 1
	m, err := match.New(match.ID(uuid.New()), g, r, host, "nz", start)
	require.NoError(t, err)
	wellington, _ := g.Capital("nz")
	canberra, _ := g.Capital("au")

	m.Tick(start.Add(time.Minute), seeded())

	nations := m.Snapshot().Nations
	require.Len(t, nations, 4)
	for _, nation := range nations[1:] {
		assert.LessOrEqual(t, g.Apart(wellington, nation.Capital), g.Apart(wellington, canberra)+1500, "%s", nation.Flag)
	}
}

func TestNearIsWithinTheRulesOfARoomsNation(t *testing.T) {
	m := newMatch(t, boardGround(t))

	assert.True(t, m.Near("de"))
	assert.False(t, m.Near("jp"))
}
