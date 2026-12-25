package void_played_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/inmemory_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/void_played_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

func TestADayPlayedOnlyOnTheVoidKeepsTheStreak(t *testing.T) {
	store := inmemory_stats_store.New()
	handler := void_played_subscriber.New(record_stats_usecase.New(store, cpredis.NewRecordedEvents()))
	id, err := accounts.AccountIDOf(account)
	require.NoError(t, err)
	eve := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	require.NoError(t, store.Record(t.Context(), id, stats.TakeAt(1, 0, eve)))

	for range 2 {
		require.NoError(t, handler.Handle(t.Context(), &planetv1.VoidPlayed{AccountId: account, PlayedAt: timestamppb.New(eve.AddDate(0, 0, 1))}))
	}
	require.NoError(t, store.Record(t.Context(), id, stats.TakeAt(2, 0, eve.AddDate(0, 0, 2))))

	kept, err := store.Stats(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, uint32(3), kept.Streak().Days())
	assert.Equal(t, uint64(3), kept.DaysPlayed(), "a day told twice counts once")
	assert.Equal(t, uint64(2), kept.TilesTaken(), "the Void gives no take")
}

func TestAVoidDayWithNoAccountOrNoTimeIsRefused(t *testing.T) {
	handler := void_played_subscriber.New(record_stats_usecase.New(inmemory_stats_store.New(), cpredis.NewRecordedEvents()))

	require.ErrorIs(t, handler.Handle(t.Context(), &planetv1.VoidPlayed{PlayedAt: timestamppb.Now()}), accounts.ErrInvalidAccount)
	require.ErrorIs(t, handler.Handle(t.Context(), &planetv1.VoidPlayed{AccountId: account}), void_played_subscriber.ErrNoTime)
}
