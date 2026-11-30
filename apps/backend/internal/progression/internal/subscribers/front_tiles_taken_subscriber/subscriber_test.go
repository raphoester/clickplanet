package front_tiles_taken_subscriber_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/inmemory_front_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/usecases/record_front_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/front_tiles_taken_subscriber"
)

const (
	ada   = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	grace = "6f1c2f0e-3a8b-4c5d-9e7f-1a2b3c4d5e6f"
)

var at = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func takes(account string, position uint64, first uint32, previous ...string) *planetv1.TilesTaken {
	tiles := make([]*planetv1.TakenTile, 0, len(previous))
	for i, owner := range previous {
		tiles = append(tiles, &planetv1.TakenTile{TileId: 40 + uint32(i), Index: first + uint32(i), Previous: owner}) //nolint:gosec // a few tiles.
	}
	return &planetv1.TilesTaken{AccountId: account, Country: "fr", TakenAt: timestamppb.New(at), Position: position, Tiles: tiles}
}

func tilesOf(t *testing.T, store *inmemory_front_store.Store, account string) map[fronts.Country]fronts.Tiles {
	t.Helper()

	id, err := accounts.AccountIDOf(account)
	require.NoError(t, err)
	read, err := store.Fronts(t.Context(), []accounts.AccountID{id})
	require.NoError(t, err)
	return read[0].TakeSnapshot().Tiles
}

func TestEachTakeCountsForItsFlagAndAgainstTheFlagItWasTakenFrom(t *testing.T) {
	store := inmemory_front_store.New()

	err := front_tiles_taken_subscriber.New(record_front_usecase.New(store)).HandleBatch(t.Context(), []*planetv1.TilesTaken{
		takes(ada, 1, 0, "de"), takes(grace, 2, 0, "", "it"), takes(ada, 3, 0, "fr", "es"),
	})

	require.NoError(t, err)
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {For: 3}, "de": {Against: 1}, "es": {Against: 1}}, tilesOf(t, store, ada))
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {For: 2}, "it": {Against: 1}}, tilesOf(t, store, grace))
}

func TestTakesToldTwiceAndInTheOtherOrderCountOnce(t *testing.T) {
	store := inmemory_front_store.New()
	handler := front_tiles_taken_subscriber.New(record_front_usecase.New(store))
	enclosure := []*planetv1.TilesTaken{takes(ada, 9, 0, "de", "de", "de"), takes(ada, 9, 3, "it", "it"), takes(ada, 12, 0, "es")}

	require.NoError(t, handler.HandleBatch(t.Context(), enclosure))
	require.NoError(t, handler.HandleBatch(t.Context(), enclosure[1:]), "a failed batch is handled again one event at a time")
	reversed := slices.Clone(enclosure)
	slices.Reverse(reversed)
	require.NoError(t, handler.HandleBatch(t.Context(), reversed))

	other := inmemory_front_store.New()
	require.NoError(t, front_tiles_taken_subscriber.New(record_front_usecase.New(other)).HandleBatch(t.Context(), reversed))

	want := map[fronts.Country]fronts.Tiles{"fr": {For: 6}, "de": {Against: 3}, "it": {Against: 2}, "es": {Against: 1}}
	assert.Equal(t, want, tilesOf(t, store, ada))
	assert.Equal(t, want, tilesOf(t, other, ada))
}

func TestABatchWithAnEventWithNoAccountOrNoTimeIsRefused(t *testing.T) {
	subscriber := front_tiles_taken_subscriber.New(record_front_usecase.New(inmemory_front_store.New()))

	require.ErrorIs(t, subscriber.HandleBatch(t.Context(), []*planetv1.TilesTaken{takes(ada, 0, 0, "de"), takes("", 1, 0, "de")}),
		accounts.ErrInvalidAccount)
	noTime := takes(ada, 2, 0, "de")
	noTime.TakenAt = nil
	assert.Error(t, subscriber.HandleBatch(t.Context(), []*planetv1.TilesTaken{noTime}))
}
