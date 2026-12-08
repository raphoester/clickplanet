package wallets_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var (
	account = wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at      = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
)

var today = rates.Rates{
	"take_for": {Coins: 1, Per: 10}, "take_in": {Coins: 0, Per: 1}, "catch_boxes": {Coins: 10, Per: 1},
	"take_from": {Coins: 3, Per: 2},
}

func done(doneInAll uint64, goals map[rates.Kind]uint64) wallets.MissionsDone {
	return wallets.MissionsDone{DoneInAll: doneInAll, Goals: goals}
}

func TestTheFirstTotalsHeardPayEveryMissionDoneBefore(t *testing.T) {
	paid, entries, changed, err := wallets.New(account).Paid(done(3, map[rates.Kind]uint64{"take_for": 360, "catch_boxes": 4}), today, at)
	require.NoError(t, err)

	assert.True(t, changed)
	assert.Equal(t, wallets.Snapshot{Account: account, Balance: 76, Paid: map[rates.Kind]uint64{"take_for": 360, "catch_boxes": 4}}, paid.TakeSnapshot())
	assert.Equal(t, []wallets.Entry{{
		ID: wallets.MissionsEntryOf(account, 3), Account: account, Coins: 76, Source: wallets.FromMissions, At: at,
	}}, entries)
}

func TestOnlyTheGoalsPastThePaidOnesPayAtTodaysRate(t *testing.T) {
	first, _, _, err := wallets.New(account).Paid(done(1, map[rates.Kind]uint64{"catch_boxes": 4}), today, at)
	require.NoError(t, err)
	doubled := rates.Rates{"catch_boxes": {Coins: 20, Per: 1}}

	second, entries, _, err := first.Paid(done(2, map[rates.Kind]uint64{"catch_boxes": 7}), doubled, at)
	require.NoError(t, err)

	assert.Equal(t, uint64(40+60), second.TakeSnapshot().Balance, "the rate changed never pays the past again")
	assert.Equal(t, int64(60), entries[0].Coins)
}

func TestTotalsToldTwiceOrLatePayNothing(t *testing.T) {
	first, _, _, err := wallets.New(account).Paid(done(2, map[rates.Kind]uint64{"catch_boxes": 4}), today, at)
	require.NoError(t, err)

	for _, told := range []wallets.MissionsDone{
		done(2, map[rates.Kind]uint64{"catch_boxes": 4}), done(1, map[rates.Kind]uint64{"catch_boxes": 2}),
	} {
		again, entries, changed, err := first.Paid(told, today, at)
		require.NoError(t, err)

		assert.False(t, changed)
		assert.Empty(t, entries)
		assert.Equal(t, first.TakeSnapshot(), again.TakeSnapshot())
	}
}

func TestAKindThatPaysNoCoinsStillKeepsItsGoals(t *testing.T) {
	paid, entries, changed, err := wallets.New(account).Paid(done(1, map[rates.Kind]uint64{"take_in": 450}), today, at)
	require.NoError(t, err)

	assert.True(t, changed, "a rate raised later pays only what comes after")
	assert.Empty(t, entries)
	assert.Equal(t, map[rates.Kind]uint64{"take_in": 450}, paid.TakeSnapshot().Paid)
}

func TestEachKindIsFlooredOnItsGoalsDone(t *testing.T) {
	paid, _, _, err := wallets.New(account).Paid(done(1, map[rates.Kind]uint64{"take_from": 3}), today, at)
	require.NoError(t, err)

	assert.Equal(t, uint64(4), paid.TakeSnapshot().Balance)
}

func TestAKindWithNoRateIsRefused(t *testing.T) {
	_, _, _, err := wallets.New(account).Paid(done(1, map[rates.Kind]uint64{"bomb_in": 1}), today, at)

	require.ErrorIs(t, err, wallets.ErrUnknownKind)
}

func TestAnOperatorGivesAndTakesWithAReason(t *testing.T) {
	by := wallets.Operator{Client: "Claude"}
	id := wallets.EntryID(uuid.New())

	granted, entry, err := wallets.New(account).Granted(id, 50, by, "a bug ate them", at)
	require.NoError(t, err)
	assert.Equal(t, uint64(50), granted.TakeSnapshot().Balance)
	assert.Equal(t, wallets.Entry{ID: id, Account: account, Coins: 50, Source: wallets.FromOperator, At: at, Operator: by, Reason: "a bug ate them"}, entry)

	taken, entry, err := granted.Taken(id, 20, by, "too many", at)
	require.NoError(t, err)
	assert.Equal(t, uint64(30), taken.TakeSnapshot().Balance)
	assert.Equal(t, int64(-20), entry.Coins)
}

func TestABalanceNeverGoesBelowZero(t *testing.T) {
	_, _, err := wallets.New(account).Taken(wallets.EntryID(uuid.New()), 1, wallets.Operator{}, "too many", at)

	require.ErrorIs(t, err, wallets.ErrTooFew)
}

func TestAnOperatorsEntryHasCoinsAndAReason(t *testing.T) {
	_, _, err := wallets.New(account).Granted(wallets.EntryID(uuid.New()), 0, wallets.Operator{}, "why", at)
	require.ErrorIs(t, err, wallets.ErrNoCoins)

	_, _, err = wallets.New(account).Granted(wallets.EntryID(uuid.New()), 5, wallets.Operator{}, "", at)
	require.ErrorIs(t, err, wallets.ErrNoReason)
}

func TestTheSameTotalsNameTheSameEntry(t *testing.T) {
	assert.NotEqual(t, wallets.MissionsEntryOf(account, 4), wallets.MissionsEntryOf(account, 5))
}
