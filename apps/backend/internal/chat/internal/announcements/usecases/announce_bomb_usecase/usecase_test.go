package announce_bomb_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/inmemory_announcement_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_bomb_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/feed"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

var (
	at        = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	professor = messages.AccountID{15: 1}
)

type recordedFeed struct{ updates []feed.Update }

func (r *recordedFeed) Publish(update feed.Update) { r.updates = append(r.updates, update) }

type fakeAuthors struct{ err error }

func (f fakeAuthors) Author(context.Context, messages.AccountID) (messages.Author, error) {
	if f.err != nil {
		return messages.Author{}, f.err
	}
	return messages.AuthorOf("le professeur"), nil
}

func TestABombAtSeaIsToldInTheWorldWithItsDroppersNameAndTheFishItFriedThenItsWave(t *testing.T) {
	store, updates := inmemory_announcement_storage.New(), &recordedFeed{}

	err := announce_bomb_usecase.New(fakeAuthors{}, announce_usecase.New(store, updates)).Execute(t.Context(),
		announce_bomb_usecase.In{
			Position: 7, Account: professor, Country: "fr", Cleared: 40, Grounds: []string{"es", "ma"}, Fish: 412_000_000_000,
			At: at,
		})

	require.NoError(t, err)
	kept := store.Kept()
	require.Len(t, kept, 2)
	assert.Equal(t, announcements.KindBomb, kept[0].Kind())
	assert.Equal(t, messages.World, kept[0].Room())
	assert.Equal(t, at, kept[0].At())
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","cleared":40,"fish":412000000000}`, string(kept[0].Payload()))
	assert.Equal(t, announcements.KindTsunami, kept[1].Kind())
	assert.JSONEq(t, `{"country":"fr","grounds":["es","ma"]}`, string(kept[1].Payload()))
	require.Len(t, updates.updates, 2, "every open chat sees them at once, the blast first")
}

func TestABombNobodyCanNameIsNotTold(t *testing.T) {
	store := inmemory_announcement_storage.New()

	err := announce_bomb_usecase.New(fakeAuthors{err: errors.New("player down")}, announce_usecase.New(store, &recordedFeed{})).
		Execute(t.Context(), announce_bomb_usecase.In{Position: 7, Account: professor, Country: "fr", At: at})

	require.Error(t, err, "the bus tries it again")
	assert.Empty(t, store.Kept())
}
