package deliver_purchase_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/deliver_purchase_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/inmemory_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada   = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at    = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	mines = offers.Offer{Kind: "mine", Quantity: 2, Price: 100}
	id    = purchases.ID{15: 7}
	grant = purchases.Grant{Purchase: id, Account: ada, Kind: "mine", Quantity: 2}
)

type planet struct {
	kept  uint32
	err   error
	asked int
}

func (p *planet) Grant(context.Context, purchases.Grant) (uint32, error) {
	p.asked++
	return p.kept, p.err
}

type fixture struct {
	wallets   *inmemory_wallet_store.Store
	purchases *purchases.MemoryStore
}

func setUp(t *testing.T, asked *planet) (fixture, *deliver_purchase_usecase.UseCase) {
	t.Helper()

	f := fixture{wallets: inmemory_wallet_store.New(), purchases: purchases.NewMemoryStore()}
	bought, paid, debit, err := purchases.Bought(id, mines, wallets.Snapshot{Account: ada, Balance: 100}.Restore(), at)
	require.NoError(t, err)
	require.NoError(t, f.wallets.Save(t.Context(), paid, debit))
	require.NoError(t, f.purchases.Save(t.Context(), bought))
	return f, deliver_purchase_usecase.New(cpatomic.FakeTransactioner{}, asked, f.wallets, f.purchases, cptime.NewFixedClock(at))
}

func (f fixture) balance(t *testing.T) uint64 {
	t.Helper()

	wallet, err := f.wallets.Wallet(t.Context(), ada)
	require.NoError(t, err)
	return wallet.TakeSnapshot().Balance
}

func TestAPurchaseKeptWholeIsDeliveredWithNothingBack(t *testing.T) {
	f, useCase := setUp(t, &planet{kept: 2})

	require.NoError(t, useCase.Execute(t.Context(), grant))

	assert.Zero(t, f.balance(t))
	kept := f.purchases.Kept()
	require.Len(t, kept, 1)
	assert.True(t, kept[0].Delivered)
	assert.Equal(t, uint32(2), kept[0].Kept)
}

func TestWhatAFullStackDidNotKeepIsPaidBackOnce(t *testing.T) {
	f, useCase := setUp(t, &planet{kept: 1})

	require.NoError(t, useCase.Execute(t.Context(), grant))
	require.NoError(t, useCase.Execute(t.Context(), grant), "the purchase told again")

	assert.Equal(t, uint64(50), f.balance(t))
	assert.Equal(t, uint64(50), f.purchases.Kept()[0].Refunded)
}

func TestARefusalForGoodPaysEverythingBack(t *testing.T) {
	f, useCase := setUp(t, &planet{err: purchases.ErrRefused})

	require.NoError(t, useCase.Execute(t.Context(), grant))

	assert.Equal(t, uint64(100), f.balance(t))
}

func TestNoAnswerFromPlanetDeliversNothingAndIsTriedAgain(t *testing.T) {
	f, useCase := setUp(t, &planet{err: errors.New("planet is down")})

	require.Error(t, useCase.Execute(t.Context(), grant))

	assert.Zero(t, f.balance(t))
	assert.False(t, f.purchases.Kept()[0].Delivered)
}

func TestAPurchaseForgottenWithItsAccountIsDone(t *testing.T) {
	f, useCase := setUp(t, &planet{kept: 2})
	require.NoError(t, f.purchases.Forget(t.Context(), ada))

	require.NoError(t, useCase.Execute(t.Context(), grant))
}
