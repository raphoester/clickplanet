package set_language_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/inmemory_language_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/usecases/set_language_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada    = players.AccountID{15: 1}
	monday = time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)
)

func TestTheLanguageIsKeptAndAnsweredAsKept(t *testing.T) {
	store := inmemory_language_store.New()
	clock := cptime.NewFixedClock(monday)
	setLanguage := set_language_usecase.New(store, clock)

	_, err := setLanguage.Execute(t.Context(), set_language_usecase.In{Account: ada, Linked: true, Tag: "fr", Picked: true})
	require.NoError(t, err)
	clock.Advance(time.Hour)
	kept, err := setLanguage.Execute(t.Context(), set_language_usecase.In{Account: ada, Linked: true, Tag: "en"})

	require.NoError(t, err)
	picked := languages.Snapshot{Tag: "fr", Picked: true, ToldAt: monday}
	assert.Equal(t, picked, kept.TakeSnapshot(), "the browser's does not replace the pick")
	assert.Equal(t, picked, store.Kept(ada))
}

func TestAGuestOrALanguageThePageDoesNotSpeakKeepsNothing(t *testing.T) {
	store := inmemory_language_store.New()
	setLanguage := set_language_usecase.New(store, cptime.NewFixedClock(monday))

	_, err := setLanguage.Execute(t.Context(), set_language_usecase.In{Account: ada, Tag: "fr", Picked: true})
	require.ErrorIs(t, err, languages.ErrGuest)
	_, err = setLanguage.Execute(t.Context(), set_language_usecase.In{Account: ada, Linked: true, Tag: "it"})
	require.ErrorIs(t, err, languages.ErrUnknownLanguage)

	assert.Equal(t, languages.Snapshot{}, store.Kept(ada))
}
