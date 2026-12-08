package adjust_coins_usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/inmemory_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var account = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))

func setUp() (*inmemory_wallet_store.Store, *adjust_coins_usecase.UseCase) {
	store := inmemory_wallet_store.New()
	clock := cptime.NewFixedClock(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	return store, adjust_coins_usecase.New(cpatomic.FakeTransactioner{}, store, clock)
}

func in(direction adjust_coins_usecase.Direction, coins uint64, dryRun bool) adjust_coins_usecase.In {
	return adjust_coins_usecase.In{
		Account: account, Direction: direction, Coins: coins, By: wallets.Operator{Client: "Claude"}, Reason: "a bug", DryRun: dryRun,
	}
}

func TestAGrantThenATakeAreKeptInTheLedger(t *testing.T) {
	store, useCase := setUp()

	granted, err := useCase.Execute(t.Context(), in(adjust_coins_usecase.Grant, 50, false))
	require.NoError(t, err)
	taken, err := useCase.Execute(t.Context(), in(adjust_coins_usecase.Take, 20, false))
	require.NoError(t, err)

	assert.Equal(t, adjust_coins_usecase.Out{Before: 0, After: 50}, granted)
	assert.Equal(t, adjust_coins_usecase.Out{Before: 50, After: 30}, taken)
	assert.Len(t, store.Entries(), 2)
}

func TestADryRunSaysAndWritesNothing(t *testing.T) {
	store, useCase := setUp()

	out, err := useCase.Execute(t.Context(), in(adjust_coins_usecase.Grant, 50, true))
	require.NoError(t, err)

	assert.Equal(t, adjust_coins_usecase.Out{Before: 0, After: 50}, out)
	assert.Empty(t, store.Entries())
}

func TestATakeOfMoreThanHeldIsRefused(t *testing.T) {
	_, useCase := setUp()

	_, err := useCase.Execute(t.Context(), in(adjust_coins_usecase.Take, 1, true))

	require.ErrorIs(t, err, wallets.ErrTooFew)
}
