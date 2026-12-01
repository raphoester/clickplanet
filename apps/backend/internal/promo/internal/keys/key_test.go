package keys_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
)

func TestAKeyIs32LowercaseHexCharacters(t *testing.T) {
	key, err := keys.KeyOf("0123456789abcdef0123456789abcdef")

	require.NoError(t, err)
	assert.Equal(t, keys.Key("0123456789abcdef0123456789abcdef"), key)
}

func TestAnythingElseIsNoKey(t *testing.T) {
	for _, text := range []string{
		"",
		"0123456789abcdef0123456789abcde",
		"0123456789abcdef0123456789abcdef0",
		"0123456789ABCDEF0123456789ABCDEF",
		"0123456789abcdef0123456789abcdeg",
		"0123456789abcdef 123456789abcdef",
		strings.Repeat("a", 4096),
	} {
		_, err := keys.KeyOf(text)

		assert.ErrorIs(t, err, keys.ErrInvalidKey, text)
	}
}
