package streak_repair_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_get_streak_repair_handler/streak_repair_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/postgres_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestTheLastLossIsTheSameBeforeAndAfterTheNextTake(t *testing.T) {
	ctx := t.Context()
	db := cppgtest.StartServer(t).OpenSchema(t, "progression", migrations.FS)
	store := postgres_stats_store.New(db)
	account := accounts.AccountID{15: 1}
	last := time.Date(2026, 12, 19, 23, 59, 59, 0, time.UTC)
	clock := cptime.NewFixedClock(last.AddDate(0, 0, 2))
	query := streak_repair_query.NewPostgresQuery(db, clock)
	answer, err := query.StreakRepair(ctx, account)
	require.NoError(t, err)
	assert.Empty(t, answer.GetLostOn())

	check := func(expected string) {
		t.Helper()
		current, err := store.Stats(ctx, account)
		require.NoError(t, err)
		loss := current.Repairable(stats.DayOf(clock.Now()))
		answer, err := query.StreakRepair(ctx, account)
		require.NoError(t, err)
		assert.Equal(t, expected, answer.GetLostOn())
		assert.Equal(t, loss.On.String(), answer.GetLostOn())
		assert.Equal(t, loss.Streak.Days(), answer.GetDays())
	}
	gift := func(id stats.FreezeGrantID) func(stats.Stats) stats.Stats {
		return stats.FreezesGranted(stats.FreezeGrant{ID: id, Freezes: 1}, stats.FreezeRules{Held: 2})
	}
	require.NoError(t, store.Record(ctx, account, stats.Changes(
		stats.TakeAt(0, 0, last.AddDate(0, 0, -1)), stats.TakeAt(1, 0, last), gift("first"),
	)))
	check("")
	clock.Advance(time.Second)
	check("2026-12-22")
	require.NoError(t, store.Record(ctx, account, stats.TakeAt(2, 0, clock.Now())))
	check("2026-12-22")
	require.NoError(t, store.Record(ctx, account, gift("second")))
	check("2026-12-22")
	clock.Advance(4 * 24 * time.Hour)
	check("") // A lost single day supersedes the older run.
}
