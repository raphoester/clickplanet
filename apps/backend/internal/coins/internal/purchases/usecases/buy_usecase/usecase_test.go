package buy_usecase_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/buy_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/inmemory_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada     = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	request = purchases.RequestID(uuid.MustParse("5f0e6a3c-2b1d-4c7e-9a8f-1e2d3c4b5a69"))
	at      = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	bomb    = offers.Offer{Item: "bomb", Quantity: 1, Price: 50}
	mines   = offers.Offer{Item: "mine", Quantity: 2, Price: 100}
	freeze  = offers.Offer{Item: offers.StreakFreeze, Quantity: 1, Price: 100}
	upgrade = offers.Offer{Item: offers.ShieldCapacity, Quantity: 1, Price: 150}
	second  = offers.Offer{Item: offers.ShieldCapacity, Quantity: 2, Price: 300}
)

type fixture struct {
	wallets   *inmemory_wallet_store.Store
	purchases *purchases.MemoryStore
	outbox    *cpatomic.FakeOutbox
	useCase   *buy_usecase.UseCase
}

func setUp(t *testing.T, balance uint64, unlocked ...offers.Item) fixture {
	t.Helper()

	f := fixture{wallets: inmemory_wallet_store.New(), purchases: purchases.NewMemoryStore(), outbox: &cpatomic.FakeOutbox{}}
	if balance > 0 {
		require.NoError(t, f.wallets.Save(t.Context(), wallets.Snapshot{Account: ada, Balance: balance}.Restore()))
	}
	shelf := offers.NewShelf(offers.NewMemoryStore(offers.Offers{bomb, mines, freeze, upgrade, second}), offers.FixedUnlocks(unlocked))
	f.useCase = buy_usecase.New(cpatomic.FakeTransactioner{}, f.wallets, f.purchases, shelf, f.outbox,
		cptime.NewFixedClock(at))
	return f
}

func (f fixture) balance(t *testing.T) uint64 {
	t.Helper()

	wallet, err := f.wallets.Wallet(t.Context(), ada)
	require.NoError(t, err)
	return wallet.TakeSnapshot().Balance
}

func buy(f fixture, t *testing.T, wanted offers.Offer) (buy_usecase.Out, error) {
	t.Helper()

	return f.useCase.Execute(t.Context(), buy_usecase.In{Account: ada, Request: request, Wanted: wanted})
}

func TestABuyTakesThePriceKeepsThePurchaseAndTellsIt(t *testing.T) {
	f := setUp(t, 120, "mine")

	out, err := buy(f, t, mines)
	require.NoError(t, err)

	assert.Equal(t, uint64(20), out.Balance)
	assert.Equal(t, uint64(20), f.balance(t))
	id := purchases.IDOf(ada, request)
	assert.Equal(t, []purchases.Snapshot{{ID: id, Account: ada, Offer: mines, BoughtAt: at}}, f.purchases.Kept())
	require.Len(t, f.outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&coinsv1.OfferBought{
		PurchaseId: id.String(), AccountId: uuid.UUID(ada).String(), BoughtAt: timestamppb.New(at),
		Offer: &coinsv1.Offer{
			Item:  &coinsv1.Offer_Charges{Charges: &coinsv1.Charges{Kind: planetv1.BonusKind_BONUS_KIND_MINE, Quantity: 2}},
			Price: 100,
		},
	}, f.outbox.Recorded()[0]), "%v", f.outbox.Recorded()[0])
}

func TestARequestSentAgainBuysNothingMoreAndAnswersTheBalance(t *testing.T) {
	f := setUp(t, 120, "mine", "bomb")
	_, err := buy(f, t, mines)
	require.NoError(t, err)

	again, err := buy(f, t, mines)
	require.NoError(t, err)

	assert.Equal(t, uint64(20), again.Balance)
	assert.Len(t, f.outbox.Recorded(), 1)
	_, err = buy(f, t, bomb)
	require.ErrorIs(t, err, purchases.ErrAnother)
}

func TestAFreezeNeedsNoLevel(t *testing.T) {
	f := setUp(t, 120)

	_, err := buy(f, t, freeze)

	require.NoError(t, err)
	assert.Equal(t, uint64(20), f.balance(t))
}

func TestOnlyTheNextLevelCanBeBoughtAndOnlyAfterDelivery(t *testing.T) {
	f := setUp(t, 600, "shields")
	next := buy_usecase.In{Account: ada, Request: purchases.RequestID{15: 1}, Wanted: second}
	_, err := f.useCase.Execute(t.Context(), next)
	require.ErrorIs(t, err, purchases.ErrNotNextLevel, "no skipping to level two")
	for range 2 {
		result, err := buy(f, t, upgrade)
		require.NoError(t, err)
		assert.Equal(t, uint64(450), result.Balance)
	}
	duplicate := buy_usecase.In{Account: ada, Request: purchases.RequestID{15: 2}, Wanted: upgrade}
	_, err = f.useCase.Execute(t.Context(), duplicate)
	require.ErrorIs(t, err, purchases.ErrNotNextLevel, "already pending")
	_, err = f.useCase.Execute(t.Context(), next)
	require.ErrorIs(t, err, purchases.ErrNotNextLevel, "wait for level one")
	assert.Equal(t, uint64(450), f.balance(t))
	assert.Len(t, f.outbox.Recorded(), 1)

	first := f.purchases.Kept()[0]
	first.Delivered, first.Kept = true, upgrade.Quantity
	require.NoError(t, f.purchases.Save(t.Context(), first.Restore()))
	_, err = f.useCase.Execute(t.Context(), duplicate)
	require.ErrorIs(t, err, purchases.ErrNotNextLevel, "already delivered")
	_, err = f.useCase.Execute(t.Context(), next)
	require.NoError(t, err)
	assert.Equal(t, uint64(150), f.balance(t))
	require.Len(t, f.outbox.Recorded(), 2)
	bought, ok := f.outbox.Recorded()[1].(*coinsv1.OfferBought)
	require.True(t, ok)
	assert.Equal(t, uint32(2), bought.GetOffer().GetCapacity().GetLevel())
}

func TestTwoBuysNeverSpendACoinTwice(t *testing.T) {
	f := setUp(t, 150, "mine")
	_, err := buy(f, t, mines)
	require.NoError(t, err)

	_, err = f.useCase.Execute(t.Context(), buy_usecase.In{Account: ada, Request: purchases.RequestID{15: 1}, Wanted: mines})

	require.ErrorIs(t, err, wallets.ErrTooFew)
	assert.Equal(t, uint64(50), f.balance(t))
	assert.Len(t, f.purchases.Kept(), 1)
}

func TestALockedKindOrAnOfferNotOnSaleIsRefusedAndTakesNothing(t *testing.T) {
	f := setUp(t, 120, "bomb")

	_, err := buy(f, t, mines)
	require.ErrorIs(t, err, offers.ErrLocked)
	_, err = buy(f, t, offers.Offer{Item: "bomb", Quantity: 1, Price: 10})
	require.ErrorIs(t, err, offers.ErrNotOnSale)

	assert.Equal(t, uint64(120), f.balance(t))
	assert.Empty(t, f.purchases.Kept())
	assert.Empty(t, f.outbox.Recorded())
}
