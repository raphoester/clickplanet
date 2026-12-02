package buy_flag_time_usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/usecases/buy_flag_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/inmemory_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada     = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at      = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	request = purchases.RequestID(uuid.MustParse("6c1f0d2e-3b4a-4c5d-8e9f-0a1b2c3d4e5f"))
	month   = flagtime.Offer{Period: flagtime.Month, Price: 48000}
)

type fixture struct {
	wallets   *inmemory_wallet_store.Store
	purchases *flagtime.MemoryStore
	outbox    *cpatomic.FakeOutbox
	buy       *buy_flag_time_usecase.UseCase
}

func setUp(t *testing.T, coins uint64, days uint64) fixture {
	t.Helper()
	f := fixture{wallets: inmemory_wallet_store.New(), purchases: flagtime.NewMemoryStore(), outbox: &cpatomic.FakeOutbox{}}
	if coins > 0 {
		wallet, entry, err := wallets.New(ada).Granted(wallets.EntryID(uuid.New()), coins, wallets.Operator{}, "why", at)
		require.NoError(t, err)
		require.NoError(t, f.wallets.Save(t.Context(), wallet, entry))
	}
	sale, err := flagtime.SaleOf(flagtime.Seeded())
	require.NoError(t, err)
	daysPlayed := played.NewMemoryStore()
	told, _ := played.None(ada).Decided(days, at)
	require.NoError(t, daysPlayed.Save(t.Context(), told))
	f.buy = buy_flag_time_usecase.New(cpatomic.FakeTransactioner{}, f.wallets, f.purchases,
		flagtime.NewShelf(&flagtime.FixedSale{Kept: sale}, daysPlayed), f.outbox, cptime.NewFixedClock(at))
	return f
}

func in(offer flagtime.Offer) buy_flag_time_usecase.In {
	return buy_flag_time_usecase.In{Account: ada, Request: request, Wanted: offer}
}

func TestABuyTakesThePriceAndTellsThePurchaseOnce(t *testing.T) {
	f := setUp(t, 50000, 7)

	out, err := f.buy.Execute(t.Context(), in(month))
	require.NoError(t, err)
	again, err := f.buy.Execute(t.Context(), in(month))
	require.NoError(t, err)

	assert.Equal(t, uint64(2000), out.Balance)
	assert.Equal(t, uint64(2000), again.Balance, "a request sent again buys nothing more")
	require.Len(t, f.outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&coinsv1.FlagTimeBought{
		PurchaseId: flagtime.IDOf(ada, request).String(), AccountId: uuid.UUID(ada).String(),
		Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, BoughtAt: timestamppb.New(at),
	}, f.outbox.Recorded()[0]), "%v", f.outbox.Recorded()[0])
}

func TestEachRefusalTakesNothing(t *testing.T) {
	for name, c := range map[string]struct {
		coins, days uint64
		offer       flagtime.Offer
		err         error
	}{
		"too few days":     {coins: 50000, days: 6, offer: month, err: flagtime.ErrTooNew},
		"too few coins":    {coins: 45000, days: 7, offer: month, err: wallets.ErrTooFew},
		"a price changed":  {coins: 50000, days: 7, offer: flagtime.Offer{Period: flagtime.Month, Price: 45000}, err: flagtime.ErrNotOnSale},
		"no days told yet": {coins: 50000, days: 0, offer: month, err: flagtime.ErrTooNew},
	} {
		t.Run(name, func(t *testing.T) {
			f := setUp(t, c.coins, c.days)

			_, err := f.buy.Execute(t.Context(), in(c.offer))

			require.ErrorIs(t, err, c.err)
			assert.Empty(t, f.outbox.Recorded())
			assert.Empty(t, f.purchases.Kept())
		})
	}
}

func TestTheSameRequestForAnotherOfferIsRefused(t *testing.T) {
	f := setUp(t, 100000, 7)
	_, err := f.buy.Execute(t.Context(), in(month))
	require.NoError(t, err)

	_, err = f.buy.Execute(t.Context(), in(flagtime.Offer{Period: flagtime.Week, Price: 19200}))

	require.ErrorIs(t, err, flagtime.ErrAnother)
	assert.Len(t, f.outbox.Recorded(), 1)
}
