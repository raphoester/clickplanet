package backfill_takes_by_country_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/inmemory_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var at = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func account(i int) accounts.AccountID {
	return accounts.AccountID{14: byte(i >> 8), 15: byte(i)}
}

func takes(flag takes_by_country.Country, from takes_by_country.Country, tiles uint32) takes_by_country.Takes {
	return takes_by_country.Takes{Flag: flag, From: map[takes_by_country.Country]uint32{from: tiles}}
}

type fakeLedger struct {
	ledger    takes_by_country.Ledger
	asked     []map[accounts.AccountID]takes_by_country.Bound
	meanwhile func()
}

func (f *fakeLedger) Ledger(_ context.Context, bounds map[accounts.AccountID]takes_by_country.Bound) (takes_by_country.Ledger, error) {
	f.asked = append(f.asked, bounds)
	if f.meanwhile != nil {
		f.meanwhile()
		f.meanwhile = nil
	}
	return f.ledger, nil
}

type fixture struct {
	db         *cppg.Postgres
	stats      *inmemory_stats_store.Store
	projection *takes_by_country.PostgresProjection
	ledger     *fakeLedger
}

func setUp(t *testing.T, players ...accounts.AccountID) fixture {
	t.Helper()

	db := cppgtest.StartServer(t).OpenSchema(t, "progression", migrations.FS)
	f := fixture{
		db:         db,
		stats:      inmemory_stats_store.New(),
		projection: takes_by_country.NewPostgresProjection(db),
		ledger: &fakeLedger{ledger: takes_by_country.Ledger{
			End: 100, Accounts: map[accounts.AccountID]takes_by_country.LedgerTakes{},
		}},
	}
	for _, player := range players {
		require.NoError(t, f.stats.Record(t.Context(), player, stats.MessageAt(at)))
	}
	return f
}

func (f fixture) run(t *testing.T, dryRun bool) backfill_takes_by_country_usecase.Backfilled {
	t.Helper()

	backfilled, err := backfill_takes_by_country_usecase.New(f.stats, f.projection, f.ledger).Execute(t.Context(), dryRun)
	require.NoError(t, err)
	return backfilled
}

func (f fixture) heard(t *testing.T, player accounts.AccountID, position takes_by_country.Position) {
	t.Helper()

	require.NoError(t, f.projection.Count(t.Context(), player, []takes_by_country.Take{
		{Position: position, At: at, Takes: takes("fr", "de", 1)},
	}))
}

func (f fixture) taken(t *testing.T, player accounts.AccountID) map[string][2]int64 {
	t.Helper()

	rows, err := f.db.On(t.Context()).QueryContext(t.Context(), `
		SELECT country, taken_for, taken_against FROM takes_by_country WHERE account_id = $1
	`, uuid.UUID(player))
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()

	read := map[string][2]int64{}
	for rows.Next() {
		var (
			country string
			kept    [2]int64
		)
		require.NoError(t, rows.Scan(&country, &kept[0], &kept[1]))
		read[country] = kept
	}
	require.NoError(t, rows.Err())
	return read
}

func TestEachAccountIsFilledBelowItsFirstTakeHeardOrToTheLedgersEndOnce(t *testing.T) {
	f := setUp(t, account(1), account(2), account(3))
	f.heard(t, account(1), 40)
	f.ledger.ledger.Accounts[account(1)] = takes_by_country.LedgerTakes{
		Takes:     []takes_by_country.Takes{takes("fr", "de", 5)},
		Forgotten: []takes_by_country.Forgotten{{Position: 7, Takes: takes("fr", "de", 2)}},
	}
	f.ledger.ledger.Accounts[account(2)] = takes_by_country.LedgerTakes{Takes: []takes_by_country.Takes{takes("it", "fr", 3)}}

	assert.Equal(t, backfill_takes_by_country_usecase.Backfilled{Accounts: 3, Filled: 3}, f.run(t, false))

	assert.Equal(t, []map[accounts.AccountID]takes_by_country.Bound{{
		account(1): {Before: 40}, account(2): {End: true}, account(3): {End: true},
	}}, f.ledger.asked)
	assert.Equal(t, map[string][2]int64{"fr": {4, 0}, "de": {0, 4}}, f.taken(t, account(1)))
	assert.Equal(t, map[string][2]int64{"it": {3, 0}, "fr": {0, 3}}, f.taken(t, account(2)))
	assert.Empty(t, f.taken(t, account(3)))

	assert.Equal(t, backfill_takes_by_country_usecase.Backfilled{Accounts: 3}, f.run(t, false), "a second run fills nothing")
	assert.Len(t, f.ledger.asked, 1, "and reads no ledger")
}

func TestADryRunCountsWhatItWouldFillAndReadsNothing(t *testing.T) {
	f := setUp(t, account(1), account(2))
	f.ledger.ledger.Accounts[account(1)] = takes_by_country.LedgerTakes{Takes: []takes_by_country.Takes{takes("fr", "de", 5)}}

	assert.Equal(t, backfill_takes_by_country_usecase.Backfilled{Accounts: 2, Filled: 2}, f.run(t, true))

	assert.Empty(t, f.ledger.asked)
	assert.Empty(t, f.taken(t, account(1)))
}

func TestAnAccountThatTookATileBelowItsBoundMeanwhileIsLeftForTheNextRun(t *testing.T) {
	f := setUp(t, account(1), account(2))
	f.ledger.ledger.Accounts[account(1)] = takes_by_country.LedgerTakes{Takes: []takes_by_country.Takes{takes("fr", "de", 5)}}
	f.ledger.meanwhile = func() { f.heard(t, account(1), 99) }

	assert.Equal(t, backfill_takes_by_country_usecase.Backfilled{Accounts: 2, Filled: 1, Skipped: 1}, f.run(t, false))
	assert.Equal(t, map[string][2]int64{"fr": {1, 0}, "de": {0, 1}}, f.taken(t, account(1)))

	f.ledger.ledger.Accounts[account(1)] = takes_by_country.LedgerTakes{Takes: []takes_by_country.Takes{takes("fr", "de", 4)}}
	assert.Equal(t, backfill_takes_by_country_usecase.Backfilled{Accounts: 2, Filled: 1}, f.run(t, false))
	assert.Equal(t, map[accounts.AccountID]takes_by_country.Bound{account(1): {Before: 99}}, f.ledger.asked[1])
	assert.Equal(t, map[string][2]int64{"fr": {5, 0}, "de": {0, 5}}, f.taken(t, account(1)))
}
