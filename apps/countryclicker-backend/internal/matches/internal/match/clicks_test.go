package match_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

var kickOff = start.Add(time.Minute)

func quota(burst int, perSecond, enemyCost float64) rules.Rules {
	r := defaultRules()
	r.ClickBurst, r.ClicksPerSec, r.EnemyClickCost = burst, perSecond, enemyCost
	return r
}

func alone(r rules.Rules, nations, shields int) rules.Rules {
	r.Seats, r.SeatsPerNation, r.CapitalShields = nations, 1, shields
	return r
}

func TestANationOpensWithOneStockSplitBetweenItsSeats(t *testing.T) {
	g := boardGround(t)
	m, err := match.New(match.ID(uuid.New()), g, quota(30, 3, 2), host, "fr", start)
	require.NoError(t, err)
	require.True(t, m.Tick(kickOff, seeded()).Started)

	budget := m.BudgetOf(host.Guest, kickOff)

	assert.InDelta(t, 10, budget.Tokens, 1e-9)
	assert.Equal(t, 30, budget.Capacity)
	assert.InDelta(t, 1, budget.PerSecond, 1e-9, "three seats share the nation's 3 a second")
	for _, seat := range m.Snapshot().Seats {
		assert.InDelta(t, 10, seat.Clicks.Tokens, 1e-9, "seat %d", seat.Index)
		assert.InDelta(t, 1, seat.Clicks.PerSecond, 1e-9, "seat %d", seat.Index)
	}
}

func TestASeatAloneInItsNationHasTheNationsWholeRefill(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))

	budget := m.BudgetOf(host.Guest, kickOff)

	assert.InDelta(t, 30, budget.Tokens, 1e-9)
	assert.InDelta(t, 3, budget.PerSecond, 1e-9)
}

func TestAStockRefillsToItsMostAndNoMore(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))
	paris, _ := g.Capital("fr")
	_, err := click(m, host.Guest, g.Touching(paris)[0], kickOff)
	require.NoError(t, err)
	_, err = click(m, host.Guest, g.Touching(paris)[1], kickOff)
	require.NoError(t, err)

	assert.InDelta(t, 28, m.BudgetOf(host.Guest, kickOff).Tokens, 1e-9)
	assert.InDelta(t, 29.5, m.BudgetOf(host.Guest, kickOff.Add(500*time.Millisecond)).Tokens, 1e-9)
	assert.InDelta(t, 30, m.BudgetOf(host.Guest, kickOff.Add(time.Minute)).Tokens, 1e-9)
}

func TestAClickOnLandOfNoFlagSpendsOneClick(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))
	paris, _ := g.Capital("fr")

	take, err := click(m, host.Guest, g.Touching(paris)[0], kickOff)

	require.NoError(t, err)
	assert.InDelta(t, 1, take.Cost, 1e-9)
	assert.InDelta(t, 29, m.BudgetOf(host.Guest, kickOff).Tokens, 1e-9)
}

func TestAClickOnEnemyLandSpendsTheEnemyCostAStrikeToo(t *testing.T) {
	g := boardGround(t)
	r := alone(quota(1000, 100, 2.5), 3, 2)
	m := warOf(t, g, r)
	enemy := m.Snapshot().Nations[1]
	at := march(t, g, m, enemy.Capital, kickOff).Add(time.Minute)
	before := m.BudgetOf(host.Guest, at).Tokens

	strike, err := click(m, host.Guest, enemy.Capital, at)
	require.NoError(t, err)

	require.True(t, strike.Struck)
	assert.InDelta(t, 2.5, strike.Cost, 1e-9)
	assert.InDelta(t, before-2.5, m.BudgetOf(host.Guest, at).Tokens, 1e-9)
}

func TestAClickWithNoStockLeftIsRefusedAndSpendsNothing(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(2, 1, 2), 3, 2))
	paris, _ := g.Capital("fr")
	around := g.Touching(paris)
	for _, tile := range around[:2] {
		_, err := click(m, host.Guest, tile, kickOff)
		require.NoError(t, err)
	}

	_, err := click(m, host.Guest, around[2], kickOff.Add(500*time.Millisecond))

	require.ErrorIs(t, err, match.ErrThrottled)
	assert.Equal(t, match.Owner(0), m.Snapshot().Owners[around[2]-1])
	assert.InDelta(t, 0.5, m.BudgetOf(host.Guest, kickOff.Add(500*time.Millisecond)).Tokens, 1e-9)

	take, err := click(m, host.Guest, around[2], kickOff.Add(time.Second))
	require.NoError(t, err)
	assert.Equal(t, match.Owner(1), take.Owner)
}

