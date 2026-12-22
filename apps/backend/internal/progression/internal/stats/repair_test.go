package stats_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
)

func TestRepairBeforeAndAfterTodaysTakeGivesTheSameRun(t *testing.T) {
	first := taken(beforeMidnight.Add(-aDay), beforeMidnight)
	now := beforeMidnight.Add(2 * aDay)
	repair := stats.Repair{LostOn: stats.DayOf(now), AgreedAt: now, ExpiresAt: now.Add(time.Second)}
	expected := stats.StreakLoss{Streak: first.Streak(), On: repair.LostOn}
	assert.Empty(t, first.Repairable(repair.LostOn.Preceding()))
	assert.Equal(t, expected, first.Repairable(repair.LostOn))

	saved, ok := first.WithRepair(repair, repair.LostOn)
	require.True(t, ok)
	assert.Equal(t, stats.StreakOf(3, dayOf(aDay)), saved.Streak())
	assert.Equal(t, []stats.Day{dayOf(aDay)}, saved.ForgivenDays())
	assert.Equal(t, uint64(2), saved.TilesTaken())
	assert.Equal(t, uint64(2), saved.WithPlayDays(nil).DaysPlayed())
	assert.Empty(t, saved.Repairable(repair.LostOn))

	resumed := first.WithTake(2, 0, now)
	assert.Equal(t, expected, resumed.Repairable(repair.LostOn))
	joined, ok := resumed.WithRepair(repair, repair.LostOn)
	require.True(t, ok)
	assert.Equal(t, saved.WithTake(2, 0, now), joined)
	assert.Equal(t, uint32(4), joined.StreakBest())
	assert.Equal(t, uint64(3), joined.DaysPlayed())
	_, ok = joined.WithRepair(repair, repair.LostOn)
	assert.False(t, ok, "a different purchase cannot repair the same loss twice")
}

func TestRepairAfterCheckoutAcrossMidnightKeepsEveryRealDay(t *testing.T) {
	first := taken(beforeMidnight.Add(-aDay), beforeMidnight)
	loss := beforeMidnight.Add(2 * aDay)
	after := loss.Add(2 * time.Second)
	repair := stats.Repair{LostOn: stats.DayOf(loss), AgreedAt: after, ExpiresAt: after.Add(30 * time.Minute)}
	want := first.WithTake(2, 0, loss).WithTake(3, 0, after)
	joined, ok := want.WithRepair(repair, stats.DayOf(after))
	require.True(t, ok)
	assert.Equal(t, stats.StreakOf(5, stats.DayOf(after)), joined.Streak())
	assert.Equal(t, []stats.Day{dayOf(aDay)}, joined.ForgivenDays())
	assert.Equal(t, uint64(4), joined.DaysPlayed())

	saved, ok := first.WithRepair(repair, stats.DayOf(after))
	require.True(t, ok)
	assert.Equal(t, stats.StreakOf(4, stats.DayOf(loss)), saved.Streak())
	assert.Equal(t, []stats.Day{dayOf(aDay), stats.DayOf(loss)}, saved.ForgivenDays())
	assert.Equal(t, uint64(2), saved.WithPlayDays(nil).DaysPlayed())
	assert.Equal(t, joined, saved.WithTake(2, 0, loss).WithTake(3, 0, after), "a late ledger batch counts the real take")
}

func TestASpendBeforeMidnightDeliveredAfterwardsRepairsALiveStreak(t *testing.T) {
	first := taken(beforeMidnight.Add(-aDay), beforeMidnight)
	agreed := beforeMidnight.Add(2 * aDay)
	repair := stats.Repair{LostOn: stats.DayOf(agreed), AgreedAt: agreed, ExpiresAt: agreed.Add(time.Second)}
	delivered := agreed.Add(2 * time.Second)
	today := stats.DayOf(delivered)
	saved, ok := first.WithRepair(repair, today)
	require.True(t, ok)
	assert.Equal(t, uint32(4), saved.AsOf(today).Streak)
	assert.Equal(t, uint64(2), saved.DaysPlayed())
	assert.Equal(t, []stats.Day{dayOf(aDay), repair.LostOn}, saved.ForgivenDays())

	for _, click := range []time.Time{agreed, delivered} {
		joined, ok := first.WithTake(2, 0, click).WithRepair(repair, today)
		require.True(t, ok)
		assert.Equal(t, saved.WithTake(2, 0, click), joined)
		assert.Equal(t, uint64(3), joined.DaysPlayed())
	}
}

