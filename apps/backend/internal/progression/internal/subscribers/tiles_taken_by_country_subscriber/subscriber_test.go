package tiles_taken_by_country_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers/tiles_taken_by_country_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
)

const (
	ada   = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	grace = "6f1c2f0e-3a8b-4c5d-9e7f-1a2b3c4d5e6f"
)

var at = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

type counted struct {
	account accounts.AccountID
	takes   []takes_by_country.Take
}

type recordingProjection struct {
	counted []counted
}

func (r *recordingProjection) Count(_ context.Context, account accounts.AccountID, takes []takes_by_country.Take) error {
	r.counted = append(r.counted, counted{account: account, takes: takes})
	return nil
}

func taken(account string, position uint64, first uint32, previous ...string) *planetv1.TilesTaken {
	tiles := make([]*planetv1.TakenTile, 0, len(previous))
	for i, owner := range previous {
		tiles = append(tiles, &planetv1.TakenTile{TileId: 40 + uint32(i), Index: first + uint32(i), Previous: owner}) //nolint:gosec // a few tiles.
	}
	return &planetv1.TilesTaken{AccountId: account, Country: "fr", TakenAt: timestamppb.New(at), Position: position, Tiles: tiles}
}

func id(t *testing.T, account string) accounts.AccountID {
	t.Helper()

	parsed, err := accounts.AccountIDOf(account)
	require.NoError(t, err)
	return parsed
}

func TestEachAccountsTakesOfABatchAreCountedInOneCall(t *testing.T) {
	projection := &recordingProjection{}

	err := tiles_taken_by_country_subscriber.New(projection).HandleBatch(t.Context(), []*planetv1.TilesTaken{
		taken(ada, 1, 0, "de"), taken(grace, 2, 0, "", "it"), taken(ada, 3, 4, "fr", "es", "es"), taken(ada, 5, 0),
	})

	require.NoError(t, err)
	assert.Equal(t, []counted{
		{account: id(t, ada), takes: []takes_by_country.Take{
			{Position: 1, At: at, Takes: takes_by_country.Takes{Flag: "fr", From: map[takes_by_country.Country]uint32{"de": 1}}},
			{Position: 3, FirstIndex: 4, At: at, Takes: takes_by_country.Takes{Flag: "fr", From: map[takes_by_country.Country]uint32{"fr": 1, "es": 2}}},
		}},
		{account: id(t, grace), takes: []takes_by_country.Take{
			{Position: 2, At: at, Takes: takes_by_country.Takes{Flag: "fr", From: map[takes_by_country.Country]uint32{takes_by_country.Nobody: 1, "it": 1}}},
		}},
	}, projection.counted)
}

func TestABatchWithAnEventWithNoAccountOrNoTimeIsRefused(t *testing.T) {
	projection := &recordingProjection{}
	subscriber := tiles_taken_by_country_subscriber.New(projection)

	require.ErrorIs(t, subscriber.HandleBatch(t.Context(), []*planetv1.TilesTaken{taken(ada, 0, 0, "de"), taken("", 1, 0, "de")}),
		accounts.ErrInvalidAccount)
	noTime := taken(ada, 2, 0, "de")
	noTime.TakenAt = nil
	require.ErrorIs(t, subscriber.HandleBatch(t.Context(), []*planetv1.TilesTaken{noTime}), takes_by_country.ErrNoTime)
	assert.Empty(t, projection.counted)
}
