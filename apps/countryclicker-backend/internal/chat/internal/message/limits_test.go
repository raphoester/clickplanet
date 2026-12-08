package message_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpphrases"
)

var limits = message.NewLimits(0, cpphrases.New(cpphrases.InWords))

func TestOverlongTextIsRefused(t *testing.T) {
	_, err := limits.Text(strings.Repeat("a", 281))
	require.ErrorIs(t, err, message.ErrInvalidMessage)
}

func TestLengthIsCountedInRunesNotBytes(t *testing.T) {
	_, err := limits.Text(strings.Repeat("🌍", 280))
	require.NoError(t, err)
}

func TestInvalidUTF8IsRefused(t *testing.T) {
	_, err := limits.Text(string([]byte{0xff, 0xfe, 0xfd}))
	require.ErrorIs(t, err, message.ErrInvalidMessage)
}

func TestControlCharactersAreStripped(t *testing.T) {
	text, err := limits.Text("hello\n{\"ip\":\"forged\"}\r\x00 planet")
	require.NoError(t, err)

	assert.NotContains(t, text, "\n")
	assert.NotContains(t, text, "\r")
	assert.NotContains(t, text, "\x00")
}

func TestATextWithALetterOfAHistoricScriptIsRefused(t *testing.T) {
	for _, value := range []string{"𒁜𒁝𒁞𒁟𒁠𒁡𒁢𒁣", "hello 𒁜", "𓀀", "ᚠᚢᚦ"} {
		_, err := limits.Text(value)
		require.ErrorIs(t, err, message.ErrInvalidMessage, "%q", value)
	}
}

func TestATextKeepsTheAlphabetsWrittenTodayAndEmojis(t *testing.T) {
	for _, value := range []string{"gg France 🇫🇷🔥", "Привет", "مرحبـــا", "東京タワー", "ㅋㅋㅋ", "ⵣ", "👨‍👩‍👧 ❤️ 👍🏽"} {
		text, err := limits.Text(value)
		require.NoError(t, err, "%q", value)
		assert.Equal(t, value, text)
	}
}

func TestConfiguredLimitsReplaceTheDefaults(t *testing.T) {
	_, err := message.NewLimits(5, cpphrases.New(cpphrases.InWords)).Text("hello!")
	require.ErrorIs(t, err, message.ErrInvalidMessage)
}
