package deliver_flag_time_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/usecases/deliver_flag_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/inmemory_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada    = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at     = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	month  = flagtime.Offer{Period: flagtime.Month, Price: 960}
	id     = flagtime.ID{15: 7}
	credit = flagtime.Credit{Purchase: id, Account: ada, Period: flagtime.Month}
)

type flags struct {
	err   error
	asked []flagtime.Credit
}

func (f *flags) Hold(_ context.Context, credit flagtime.Credit) error {
	f.asked = append(f.asked, credit)
	return f.err
}

func setUp(t *testing.T, asked *flags) (*inmemory_wallet_store.Store, *flagtime.MemoryStore, *deliver_flag_time_usecase.UseCase) {
	t.Helper()
	held, bought := inmemory_wallet_store.New(), flagtime.NewMemoryStore()
	purchase, paid, debit, err := flagtime.Bought(id, month, wallets.Snapshot{Account: ada, Balance: 1000}.Restore(), at)
	require.NoError(t, err)
	require.NoError(t, held.Save(t.Context(), paid, debit))
	require.NoError(t, bought.Save(t.Context(), purchase))
	return held, bought, deliver_flag_time_usecase.New(cpatomic.FakeTransactioner{}, asked, held, bought, cptime.NewFixedClock(at))
}

func balance(t *testing.T, store *inmemory_wallet_store.Store) uint64 {
	t.Helper()
	wallet, err := store.Wallet(t.Context(), ada)
	require.NoError(t, err)
	return wallet.TakeSnapshot().Balance
}

func TestTheFlagsHoldTheTimeAndThePurchaseIsDeliveredOnce(t *testing.T) {
	asked := &flags{}
	held, bought, deliver := setUp(t, asked)

	require.NoError(t, deliver.Execute(t.Context(), credit))
	require.NoError(t, deliver.Execute(t.Context(), credit), "told again")

	assert.Equal(t, []flagtime.Credit{credit, credit}, asked.asked, "asked again: the flags keep one credit per id")
	assert.Equal(t, uint64(40), balance(t, held))
	kept := bought.Kept()
	require.Len(t, kept, 1)
	assert.True(t, kept[0].Delivered)
	assert.False(t, kept[0].Refunded)
}

func TestARefusalForGoodPaysThePriceBackOnce(t *testing.T) {
	held, bought, deliver := setUp(t, &flags{err: flagtime.ErrRefused})

	require.NoError(t, deliver.Execute(t.Context(), credit))
	require.NoError(t, deliver.Execute(t.Context(), credit), "told again")

	assert.Equal(t, uint64(1000), balance(t, held))
	assert.True(t, bought.Kept()[0].Refunded)
}

func TestNoAnswerIsTriedAgain(t *testing.T) {
	held, bought, deliver := setUp(t, &flags{err: errors.New("the flags module is down")})

	require.Error(t, deliver.Execute(t.Context(), credit))

	assert.Equal(t, uint64(40), balance(t, held))
	assert.False(t, bought.Kept()[0].Delivered)
}
