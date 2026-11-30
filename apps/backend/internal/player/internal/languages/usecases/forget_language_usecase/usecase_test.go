package forget_language_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/inmemory_language_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/usecases/forget_language_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

func TestAForgottenAccountKeepsNoLanguage(t *testing.T) {
	store := inmemory_language_store.New()
	account := players.AccountID{15: 1}
	told, err := languages.Snapshot{Tag: "fr", Picked: true, ToldAt: time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)}.Restore()
	require.NoError(t, err)
	require.NoError(t, store.Change(t.Context(), account, func(kept languages.Language) languages.Language {
		return kept.Told(told)
	}))

	require.NoError(t, forget_language_usecase.New(store).Execute(t.Context(), account))

	assert.Equal(t, languages.Snapshot{}, store.Kept(account))
}
