package balance_query_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_balance_handler/balance_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/postgres_wallet_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheBalanceIsTheWalletsWithTheRatesAndNoneForAnAccountWithNone(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)
	account := wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	granted, entry, err := wallets.New(account).Granted(wallets.EntryID(uuid.New()), 42, wallets.Operator{}, "why", time.Now())
	require.NoError(t, err)
	require.NoError(t, postgres_wallet_store.New(db).Save(t.Context(), granted, entry))
	query := balance_query.NewPostgresQuery(db)

	balance, err := query.Balance(t.Context(), account)
	require.NoError(t, err)
	none, err := query.Balance(t.Context(), wallets.AccountID(uuid.New()))
	require.NoError(t, err)

	assert.Equal(t, uint64(42), balance.GetBalance())
	assert.Zero(t, none.GetBalance())
	assert.Equal(t, missionsv1.MissionKind_MISSION_KIND_TAKE_FOR, balance.GetMissionRates()[0].GetKind())
	assert.Equal(t, uint32(10), balance.GetMissionRates()[0].GetPer())
}

func TestEveryKindOfMissionButUnspecifiedHasOneRateOnTheWire(t *testing.T) {
	read, err := rates.RatesOf(rates.Seeded())
	require.NoError(t, err)

	wire, err := balance_query.MissionRatesOf(read)
	require.NoError(t, err)

	kinds := make([]missionsv1.MissionKind, 0, len(wire))
	for _, rate := range wire {
		kinds = append(kinds, rate.GetKind())
	}
	for number := range missionsv1.MissionKind_name {
		if number != int32(missionsv1.MissionKind_MISSION_KIND_UNSPECIFIED) {
			assert.Contains(t, kinds, missionsv1.MissionKind(number))
		}
	}
	assert.Len(t, kinds, len(missionsv1.MissionKind_name)-1, "each kind once, UNSPECIFIED never")
}
