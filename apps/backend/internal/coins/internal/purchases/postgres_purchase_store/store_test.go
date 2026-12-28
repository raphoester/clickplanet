package postgres_purchase_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers/postgres_offers_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/postgres_purchase_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/buy_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/postgres_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestThePostgresStoreKeepsTheContract(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)

	suite.Run(t, &purchases.StoreContractSuite{NewStore: func() purchases.Store {
		require.NoError(t, db.Purge(t.Context()))
		return postgres_purchase_store.New(db)
	}})
}

func TestTwoTabsCanBuyTheSameUpgradeOnlyOnce(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	ctx := t.Context()
	account := wallets.AccountID{15: 1}
	store := postgres_wallet_store.New(db)
	require.NoError(t, store.Save(ctx, wallets.Snapshot{Account: account, Balance: 900}.Restore()))
	shelf := offers.NewShelf(postgres_offers_store.New(db), offers.FixedUnlocks{"spread_clicks"})
	buy := buy_usecase.New(db, store, postgres_purchase_store.New(db), shelf, cpoutbox.New(db), cptime.NewFixedClock(time.Now()))
	upgrade := offers.Offer{Item: offers.SpreadCapacity, Quantity: 1, Price: 300}
	results := make(chan error, 2)
	for _, id := range []purchases.RequestID{{15: 1}, {15: 2}} {
		go func() {
			_, err := buy.Execute(ctx, buy_usecase.In{Account: account, Request: id, Wanted: upgrade})
			results <- err
		}()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorIs(t, second, purchases.ErrNotNextLevel)
	wallet, err := store.Wallet(ctx, account)
	require.NoError(t, err)
	require.Equal(t, uint64(600), wallet.TakeSnapshot().Balance)
}
