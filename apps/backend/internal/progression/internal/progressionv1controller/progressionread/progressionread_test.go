package progressionread_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/progressionread"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/postgres_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

const aDay = 24 * time.Hour

var beforeMidnight = time.Date(2026, 9, 14, 23, 59, 59, 0, time.UTC)

func TestTheStreakReadInSQLIsTheDomainsAsOfAcrossUTCMidnight(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "progression", migrations.FS)
	store := postgres_stats_store.New(db)
	ada, bob, cyd := accounts.AccountID{15: 1}, accounts.AccountID{15: 2}, accounts.AccountID{15: 3}
	gift := func(freezes uint32) func(stats.Stats) stats.Stats {
		return stats.FreezesGranted(stats.FreezeGrant{ID: "operator:gift", Freezes: freezes}, stats.FreezeRules{Held: 3})
	}
	require.NoError(t, store.Record(t.Context(), ada, stats.Changes(
		stats.TakeAt(0, 0, beforeMidnight.Add(-aDay)), stats.TakeAt(1, 0, beforeMidnight), gift(2),
	)))
	require.NoError(t, store.Record(t.Context(), bob, stats.Changes(
		stats.TakeAt(2, 0, beforeMidnight.Add(-3*aDay)), gift(3), stats.TakeAt(3, 0, beforeMidnight),
	)))
	require.NoError(t, store.Record(t.Context(), cyd, stats.MessageAt(beforeMidnight)))

	for _, account := range []accounts.AccountID{ada, bob, cyd} {
		kept, err := store.Stats(t.Context(), account)
		require.NoError(t, err)
		for _, now := range []time.Time{
			beforeMidnight, beforeMidnight.Add(2 * time.Second), beforeMidnight.Add(aDay), beforeMidnight.Add(aDay + 2*time.Second),
			beforeMidnight.Add(2 * aDay), beforeMidnight.Add(2*aDay + 2*time.Second), beforeMidnight.Add(3*aDay + 2*time.Second),
			beforeMidnight.Add(-2 * aDay),
		} {
			var (
				read   stats.Today
				frozen []string
			)
			require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `
				SELECT `+progressionread.StreakNow+`, `+progressionread.FreezesNow+`, `+progressionread.FrozenNow+`
				FROM stats WHERE stats.account_id = $1
			`, uuid.UUID(account), now.UTC().Format(time.DateOnly)).Scan(&read.Streak, &read.FreezesHeld, pq.Array(&frozen)))

			want := kept.AsOf(stats.DayOf(now))
			assert.Equal(t, want.Streak, read.Streak, "%v at %v", account, now)
			assert.Equal(t, want.FreezesHeld, read.FreezesHeld, "%v at %v", account, now)
			assert.Equal(t, daysOf(want.FrozenDays), frozen, "%v at %v", account, now)
		}
	}
}

func daysOf(days []stats.Day) []string {
	written := make([]string, 0, len(days))
	for _, day := range days {
		written = append(written, day.String())
	}
	return written
}
