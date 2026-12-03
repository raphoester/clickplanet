package bomb_landed_subscriber_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/inmemory_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/bomb_landed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

func subscriber() (bomb_landed_subscriber.Subscriber, *inmemory_stats_store.Store) {
	store := inmemory_stats_store.New()
	return bomb_landed_subscriber.New(record_stats_usecase.New(store, cpredis.NewRecordedEvents(), cpatomic.FakeTransactioner{}, &stats.ToldCoins{})), store
}

func statsOf(t *testing.T, store *inmemory_stats_store.Store) stats.StatsSnapshot {
	t.Helper()

	id, err := accounts.AccountIDOf(account)
	require.NoError(t, err)
	stats, err := store.Stats(t.Context(), id)
	require.NoError(t, err)
	return stats.TakeSnapshot()
}

func TestABombCountsOnTheStatsOfTheAccountThatDroppedIt(t *testing.T) {
	handler, store := subscriber()

	require.NoError(t, handler.Handle(t.Context(), &planetv1.BombLanded{AccountId: account, Country: "fr", TileId: 42}))

	assert.Equal(t, uint64(1), statsOf(t, store).BombsDropped)
}

func TestABombAtSeaAddsTheFishItFriedAndABombOnLandNone(t *testing.T) {
	handler, store := subscriber()
	fish := uint64(14_300_000_000)

	require.NoError(t, handler.Handle(t.Context(), &planetv1.BombLanded{AccountId: account, Country: "fr", Position: 1, Fish: &fish}))
	require.NoError(t, handler.Handle(t.Context(), &planetv1.BombLanded{AccountId: account, Country: "fr", Position: 1, Fish: &fish}))
	require.NoError(t, handler.Handle(t.Context(), &planetv1.BombLanded{AccountId: account, Country: "fr", Position: 2, TileId: 42}))

	assert.Equal(t, uint64(2), statsOf(t, store).BombsDropped)
	assert.Equal(t, fish, statsOf(t, store).FishFried, "a bomb told twice fries its fish once")
}

func TestABombNoAccountDroppedCountsForNobody(t *testing.T) {
	handler, store := subscriber()

	require.NoError(t, handler.Handle(t.Context(), &planetv1.BombLanded{Country: "fr", TileId: 42}))

	all, err := store.StatsAfter(t.Context(), accounts.AccountID{}, 10)
	require.NoError(t, err)
	assert.Empty(t, all)
}

func TestAnAccountThatIsNoAccountIsRefused(t *testing.T) {
	handler, _ := subscriber()

	assert.ErrorIs(t, handler.Handle(t.Context(), &planetv1.BombLanded{AccountId: "nope"}), accounts.ErrInvalidAccount)
}
