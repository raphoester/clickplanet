package ask_push_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts/inmemory_account_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/inmemory_ask_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/usecases/ask_push_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	made  = time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC)
	guest = accounts.AccountID{15: 1}
)

func setup(t *testing.T) (*inmemory_account_store.Store, *inmemory_ask_store.Store) {
	t.Helper()
	known := inmemory_account_store.New()
	session := accounts.GuestSession(guest, accounts.TokenOf("token-1"), accounts.Lifetime{}.WithDefaults(), made)
	require.NoError(t, known.CreateGuest(t.Context(), session))
	return known, inmemory_ask_store.New()
}

func ask(t *testing.T, known *inmemory_account_store.Store, asks *inmemory_ask_store.Store, now time.Time) bool {
	t.Helper()
	asked, err := ask_push_usecase.New(cpatomic.FakeTransactioner{}, known, asks, &pushasks.SequentialIDs{}, cptime.NewFixedClock(now)).
		Execute(t.Context(), "cp_sid=token-1", pushasks.DeviceAndroid, true)
	require.NoError(t, err)
	return asked
}

func TestAReturningAccountIsAskedAndTheCardKeptAsShown(t *testing.T) {
	known, asks := setup(t)
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)

	assert.True(t, ask(t, known, asks, now))

	assert.Equal(t, []pushasks.Snapshot{{
		ID: pushasks.AskID{0: 0xb, 15: 1}, Account: guest, Step: pushasks.StepShown, Device: pushasks.DeviceAndroid, At: now,
	}}, asks.Kept())
}

func TestAnAccountMadeTodayIsNotAsked(t *testing.T) {
	known, asks := setup(t)

	assert.False(t, ask(t, known, asks, made.Add(time.Hour)))
	assert.Empty(t, asks.Kept())
}

func TestAnAccountAskedTodayIsNotAskedAgain(t *testing.T) {
	known, asks := setup(t)
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	require.True(t, ask(t, known, asks, now))

	assert.False(t, ask(t, known, asks, now.Add(time.Hour)))
	assert.Len(t, asks.Kept(), 1)
}

func TestNoSessionIsNoAccount(t *testing.T) {
	known, asks := setup(t)

	_, err := ask_push_usecase.New(cpatomic.FakeTransactioner{}, known, asks, &pushasks.SequentialIDs{}, cptime.NewFixedClock(made)).
		Execute(t.Context(), "", pushasks.DeviceAndroid, true)

	require.ErrorIs(t, err, accounts.ErrNoAccount)
}