func TestALaterDeliveryRequiresAStillLiveRunResumedInTime(t *testing.T) {
	first := taken(beforeMidnight.Add(-aDay), beforeMidnight)
	agreed := beforeMidnight.Add(2 * aDay)
	repair := stats.Repair{LostOn: stats.DayOf(agreed), AgreedAt: agreed, ExpiresAt: agreed.Add(time.Second)}
	today := repair.LostOn.Following().Following()
	for _, stale := range []stats.Stats{first, first.WithTake(2, 0, agreed), first.WithTake(2, 0, agreed.Add(2*aDay))} {
		unchanged, ok := stale.WithRepair(repair, today)
		assert.False(t, ok)
		assert.Equal(t, stale, unchanged)
	}

	live := first.WithTake(2, 0, agreed.Add(aDay))
	saved, ok := live.WithRepair(repair, today)
	require.True(t, ok)
	assert.Equal(t, uint32(5), saved.AsOf(today).Streak)
	assert.Equal(t, uint64(3), saved.DaysPlayed())
}

func TestAnUncoveredGapKeepsAllFreezesAndTheSameLossAfterANewGrant(t *testing.T) {
	first := holding(t, taken(beforeMidnight.Add(-aDay), beforeMidnight), 1)
	loss := beforeMidnight.Add(3 * aDay)
	repair := stats.Repair{LostOn: stats.DayOf(loss), AgreedAt: loss, ExpiresAt: loss.Add(time.Second)}
	assert.Empty(t, first.Repairable(dayOf(2*aDay)), "automatic freeze")
	resumed := first.WithTake(2, 0, loss)
	more, err := resumed.WithFreezesGranted(stats.FreezeGrant{ID: "shekels:more", Freezes: 1}, roomForThree)
	require.NoError(t, err)
	assert.Equal(t, first.Repairable(repair.LostOn), more.Repairable(repair.LostOn))
	saved, ok := more.WithRepair(repair, repair.LostOn)
	require.True(t, ok)
	assert.Equal(t, uint32(2), saved.FreezesHeld())
	assert.Empty(t, saved.FrozenDays())
	assert.Equal(t, []stats.Day{dayOf(aDay), dayOf(2 * aDay)}, saved.ForgivenDays())
	assert.Equal(t, stats.StreakOf(5, repair.LostOn), saved.Streak())
	assert.Equal(t, uint64(3), saved.WithPlayDays(nil).DaysPlayed())
}

func TestRepairRefusesExpiredReplacedAndIneligibleRuns(t *testing.T) {
	first := taken(beforeMidnight.Add(-aDay), beforeMidnight)
	lost := beforeMidnight.Add(2 * aDay)
	expiry := lost.Add(time.Second)
	on := stats.DayOf(lost)
	resumed := first.WithTake(2, 0, lost)
	for _, tt := range []struct {
		name string
		run  stats.Stats
		on   stats.Day
		at   time.Time
		end  time.Time
	}{
		{"empty", stats.Stats{}, on, lost, expiry},
		{"single day", taken(beforeMidnight), on, lost, expiry},
		{"freeze covers it", holding(t, first, 1), on, lost, expiry},
		{"expired", resumed, on, expiry, expiry},
		{"before loss", first, on, lost.Add(-aDay), expiry},
		{"wrong day", first, on.Preceding(), lost, expiry},
		{"beyond extension limit", first, on, lost, expiry.Add(aDay + time.Second)},
		{"new loss", resumed.WithTake(3, 0, lost.Add(2*aDay)), on, lost, expiry},
		{"long absence", first.WithTake(2, 0, lost.Add(30*aDay)), on, lost, expiry},
	} {
		t.Run(tt.name, func(t *testing.T) {
			after, ok := tt.run.WithRepair(stats.Repair{LostOn: tt.on, AgreedAt: tt.at, ExpiresAt: tt.end}, stats.DayOf(tt.at))
			assert.False(t, ok)
			assert.Equal(t, tt.run, after)
		})
	}
}
