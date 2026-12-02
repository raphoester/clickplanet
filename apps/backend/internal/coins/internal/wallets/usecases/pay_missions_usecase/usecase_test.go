package pay_missions_usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/inmemory_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/pay_missions_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	account = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	boxes   = rates.Rates{"catch_boxes": {Coins: 10, Per: 1}}
)

func setUp(rated *rates.MemoryStore) (*inmemory_wallet_store.Store, *pay_missions_usecase.UseCase) {
	store := inmemory_wallet_store.New()
	clock := cptime.NewFixedClock(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	return store, pay_missions_usecase.New(cpatomic.FakeTransactioner{}, store, rated, clock)
}

func pay(t *testing.T, useCase *pay_missions_usecase.UseCase, doneInAll, boxesCaught uint64) {
	t.Helper()

	require.NoError(t, useCase.Execute(t.Context(), pay_missions_usecase.In{
		Account: account, Done: wallets.MissionsDone{DoneInAll: doneInAll, Goals: map[rates.Kind]uint64{"catch_boxes": boxesCaught}},
	}))
}

func balance(t *testing.T, store *inmemory_wallet_store.Store) uint64 {
	t.Helper()

	wallet, err := store.Wallet(t.Context(), account)
	require.NoError(t, err)
	return wallet.TakeSnapshot().Balance
}

func TestEachTotalPaysTheChangeSinceTheOneBefore(t *testing.T) {
	store, useCase := setUp(rates.NewMemoryStore(boxes))

	pay(t, useCase, 1, 3)
	pay(t, useCase, 1, 3)
	pay(t, useCase, 2, 8)

	assert.Equal(t, uint64(80), balance(t, store))
	assert.Len(t, store.Entries(), 2, "the total told twice wrote nothing")
}

func TestARateChangedPaysOnlyTheMissionsDoneAfterIt(t *testing.T) {
	rated := rates.NewMemoryStore(boxes)
	store, useCase := setUp(rated)
	pay(t, useCase, 1, 3)

	require.NoError(t, rated.Save(t.Context(), rates.Rates{"catch_boxes": {Coins: 20, Per: 1}}))
	pay(t, useCase, 2, 5)

	assert.Equal(t, uint64(30+40), balance(t, store))
}

func TestAnEntryTheLedgerHoldsPaysNothingAgain(t *testing.T) {
	store, useCase := setUp(rates.NewMemoryStore(boxes))
	done := wallets.MissionsDone{DoneInAll: 1, Goals: map[rates.Kind]uint64{"catch_boxes": 3}}
	_, entries, _, err := wallets.New(account).Paid(done, boxes, time.Now())
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), wallets.New(account), entries...))

	pay(t, useCase, 1, 3)

	assert.Zero(t, balance(t, store))
}
