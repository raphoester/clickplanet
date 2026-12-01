package bomb_landed_subscriber_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/inmemory_announcement_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_bomb_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed/inprocess_feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/subscribers/bomb_landed_subscriber"
)

var at = time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)

const dropper = "00000000-0000-7000-8000-000000000001"

type authors struct{}

func (authors) Author(context.Context, messages.AccountID) (messages.Author, error) {
	return messages.AuthorOf("le professeur"), nil
}

func subscriber(store *inmemory_announcement_storage.Storage) bomb_landed_subscriber.Subscriber {
	return bomb_landed_subscriber.New(announce_bomb_usecase.New(authors{},
		announce_usecase.New(store, inprocess_feed.New(0, slog.New(slog.DiscardHandler)))))
}

func TestABombIsAnnouncedAtTheTimeItLanded(t *testing.T) {
	store := inmemory_announcement_storage.New()

	err := subscriber(store).Handle(t.Context(), &planetv1.BombLanded{
		Country: "fr", TileId: 42, Ground: "au", LandmassId: 420, Cleared: 3, LandedAt: timestamppb.New(at), AccountId: dropper,
	})

	require.NoError(t, err)
	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, announcements.KindBomb, kept[0].Kind())
	assert.Equal(t, at, kept[0].At())
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","ground":"au","landmass":420,"tile":42,"cleared":3}`,
		string(kept[0].Payload()))
}

func TestABombInTheSeaHasNoGroundAndNoTileAndTheFishItFried(t *testing.T) {
	store := inmemory_announcement_storage.New()

	err := subscriber(store).Handle(t.Context(), &planetv1.BombLanded{
		Country: "fr", LandedAt: timestamppb.New(at), AccountId: dropper, Fish: proto.Uint64(24_000_000_000),
	})

	require.NoError(t, err)
	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","cleared":0,"fish":24000000000}`, string(kept[0].Payload()))
}

func TestAWaveIsALineOfItsOwnAfterTheBlastNamingTheGroundsItsWaterReachedMostFirst(t *testing.T) {
	store := inmemory_announcement_storage.New()

	err := subscriber(store).Handle(t.Context(), &planetv1.BombLanded{
		Country: "fr", Cleared: 40, LandedAt: timestamppb.New(at), AccountId: dropper, Fish: proto.Uint64(24_000_000_000),
		Grounds: []*planetv1.GroundHit{{Ground: "es", Tiles: 30}, {Ground: "ma", Tiles: 12}},
	})

	require.NoError(t, err)
	kept := store.Kept()
	require.Len(t, kept, 2)
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","cleared":40,"fish":24000000000}`, string(kept[0].Payload()))
	assert.Equal(t, announcements.KindTsunami, kept[1].Kind())
	assert.JSONEq(t, `{"country":"fr","grounds":["es","ma"]}`, string(kept[1].Payload()))
	assert.True(t, kept[1].At().After(kept[0].At()))
}

func TestABombToldTwiceIsAnnouncedOnce(t *testing.T) {
	store := inmemory_announcement_storage.New()
	landed := func(position uint64) *planetv1.BombLanded {
		return &planetv1.BombLanded{Country: "fr", LandedAt: timestamppb.New(at), Position: position, AccountId: dropper}
	}

	require.NoError(t, subscriber(store).Handle(t.Context(), landed(7)))
	require.NoError(t, subscriber(store).Handle(t.Context(), landed(7)))
	require.NoError(t, subscriber(store).Handle(t.Context(), landed(8)))

	assert.Len(t, store.Kept(), 2, "bombs 7 and 8 of the ledger")
}

func TestABombWithNoTimeIsRefused(t *testing.T) {
	store := inmemory_announcement_storage.New()

	require.Error(t, subscriber(store).Handle(t.Context(), &planetv1.BombLanded{Country: "fr", AccountId: dropper}))
	require.Error(t, subscriber(store).Handle(t.Context(), &planetv1.BombLanded{Country: "fr", LandedAt: timestamppb.New(at)}),
		"and with no dropper")

	kept := store.Kept()
	assert.Empty(t, kept)
}
