package announce_move_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/inmemory_announcement_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

var at = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

type recordedFeed struct{ updates []feed.Update }

func (r *recordedFeed) Publish(update feed.Update) { r.updates = append(r.updates, update) }

type authors struct{}

func (authors) Author(context.Context, messages.AccountID) (messages.Author, error) {
	return messages.AuthorOf("Raph"), nil
}

func TestAMoveIsToldInTheWorldOnceUnderThePlayersName(t *testing.T) {
	store, updates := inmemory_announcement_storage.New(), &recordedFeed{}
	announce := announce_move_usecase.New(authors{}, announce_usecase.New(store, updates))
	in := announce_move_usecase.In{Position: 42, Account: messages.AccountID{15: 1}, Country: "r-0000000001", Tiles: 1240, At: at}

	require.NoError(t, announce.Execute(t.Context(), in))
	require.NoError(t, announce.Execute(t.Context(), in))

	kept := store.Kept()
	require.Len(t, kept, 1, "a fact told twice is announced once")
	assert.Equal(t, announcements.KindMove, kept[0].Kind())
	assert.Equal(t, messages.World, kept[0].Room())
	assert.JSONEq(t, `{"name":"Raph","country":"r-0000000001","tiles":1240}`, string(kept[0].Payload()))
}
