package set_emails_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada  = optouts.AccountID{15: 1}
	noon = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

func TestASignedInAccountSaysNoAndIsKeptOutFromThen(t *testing.T) {
	store := optouts.NewMemoryStore()

	require.NoError(t, set_emails_usecase.New(store, cptime.NewFixedClock(noon)).Execute(t.Context(),
		set_emails_usecase.In{Account: ada, Linked: true, On: false}))

	at, out := store.Out(ada)
	assert.True(t, out)
	assert.Equal(t, noon, at)
}

func TestAYesForgetsTheNo(t *testing.T) {
	store := optouts.NewMemoryStore()
	useCase := set_emails_usecase.New(store, cptime.NewFixedClock(noon))
	require.NoError(t, useCase.Execute(t.Context(), set_emails_usecase.In{Account: ada, Linked: true, On: false}))

	require.NoError(t, useCase.Execute(t.Context(), set_emails_usecase.In{Account: ada, Linked: true, On: true}))

	_, out := store.Out(ada)
	assert.False(t, out)
}

func TestAYesToAnAccountThatNeverSaidNoChangesNothing(t *testing.T) {
	store := optouts.NewMemoryStore()

	require.NoError(t, set_emails_usecase.New(store, cptime.NewFixedClock(noon)).Execute(t.Context(),
		set_emails_usecase.In{Account: ada, Linked: true, On: true}))

	_, out := store.Out(ada)
	assert.False(t, out)
}

func TestAGuestHasNoEmailsToTurnOff(t *testing.T) {
	store := optouts.NewMemoryStore()

	err := set_emails_usecase.New(store, cptime.NewFixedClock(noon)).Execute(t.Context(),
		set_emails_usecase.In{Account: ada, Linked: false, On: false})

	require.ErrorIs(t, err, optouts.ErrGuest)
	_, out := store.Out(ada)
	assert.False(t, out)
}
