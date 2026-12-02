package stats_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
)

const aDay = 24 * time.Hour

var roomForThree = stats.FreezeRules{Held: 3}

func holding(t *testing.T, counted stats.Stats, freezes uint32) stats.Stats {
	t.Helper()
	granted, err := counted.WithFreezesGranted(stats.FreezeGrant{ID: "operator:gift", Freezes: freezes}, roomForThree)
	require.NoError(t, err)
	return granted
}

func dayOf(after time.Duration) stats.Day { return stats.DayOf(beforeMidnight.Add(after)) }

func TestATakeAfterMissedDaysTheFreezesCoverUsesOneADayAndRunsTheStreakThroughThem(t *testing.T) {
	counted := holding(t, taken(beforeMidnight.Add(-aDay), beforeMidnight), 3).WithTake(2, 0, beforeMidnight.Add(3*aDay))

	assert.Equal(t, stats.StreakOf(5, dayOf(3*aDay)), counted.Streak())
	assert.Equal(t, uint32(5), counted.StreakBest())
	assert.Equal(t, uint32(1), counted.FreezesHeld())
	assert.Equal(t, []stats.Day{dayOf(aDay), dayOf(2 * aDay)}, counted.FrozenDays())
	assert.Equal(t, uint64(3), counted.DaysPlayed(), "a frozen day is no day played")
}

func TestAGapLongerThanTheFreezesHeldStartsTheStreakAgainAndUsesNone(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 2).WithTake(1, 0, beforeMidnight.Add(4*aDay))

	assert.Equal(t, stats.StreakOf(1, dayOf(4*aDay)), counted.Streak())
	assert.Equal(t, uint32(2), counted.FreezesHeld())
	assert.Nil(t, counted.FrozenDays())
}

func TestATakeTheNextDayUsesNoFreeze(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 1).WithTake(1, 0, beforeMidnight.Add(2*time.Second))

	assert.Equal(t, stats.StreakOf(2, dayOf(aDay)), counted.Streak())
	assert.Equal(t, uint32(1), counted.FreezesHeld())
}

func TestTheStreakAsOfADayKeepsItThroughTheMissedDaysTheFreezesCover(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 2)

	tests := []struct {
		name  string
		today stats.Day
		want  stats.Today
	}{
		{"the last day", dayOf(0), stats.Today{Streak: 1, FreezesHeld: 2}},
		{"the day after, not played yet", dayOf(aDay), stats.Today{Streak: 1, FreezesHeld: 2}},
		{"one day missed", dayOf(2 * aDay), stats.Today{Streak: 2, FreezesHeld: 1, FrozenDays: []stats.Day{dayOf(aDay)}}},
		{"two days missed", dayOf(3 * aDay), stats.Today{
			Streak: 3, FreezesHeld: 0, FrozenDays: []stats.Day{dayOf(aDay), dayOf(2 * aDay)},
		}},
		{"more days missed than freezes held", dayOf(4 * aDay), stats.Today{Streak: 0, FreezesHeld: 2}},
		{"a day before the last day", dayOf(-aDay), stats.Today{Streak: 0, FreezesHeld: 2}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, counted.AsOf(test.today))
		})
	}
}

func TestTheStreakAsOfADayNamesTheDaysFrozenOnItsRunAndNoOther(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 3).
		WithTake(1, 0, beforeMidnight.Add(2*aDay)).
		WithTake(2, 0, beforeMidnight.Add(9*aDay)).
		WithTake(3, 0, beforeMidnight.Add(11*aDay))

	assert.Equal(t, stats.Today{Streak: 3, FreezesHeld: 1, FrozenDays: []stats.Day{dayOf(10 * aDay)}}, counted.AsOf(dayOf(11*aDay)))
	assert.Equal(t, []stats.Day{dayOf(aDay), dayOf(10 * aDay)}, counted.FrozenDays())
}

func TestAnAccountThatNeverTookATileHasNoStreakWhateverItHolds(t *testing.T) {
	assert.Equal(t, stats.Today{FreezesHeld: 1}, holding(t, stats.Stats{}, 1).AsOf(dayOf(0)))
}

func TestAGrantAddsItsFreezesOnce(t *testing.T) {
	grant := stats.FreezeGrant{ID: "operator:gift", Freezes: 2}

	counted, err := taken(beforeMidnight).WithFreezesGranted(grant, roomForThree)
	require.NoError(t, err)
	_, err = counted.WithFreezesGranted(grant, roomForThree)

	assert.Equal(t, uint32(2), counted.FreezesHeld())
	assert.True(t, counted.Granted(grant.ID))
	require.ErrorIs(t, err, stats.ErrGrantedAlready)
}

func TestAGrantPastTheFreezesTheRulesLetAnAccountHoldIsRefusedWhole(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 2)

	refused, err := counted.WithFreezesGranted(stats.FreezeGrant{ID: "operator:more", Freezes: 2}, roomForThree)

	require.ErrorIs(t, err, stats.ErrFreezesFull)
	assert.Equal(t, counted, refused)
}

func TestAGrantOfNoFreezeIsRefused(t *testing.T) {
	_, err := taken(beforeMidnight).WithFreezesGranted(stats.FreezeGrant{ID: "operator:none"}, roomForThree)

	require.ErrorIs(t, err, stats.ErrNoFreezes)
}

func TestARefusedGrantUnderTheLockLeavesTheStatsAsTheyAre(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 3)

	assert.Equal(t, counted, stats.FreezesGranted(stats.FreezeGrant{ID: "operator:more", Freezes: 1}, roomForThree)(counted))
}

func TestAGrantIDIsItsSourcesThenTheCallers(t *testing.T) {
	id, err := stats.FreezeGrantIDOf(stats.FromOperator, "gift-1")
	require.NoError(t, err)
	assert.Equal(t, stats.FreezeGrantID("operator:gift-1"), id)

	_, err = stats.FreezeGrantIDOf(stats.FromOperator, "")
	require.ErrorIs(t, err, stats.ErrBadGrantID)
	_, err = stats.FreezeGrantIDOf(stats.FromOperator, string(make([]byte, 65)))
	require.ErrorIs(t, err, stats.ErrBadGrantID)
}

func TestTheRulesHoldAtMostThirtyFreezes(t *testing.T) {
	held := func(n uint32) stats.FreezeRules {
		return stats.FreezeRulesOf(&progressionv1.Rules{Streak: &progressionv1.StreakRules{FreezesHeld: &n}})
	}

	require.NoError(t, held(0).Validate())
	require.NoError(t, held(30).Validate())
	require.ErrorIs(t, held(31).Validate(), stats.ErrTooManyFreezesHeld)
}

func TestAFrozenDayIsNeverForgiven(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 1).WithTake(1, 0, beforeMidnight.Add(2*aDay))

	_, err := counted.WithForgivenDay(dayOf(aDay), []stats.Day{dayOf(0), dayOf(2 * aDay)}, dayOf(5*aDay))

	require.ErrorIs(t, err, stats.ErrDayFrozen)
}

func TestTheDaysPlayedBackfillCountsNoFrozenDay(t *testing.T) {
	counted := holding(t, taken(beforeMidnight), 1).WithTake(1, 0, beforeMidnight.Add(2*aDay))

	assert.Equal(t, uint64(2), counted.WithPlayDays([]stats.Day{dayOf(0), dayOf(2 * aDay)}).DaysPlayed())
}
