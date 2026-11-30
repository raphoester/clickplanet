package languages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
)

var monday = time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)

func told(t *testing.T, tag languages.Tag, picked bool, at time.Time) languages.Language {
	t.Helper()

	language, err := languages.LanguageOf(true, languages.Snapshot{Tag: tag, Picked: picked, ToldAt: at})
	require.NoError(t, err)
	return language
}

func TestEveryLanguageOfThePageIsKeptAndNoOther(t *testing.T) {
	for _, tag := range languages.Tags() {
		_, err := languages.Snapshot{Tag: tag, ToldAt: monday}.Restore()
		require.NoError(t, err, tag)
	}

	for _, tag := range []languages.Tag{"", "EN", "pt", "pt-PT", "zh", "zh-Hant", "sk", "it"} {
		_, err := languages.Snapshot{Tag: tag, ToldAt: monday}.Restore()
		assert.ErrorIs(t, err, languages.ErrUnknownLanguage, tag)
	}
}

func TestAGuestKeepsNone(t *testing.T) {
	_, err := languages.LanguageOf(false, languages.Snapshot{Tag: "fr", Picked: true, ToldAt: monday})

	assert.ErrorIs(t, err, languages.ErrGuest)
}

func TestAnAccountWithNoneKeepsTheFirstItIsTold(t *testing.T) {
	assert.Equal(t, told(t, "de", false, monday), languages.Language{}.Told(told(t, "de", false, monday)))
}

func TestAPickReplacesAnyLanguage(t *testing.T) {
	pick := told(t, "fr", true, monday.Add(time.Hour))

	assert.Equal(t, pick, told(t, "en", false, monday).Told(pick))
	assert.Equal(t, pick, told(t, "de", true, monday).Told(pick))
}

func TestTheBrowsersReplacesOnlyTheBrowsers(t *testing.T) {
	browser := told(t, "pt-BR", false, monday.Add(time.Hour))

	assert.Equal(t, browser, told(t, "en", false, monday).Told(browser))
	assert.Equal(t, told(t, "fr", true, monday), told(t, "fr", true, monday).Told(browser), "a device with no pick")
}
