package backfill_fronts_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/inmemory_front_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/usecases/backfill_fronts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/inmemory_stats_store"
)

var at = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func account(i int) accounts.AccountID {
	return accounts.AccountID{14: byte(i >> 8), 15: byte(i)}
}

func takes(flag fronts.Country, from fronts.Country, tiles uint32) fronts.Takes {
	return fronts.Takes{Flag: flag, From: map[fronts.Country]uint32{from: tiles}}
}

type fakeLedger struct {
	ledger fronts.Ledger
	asked  []map[accounts.AccountID]fronts.Bound
	// Runs once planet answered, before the use case takes the lock: a take the relay delivers meanwhile.
	meanwhile func()
}

func (f *fakeLedger) Ledger(_ context.Context, bounds map[accounts.AccountID]fronts.Bound) (fronts.Ledger, error) {
	f.asked = append(f.asked, bounds)
	if f.meanwhile != nil {
		f.meanwhile()
		f.meanwhile = nil
	}
	return f.ledger, nil
}

type fixture struct {
	stats  *inmemory_stats_store.Store
	fronts *inmemory_front_store.Store
	ledger *fakeLedger
}

func setUp(t *testing.T, players ...accounts.AccountID) fixture {
	t.Helper()

	f := fixture{
		stats:  inmemory_stats_store.New(),
		fronts: inmemory_front_store.New(),
		ledger: &fakeLedger{ledger: fronts.Ledger{End: 100, Accounts: map[accounts.AccountID]fronts.LedgerTakes{}}},
	}
	for _, player := range players {
		require.NoError(t, f.stats.Record(t.Context(), player, stats.MessageAt(at)))
	}
	return f
}

func (f fixture) run(t *testing.T, dryRun bool) backfill_fronts_usecase.Backfilled {
	t.Helper()

	backfilled, err := backfill_fronts_usecase.New(f.stats, f.fronts, f.ledger).Execute(t.Context(), dryRun)
	require.NoError(t, err)
	return backfilled
}

func (f fixture) heard(t *testing.T, player accounts.AccountID, position fronts.Position) {
	t.Helper()

	require.NoError(t, f.fronts.Record(t.Context(), player, fronts.Counting(fronts.Taken{
		Part: fronts.Part{Position: position}, At: at, Takes: takes("fr", "de", 1),
	})))
}

func (f fixture) tiles(t *testing.T, player accounts.AccountID) map[fronts.Country]fronts.Tiles {
	t.Helper()

	read, err := f.fronts.Fronts(t.Context(), []accounts.AccountID{player})
	require.NoError(t, err)
	return read[0].TakeSnapshot().Tiles
}

func TestEachAccountIsFilledBelowItsFirstTakeHeardOrToTheLedgersEndOnce(t *testing.T) {
	f := setUp(t, account(1), account(2), account(3))
	f.heard(t, account(1), 40)
	f.ledger.ledger.Accounts[account(1)] = fronts.LedgerTakes{
		Takes:     []fronts.Takes{takes("fr", "de", 5)},
		Forgotten: []fronts.Forgotten{{Position: 7, Takes: takes("fr", "de", 2)}},
	}
	f.ledger.ledger.Accounts[account(2)] = fronts.LedgerTakes{Takes: []fronts.Takes{takes("it", "fr", 3)}}

	assert.Equal(t, backfill_fronts_usecase.Backfilled{Accounts: 3, Filled: 3}, f.run(t, false))

	assert.Equal(t, []map[accounts.AccountID]fronts.Bound{{
		account(1): {Before: 40}, account(2): {End: true}, account(3): {End: true},
	}}, f.ledger.asked)
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {For: 4}, "de": {Against: 4}}, f.tiles(t, account(1)))
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"it": {For: 3}, "fr": {Against: 3}}, f.tiles(t, account(2)))
	assert.Empty(t, f.tiles(t, account(3)))

	assert.Equal(t, backfill_fronts_usecase.Backfilled{Accounts: 3}, f.run(t, false), "a second run fills nothing")
	assert.Len(t, f.ledger.asked, 1, "and reads no ledger")

	f.heard(t, account(2), 60)
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"it": {For: 3}, "fr": {Against: 3}}, f.tiles(t, account(2)),
		"a take below the ledger's end is the ledger's")
}

func TestADryRunCountsWhatItWouldFillAndReadsNothing(t *testing.T) {
	f := setUp(t, account(1), account(2))
	f.ledger.ledger.Accounts[account(1)] = fronts.LedgerTakes{Takes: []fronts.Takes{takes("fr", "de", 5)}}

	assert.Equal(t, backfill_fronts_usecase.Backfilled{Accounts: 2, Filled: 2}, f.run(t, true))

	assert.Empty(t, f.ledger.asked)
	assert.Empty(t, f.tiles(t, account(1)))
}

func TestAnAccountThatTookATileBelowItsBoundMeanwhileIsLeftForTheNextRun(t *testing.T) {
	f := setUp(t, account(1), account(2))
	f.ledger.ledger.Accounts[account(1)] = fronts.LedgerTakes{Takes: []fronts.Takes{takes("fr", "de", 5)}}
	f.ledger.meanwhile = func() { f.heard(t, account(1), 99) }

	assert.Equal(t, backfill_fronts_usecase.Backfilled{Accounts: 2, Filled: 1, Skipped: 1}, f.run(t, false))
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {For: 1}, "de": {Against: 1}}, f.tiles(t, account(1)))

	f.ledger.ledger.Accounts[account(1)] = fronts.LedgerTakes{Takes: []fronts.Takes{takes("fr", "de", 4)}}
	assert.Equal(t, backfill_fronts_usecase.Backfilled{Accounts: 2, Filled: 1}, f.run(t, false))
	assert.Equal(t, map[accounts.AccountID]fronts.Bound{account(1): {Before: 99}}, f.ledger.asked[1])
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {For: 5}, "de": {Against: 5}}, f.tiles(t, account(1)))
}
