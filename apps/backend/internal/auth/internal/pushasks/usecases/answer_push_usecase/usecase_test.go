package answer_push_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts/inmemory_account_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/inmemory_ask_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/usecases/answer_push_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	shownAt = time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	guest   = accounts.AccountID{15: 1}
	shown   = pushasks.Snapshot{
		ID: pushasks.AskID{15: 1}, Account: guest, Step: pushasks.StepShown, Device: pushasks.DeviceAndroid, At: shownAt,
	}
)

func setup(t *testing.T) *inmemory_account_store.Store {
	t.Helper()
	known := inmemory_account_store.New()
	session := accounts.GuestSession(guest, accounts.TokenOf("token-1"), accounts.Lifetime{}.WithDefaults(), shownAt)
	require.NoError(t, known.CreateGuest(t.Context(), session))
	return known
}

func answer(t *testing.T, asks *inmemory_ask_store.Store, yes bool) error {
	t.Helper()
	return answer_push_usecase.New(cpatomic.FakeTransactioner{}, setup(t), asks, &pushasks.SequentialIDs{},
		cptime.NewFixedClock(shownAt.Add(time.Minute))).
		Execute(t.Context(), "cp_sid=token-1", yes, pushasks.DeviceIPhone)
}

func TestTheAnswerToTheCardShownIsKept(t *testing.T) {
	asks := inmemory_ask_store.New()
	asks.Seed(shown)

	require.NoError(t, answer(t, asks, true))

	assert.Equal(t, []pushasks.Snapshot{shown, {
		ID: pushasks.AskID{0: 0xb, 15: 1}, Account: guest, Step: pushasks.StepYes, Device: pushasks.DeviceIPhone,
		At: shownAt.Add(time.Minute),
	}}, asks.Kept())
}

func TestASecondAnswerIsRefused(t *testing.T) {
	asks := inmemory_ask_store.New()
	asks.Seed(shown)
	require.NoError(t, answer(t, asks, false))

	require.ErrorIs(t, answer(t, asks, true), pushasks.ErrNotAnswerable)
	assert.Len(t, asks.Kept(), 2)
}

func TestAnAnswerToACardNeverShownIsRefused(t *testing.T) {
	asks := inmemory_ask_store.New()

	require.ErrorIs(t, answer(t, asks, true), pushasks.ErrNotAnswerable)
	assert.Empty(t, asks.Kept())
}
