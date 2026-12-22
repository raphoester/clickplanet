package void_struck_subscriber_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/inmemory_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/void_struck_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

func TestOnlyTheHighestVoidTotalCountsAcrossLateAndRepeatedDeliveries(t *testing.T) {
	store := inmemory_stats_store.New()
	events := cpredis.NewRecordedEvents()
	handler := void_struck_subscriber.New(record_stats_usecase.New(store, events))

	for _, inAll := range []uint64{2, 3, 3, 1} {
		require.NoError(t, handler.Handle(t.Context(), &planetv1.VoidStruck{AccountId: account, StrikesInAll: inAll}))
	}

	id, err := accounts.AccountIDOf(account)
	require.NoError(t, err)
	stats, err := store.Stats(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, uint64(3), stats.VoidStrikes(), "a repeated or delayed total cannot change the count")
	assert.Len(t, events.Published(), 4, "each one may earn a title")
}

func TestVoidStruckWithNoAccountIsRefused(t *testing.T) {
	handler := void_struck_subscriber.New(record_stats_usecase.New(inmemory_stats_store.New(), cpredis.NewRecordedEvents()))

	assert.ErrorIs(t, handler.Handle(t.Context(), &planetv1.VoidStruck{StrikesInAll: 1}), accounts.ErrInvalidAccount)
}
