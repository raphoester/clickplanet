package answer_permission_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts/inmemory_account_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/inmemory_ask_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/usecases/answer_permission_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	shownAt = time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)
	guest   = accounts.AccountID{15: 1}
	shown   = pushasks.Snapshot{
		ID: pushasks.AskID{15: 1}, Account: guest, Step: pushasks.StepShown, Device: pushasks.DeviceAndroid, At: shownAt,
	}
	yes = pushasks.Snapshot{
		ID: pushasks.AskID{15: 2}, Account: guest, Step: pushasks.StepYes, Device: pushasks.DeviceAndroid, At: shownAt,
	}
)

func answer(t *testing.T, asks *inmemory_ask_store.Store, granted bool) error {
	t.Helper()
	known := inmemory_account_store.New()
	session := accounts.GuestSession(guest, accounts.TokenOf("token-1"), accounts.Lifetime{}.WithDefaults(), shownAt)
	require.NoError(t, known.CreateGuest(t.Context(), session))
	return answer_permission_usecase.New(cpatomic.FakeTransactioner{}, known, asks, &pushasks.SequentialIDs{},
		cptime.NewFixedClock(shownAt.Add(time.Minute))).
		Execute(t.Context(), "cp_sid=token-1", granted, pushasks.DeviceAndroid)
}

func TestTheBrowsersAnswerAfterAYesIsKept(t *testing.T) {
	asks := inmemory_ask_store.New()
	asks.Seed(shown, yes)

	require.NoError(t, answer(t, asks, true))

	assert.Equal(t, []pushasks.Snapshot{shown, yes, {
		ID: pushasks.AskID{0: 0xb, 15: 1}, Account: guest, Step: pushasks.StepGranted, Device: pushasks.DeviceAndroid,
		At: shownAt.Add(time.Minute),
	}}, asks.Kept())
}

func TestTheBrowsersAnswerIsKeptOnce(t *testing.T) {
	asks := inmemory_ask_store.New()
	asks.Seed(shown, yes)
	require.NoError(t, answer(t, asks, false))

	require.ErrorIs(t, answer(t, asks, true), pushasks.ErrNoYes)
	assert.Len(t, asks.Kept(), 3)
}

func TestTheBrowsersAnswerWithNoYesIsRefused(t *testing.T) {
	asks := inmemory_ask_store.New()
	asks.Seed(shown)

	require.ErrorIs(t, answer(t, asks, true), pushasks.ErrNoYes)
	assert.Len(t, asks.Kept(), 1)
}
