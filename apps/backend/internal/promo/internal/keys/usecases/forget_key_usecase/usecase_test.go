package forget_key_usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/usecases/forget_key_usecase"
)

func TestAForgottenAccountsKeyGoesWithItTwiceOrNot(t *testing.T) {
	ada, bob := keys.AccountID{15: 1}, keys.AccountID{15: 2}
	store := keys.NewMemoryStore()
	store.Keep(ada, "0123456789abcdef0123456789abcdef")
	store.Keep(bob, "fedcba9876543210fedcba9876543210")
	forget := forget_key_usecase.New(store)

	require.NoError(t, forget.Execute(t.Context(), ada))
	require.NoError(t, forget.Execute(t.Context(), ada), "told again")

	_, held := store.KeyOf(ada)
	assert.False(t, held)
	_, held = store.KeyOf(bob)
	assert.True(t, held)
	_, err := store.AccountOf(t.Context(), "0123456789abcdef0123456789abcdef")
	assert.ErrorIs(t, err, keys.ErrUnknownKey)
}
