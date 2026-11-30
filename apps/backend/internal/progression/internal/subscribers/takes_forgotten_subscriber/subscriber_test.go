package takes_forgotten_subscriber_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/inmemory_front_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/planetmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/usecases/record_front_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/front_tiles_taken_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/takes_forgotten_subscriber"
)

const ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

var at = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func forgotten(account string, position uint64) *planetv1.TakesForgotten {
	return &planetv1.TakesForgotten{
		AccountId: account, Position: position, TakenAt: timestamppb.New(at),
		Taken: &planetv1.FlagTakes{Country: "fr", From: []*planetv1.PreviousTiles{{Previous: "de", Tiles: 2}, {Previous: "", Tiles: 1}}},
	}
}

func taken(position uint64) *planetv1.TilesTaken {
	return &planetv1.TilesTaken{AccountId: ada, Country: "fr", TakenAt: timestamppb.New(at), Position: position, Tiles: []*planetv1.TakenTile{
		{TileId: 1, Index: 0, Previous: "de"}, {TileId: 2, Index: 1, Previous: "de"}, {TileId: 3, Index: 2},
	}}
}

func tilesOf(t *testing.T, store *inmemory_front_store.Store) map[fronts.Country]fronts.Tiles {
	t.Helper()

	id, err := accounts.AccountIDOf(ada)
	require.NoError(t, err)
	read, err := store.Fronts(t.Context(), []accounts.AccountID{id})
	require.NoError(t, err)
	return read[0].TakeSnapshot().Tiles
}

func TestARevertTakesItsTakesOffOnceWhetherToldBeforeOrAfterThemAndTwice(t *testing.T) {
	for name, takesFirst := range map[string]bool{"takes first": true, "revert first": false} {
		store := inmemory_front_store.New()
		takes := front_tiles_taken_subscriber.New(record_front_usecase.New(store))
		reverts := takes_forgotten_subscriber.New(record_front_usecase.New(store))
		revert := []*planetv1.TakesForgotten{forgotten(ada, 9), forgotten(ada, 9)}

		if takesFirst {
			require.NoError(t, takes.HandleBatch(t.Context(), []*planetv1.TilesTaken{taken(9), taken(11)}))
			require.NoError(t, reverts.HandleBatch(t.Context(), revert))
		} else {
			require.NoError(t, reverts.HandleBatch(t.Context(), revert))
			require.NoError(t, takes.HandleBatch(t.Context(), []*planetv1.TilesTaken{taken(11), taken(9)}))
		}
		require.NoError(t, reverts.HandleBatch(t.Context(), revert[1:]))

		assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {For: 3}, "de": {Against: 2}}, tilesOf(t, store), name)
	}
}

func TestABatchWithAnEventOfNoAccountOrNoFlagIsRefused(t *testing.T) {
	subscriber := takes_forgotten_subscriber.New(record_front_usecase.New(inmemory_front_store.New()))

	require.ErrorIs(t, subscriber.HandleBatch(t.Context(), []*planetv1.TakesForgotten{forgotten(ada, 1), forgotten("", 2)}),
		accounts.ErrInvalidAccount)
	noFlag := forgotten(ada, 3)
	noFlag.Taken = &planetv1.FlagTakes{}
	require.ErrorIs(t, subscriber.HandleBatch(t.Context(), []*planetv1.TakesForgotten{noFlag}), planetmessage.ErrNoFlag)
}
