package match_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func TestARefillFillsTheSeatsClicksAndSpendsOne(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))
	m.Give(0, match.Charges{Refills: 2, Bombs: 1})
	m.Spend(0, 25)
	version := m.Snapshot().Version

	refilling, err := m.UseRefill(host.Guest, kickOff)

	require.NoError(t, err)
	assert.Equal(t, 0, refilling.Seat)
	assert.InDelta(t, 30, refilling.Budget.Tokens, 1e-9)
	assert.Equal(t, 30, refilling.Budget.Capacity)
	assert.InDelta(t, 3, refilling.Budget.PerSecond, 1e-9, "the pace is left as it was")
	assert.Equal(t, match.Charges{Refills: 1, Bombs: 1}, refilling.Charges)
	assert.InDelta(t, 30, m.BudgetOf(host.Guest, kickOff).Tokens, 1e-9)
	assert.InDelta(t, 30, m.BudgetOf(host.Guest, kickOff.Add(time.Minute)).Tokens, 1e-9, "never past the most")
	assert.Equal(t, version, m.Snapshot().Version, "a refill changes no tile")
}

func TestARefillFillsOnlyItsOwnSeat(t *testing.T) {
	g := boardGround(t)
	m, err := match.New(match.ID(uuid.New()), g, quota(30, 3, 2), host, "fr", start)
	require.NoError(t, err)
	require.True(t, m.Tick(kickOff, seeded()).Started)
	m.Give(0, match.Charges{Refills: 1})

	_, err = m.UseRefill(host.Guest, kickOff)

	require.NoError(t, err)
	seats := m.Snapshot().Seats
	assert.InDelta(t, 30, seats[0].Clicks.Tokens, 1e-9)
	assert.InDelta(t, 1, seats[0].Clicks.PerSecond, 1e-9)
	assert.InDelta(t, 10, seats[1].Clicks.Tokens, 1e-9, "a seat of the same nation keeps what it held")
}

func TestARefillOnAFullStockIsRefusedAndSpendsNothing(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))
	m.Give(0, match.Charges{Refills: 1})

	_, err := m.UseRefill(host.Guest, kickOff)

	require.ErrorIs(t, err, match.ErrStockFull)
	assert.Equal(t, match.Charges{Refills: 1}, m.Snapshot().Seats[0].Charges)

	m.Spend(0, 3)
	_, err = m.UseRefill(host.Guest, kickOff.Add(time.Second))
	require.ErrorIs(t, err, match.ErrStockFull, "it refilled on its own")
}

func TestARefillTheSeatDoesNotHoldIsRefused(t *testing.T) {
	g := boardGround(t)
	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))
	m.Spend(0, 10)

	_, err := m.UseRefill(host.Guest, kickOff)

	require.ErrorIs(t, err, match.ErrNoRefill)
	assert.InDelta(t, 20, m.BudgetOf(host.Guest, kickOff).Tokens, 1e-9)
}

func TestARefillIsRefusedLikeAClick(t *testing.T) {
	g := boardGround(t)
	waiting, err := match.New(match.ID(uuid.New()), g, defaultRules(), host, "fr", start)
	require.NoError(t, err)
	_, err = waiting.UseRefill(host.Guest, start)
	require.ErrorIs(t, err, match.ErrNotPlaying)

	m := warOf(t, g, alone(quota(30, 3, 2), 3, 2))
	_, err = m.UseRefill("nobody", kickOff)
	require.ErrorIs(t, err, match.ErrNotSeated)
}

func TestABoxCanHoldARefillAndAFullStackKeepsNone(t *testing.T) {
	g := boardGround(t)
	r := defaultRules()
	r.Seats, r.SeatsPerNation = 2, 1
	r.Loot.Weights = rules.Weights{Refill: 1}
	m := warOf(t, g, r)
	paris, _ := g.Capital("fr")
	around := g.Touching(paris)
	m.PutBox(around[0])
	m.PutBox(around[1])

	first := lootOf(use(t, m, host.Guest, around[0], match.Use{}, played))
	second := lootOf(use(t, m, host.Guest, around[1], match.Use{}, played.Add(time.Second)))

	require.Len(t, first, 1)
	assert.Equal(t, match.Refill, first[0].Kind)
	assert.Equal(t, 1, first[0].Gained)
	require.Len(t, second, 1)
	assert.Equal(t, 0, second[0].Gained, "refill_held is 1")
	assert.Equal(t, match.Charges{Refills: 1}, m.Snapshot().Seats[0].Charges)
}

func TestAKeptMatchRestoresItsRefills(t *testing.T) {
	g := boardGround(t)
	m := war(t, g, 2, 10)
	m.Give(0, match.Charges{Refills: 1})

	restored, err := m.Kept(played).Restore(g, played.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, match.Charges{Refills: 1}, restored.Snapshot().Seats[0].Charges)
}

func refillsOf(changes []match.Change) []match.Refilling {
	var refills []match.Refilling
	for _, change := range changes {
		if change.Refill != nil {
			refills = append(refills, *change.Refill)
		}
	}
	return refills
}

func TestABotWithFewClicksRefillsToDefendItsCapital(t *testing.T) {
	for _, difficulty := range []rules.Difficulty{rules.Easy, rules.Normal, rules.Hard} {
		t.Run(string(difficulty), func(t *testing.T) {
			g := boardGround(t)
			r := alone(quota(45, 2, 2), 2, 10)
			r.Bots = difficulty
			m := warOf(t, g, r)
			random := seeded()
			capital := m.Snapshot().Nations[1].Capital
			taken := g.Touching(capital)[0]
			m.Hold(0, taken)
			m.Give(1, match.Charges{Refills: 1})
			m.Spend(1, float64(r.ClickBurst)-0.5)

			var refills []match.Refilling
			at := start.Add(time.Minute)
			for ; at.Before(start.Add(time.Minute + 3*rules.BotTurn)); at = at.Add(100 * time.Millisecond) {
				refills = append(refills, refillsOf(m.Tick(at, random).Changes)...)
			}

			require.Len(t, refills, 1)
			assert.Equal(t, 1, refills[0].Seat)
			assert.Equal(t, match.Charges{}, refills[0].Charges)
			assert.Equal(t, m.Snapshot().Nations[1].Owner(), m.Snapshot().Owners[taken-1], "and takes the tile back")
		})
	}
}

func TestABotWithFewClicksKeepsItsRefillWhileNothingPressesIt(t *testing.T) {
	for _, difficulty := range []rules.Difficulty{rules.Easy, rules.Normal, rules.Hard} {
		t.Run(string(difficulty), func(t *testing.T) {
			g := boardGround(t)
			r := alone(quota(45, 2, 2), 2, 10)
			r.Bots = difficulty
			m := warOf(t, g, r)
			random := seeded()
			m.Give(1, match.Charges{Refills: 1})
			m.Spend(1, float64(r.ClickBurst)-0.5)

			at := start.Add(time.Minute)
			for ; at.Before(start.Add(time.Minute + 8*rules.BotTurn)); at = at.Add(100 * time.Millisecond) {
				assert.Empty(t, refillsOf(m.Tick(at, random).Changes))
			}

			assert.Equal(t, 1, m.Snapshot().Seats[1].Charges.Refills)
		})
	}
}
