package forget_optout_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/forget_optout_usecase"
)

func TestAForgottenAccountsNoGoesWithItTwiceOrNot(t *testing.T) {
	ada, bob := optouts.AccountID{15: 1}, optouts.AccountID{15: 2}
	store := optouts.NewMemoryStore()
	require.NoError(t, store.Keep(t.Context(), ada, time.Now()))
	require.NoError(t, store.Keep(t.Context(), bob, time.Now()))
	forget := forget_optout_usecase.New(store)

	require.NoError(t, forget.Execute(t.Context(), ada))
	require.NoError(t, forget.Execute(t.Context(), ada), "told again")

	_, out := store.Out(ada)
	assert.False(t, out)
	_, out = store.Out(bob)
	assert.True(t, out)
}
