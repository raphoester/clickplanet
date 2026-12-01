package draw_key_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/usecases/draw_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestAnAccountGetsAKeyOfItsOwnOnce(t *testing.T) {
	store := keys.NewMemoryStore()
	useCase := draw_key_usecase.New(store, cptime.NewFixedClock(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)))
	ada, bob := keys.AccountID{15: 1}, keys.AccountID{15: 2}

	first, err := useCase.KeyFor(t.Context(), ada)
	require.NoError(t, err)
	again, err := useCase.KeyFor(t.Context(), ada)
	require.NoError(t, err)
	bobs, err := useCase.KeyFor(t.Context(), bob)
	require.NoError(t, err)

	_, err = keys.KeyOf(string(first))
	require.NoError(t, err, "of a key's shape")
	assert.Equal(t, first, again)
	assert.NotEqual(t, first, bobs)
	held, err := store.AccountOf(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, ada, held)
}