func TestAClickOnEnemyLandWaitsForItsWholeCost(t *testing.T) {
	g := boardGround(t)
	r := alone(quota(1000, 100, 2), 3, 2)
	m := warOf(t, g, r)
	enemy := m.Snapshot().Nations[1]
	at := march(t, g, m, enemy.Capital, kickOff)
	held := m.BudgetOf(host.Guest, at).Tokens
	spent := 0.0
	for held-spent >= 2 {
		_, err := click(m, host.Guest, spare(g, m), at)
		require.NoError(t, err)
		spent++
	}
	require.GreaterOrEqual(t, held-spent, 1.0)

	_, err := click(m, host.Guest, enemy.Capital, at)

	require.ErrorIs(t, err, match.ErrThrottled)
	assert.Equal(t, 2, shieldsOn(m, enemy.Capital))
}

func TestARefusedClickSpendsNothing(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))
	far, _ := g.Capital("au")
	paris, _ := g.Capital("fr")

	_, errFar := click(m, host.Guest, far, kickOff)
	_, errOwn := click(m, host.Guest, paris, kickOff)

	require.Error(t, errFar)
	require.Error(t, errOwn)
	assert.InDelta(t, 30, m.BudgetOf(host.Guest, kickOff).Tokens, 1e-9)
}

func TestNoBudgetBeforeTheMatchPlaysOrForAGuestWithNoSeat(t *testing.T) {
	g := boardGround(t)
	m := newMatch(t, g)

	assert.Equal(t, match.Budget{}, m.BudgetOf(host.Guest, start))
	require.True(t, m.Tick(kickOff, seeded()).Started)
	assert.Equal(t, match.Budget{}, m.BudgetOf("nobody", kickOff))
}

func TestAKeptMatchRestoresTheClicksEverySeatHeld(t *testing.T) {
	g := boardGround(t)
	m, err := match.New(match.ID(uuid.New()), g, quota(30, 3, 2), host, "fr", start)
	require.NoError(t, err)
	random := seeded()
	require.True(t, m.Tick(kickOff, random).Started)
	paris, _ := g.Capital("fr")
	_, err = click(m, host.Guest, g.Touching(paris)[0], kickOff)
	require.NoError(t, err)
	at := kickOff.Add(2 * time.Second)
	m.Tick(at, random)
	before := m.Snapshot().Seats
	kept := m.Kept(at)

	later := at.Add(3 * time.Hour)
	restored, err := kept.Restore(g, later)

	require.NoError(t, err)
	assert.InDelta(t, 11, kept.Players[0].Clicks, 1e-9)
	after := restored.Snapshot().Seats
	require.Len(t, after, len(before))
	for i := range before {
		assert.InDelta(t, before[i].Clicks.Tokens, after[i].Clicks.Tokens, 1e-9, "seat %d", i)
		assert.InDelta(t, before[i].Clicks.PerSecond, after[i].Clicks.PerSecond, 1e-9, "seat %d", i)
	}
	assert.InDelta(t, 12, restored.BudgetOf(host.Guest, later.Add(time.Second)).Tokens, 1e-9)
}

func TestTheBotsTakeNoMoreThanTheirClicksPay(t *testing.T) {
	g := boardGround(t)
	r := quota(6, 0.3, 2)
	r.Loot.BoxesMax = 0
	m, err := match.New(match.ID(uuid.New()), g, r, host, "fr", start)
	require.NoError(t, err)
	random := seeded()
	require.True(t, m.Tick(kickOff, random).Started)

	at := kickOff
	for range 400 {
		at = at.Add(50 * time.Millisecond)
		m.Tick(at, random)
	}

	for _, nation := range m.Snapshot().Nations[1:] {
		assert.LessOrEqual(t, nation.Tiles, 1+6+6, "nation %d: 6 clicks held, 6 back in 20 s", nation.Index)
		assert.Greater(t, nation.Tiles, 1, "nation %d", nation.Index)
	}
}

func spare(g *ground.Ground, m *match.Match) ground.Tile {
	owners := m.Snapshot().Owners
	for i, owner := range owners {
		if owner != 1 {
			continue
		}
		for _, next := range g.Touching(ground.Tile(i + 1)) {
			if owners[next-1] == 0 {
				return next
			}
		}
	}
	return 0
}
