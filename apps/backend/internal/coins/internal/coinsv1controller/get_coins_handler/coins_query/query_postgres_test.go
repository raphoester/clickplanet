package coins_query_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_coins_handler/coins_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/postgres_purchase_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/postgres_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheLedgerComesNewestFirstWithWhoMadeEachEntry(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	store := postgres_wallet_store.New(db)
	account := wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	operator := wallets.AccountID(uuid.MustParse("9a1d2c3b-4e5f-4a6b-8c7d-0e1f2a3b4c5d"))
	first := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	rules := rates.Rates(map[rates.Kind]rates.Rate{"catch_boxes": {Coins: 10, Per: 1}})

	paid, entries, _, err := wallets.New(account).Paid(wallets.MissionsDone{DoneInAll: 1, Goals: map[rates.Kind]uint64{"catch_boxes": 3}}, rules, first)
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), paid, entries...))
	taken, entry, err := paid.Taken(wallets.EntryID(uuid.New()), 5, wallets.Operator{Account: operator, Client: "Claude"}, "a bug", first.Add(time.Hour))
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), taken, entry))

	coins, err := coins_query.NewPostgresQuery(db).Coins(t.Context(), account, 50)
	require.NoError(t, err)

	assert.Equal(t, uint64(25), coins.GetBalance())
	require.Len(t, coins.GetEntries(), 2)
	assert.Equal(t, int64(-5), coins.GetEntries()[0].GetCoins())
	assert.Equal(t, coinsv1.EntrySource_ENTRY_SOURCE_OPERATOR, coins.GetEntries()[0].GetSource())
	assert.Equal(t, operator.String(), coins.GetEntries()[0].GetOperatorAccountId())
	assert.Equal(t, "Claude", coins.GetEntries()[0].GetClient())
	assert.Equal(t, "a bug", coins.GetEntries()[0].GetReason())
	assert.Equal(t, coinsv1.EntrySource_ENTRY_SOURCE_MISSIONS, coins.GetEntries()[1].GetSource())
	assert.Equal(t, int64(30), coins.GetEntries()[1].GetCoins())
	assert.Empty(t, coins.GetEntries()[1].GetOperatorAccountId())
}

func TestAnAccountWithNoCoinsHasNone(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)

	coins, err := coins_query.NewPostgresQuery(db).Coins(t.Context(), wallets.AccountID(uuid.New()), 50)
	require.NoError(t, err)

	assert.Zero(t, coins.GetBalance())
	assert.Empty(t, coins.GetEntries())
}

func TestAPurchaseIsInTheLedgerAndAmongThePurchasesWithWhatItKept(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	account := wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	walletStore, purchaseStore := postgres_wallet_store.New(db), postgres_purchase_store.New(db)
	id := purchases.ID{15: 1}

	bought, paid, debit, err := purchases.Bought(id, offers.Offer{Item: "mine", Quantity: 2, Price: 100}, wallets.Snapshot{Account: account, Balance: 100}.Restore(), at)
	require.NoError(t, err)
	require.NoError(t, walletStore.Save(t.Context(), paid, debit))
	delivered, refunded, refunds, err := bought.Delivered(1, paid, at.Add(time.Second))
	require.NoError(t, err)
	require.NoError(t, walletStore.Save(t.Context(), refunded, refunds...))
	require.NoError(t, purchaseStore.Save(t.Context(), delivered))

	coins, err := coins_query.NewPostgresQuery(db).Coins(t.Context(), account, 50)
	require.NoError(t, err)

	assert.Equal(t, uint64(50), coins.GetBalance())
	require.Len(t, coins.GetEntries(), 2)
	assert.Equal(t, coinsv1.EntrySource_ENTRY_SOURCE_REFUND, coins.GetEntries()[0].GetSource())
	assert.Equal(t, coinsv1.EntrySource_ENTRY_SOURCE_PURCHASE, coins.GetEntries()[1].GetSource())
	assert.Equal(t, id.String(), coins.GetEntries()[1].GetId())
	require.Len(t, coins.GetPurchases(), 1)
	assert.True(t, proto.Equal(&coinsv1.Purchase{
		Id: id.String(), BoughtAt: timestamppb.New(at), Offer: &coinsv1.Offer{
			Item:  &coinsv1.Offer_Charges{Charges: &coinsv1.Charges{Kind: planetv1.BonusKind_BONUS_KIND_MINE, Quantity: 2}},
			Price: 100,
		},
		State: coinsv1.PurchaseState_PURCHASE_STATE_DELIVERED, Kept: 1, Refunded: 50,
	}, coins.GetPurchases()[0]), "%v", coins.GetPurchases()[0])
}
