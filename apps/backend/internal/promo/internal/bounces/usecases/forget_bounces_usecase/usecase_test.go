package forget_bounces_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces/usecases/forget_bounces_usecase"
)

func TestAForgottenAccountsBouncedAddressGoesWithItTwiceOrNot(t *testing.T) {
	ada := bounces.AccountID{15: 1}
	store := bounces.NewMemoryStore()
	require.NoError(t, store.Keep(t.Context(), "ada@example.com", ada, time.Now()))
	forget := forget_bounces_usecase.New(store)

	require.NoError(t, forget.Execute(t.Context(), ada))
	require.NoError(t, forget.Execute(t.Context(), ada), "told again")

	bounced, err := store.Bounced(t.Context(), "ada@example.com")
	require.NoError(t, err)
	assert.False(t, bounced)
}
