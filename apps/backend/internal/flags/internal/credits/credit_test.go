package credits_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

var (
	now   = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	ada   = catalog.AccountID{15: 1}
	bob   = catalog.AccountID{15: 2}
	rouen = grants.FlagTarget("r-k3p9x2ma0b")
)

func held(t *testing.T) credits.Credit {
	t.Helper()
	credit, err := credits.Granted("coins:1", ada, grants.Month, credits.Coins, now)
	require.NoError(t, err)
	return credit
}

func TestACreditIdIsShortAndHasNoSpace(t *testing.T) {
	for _, bad := range []string{"", "coins: 1", string(make([]byte, 201))} {
		_, err := credits.ParseCreditID(bad)
		require.ErrorIs(t, err, credits.ErrInvalidCredit, "%q", bad)
	}
	id, err := credits.ParseCreditID("coins:42")
	require.NoError(t, err)
	assert.Equal(t, grants.GrantID("credit:coins:42"), id.Grant())
}

func TestACreditNeedsAnAccountAPeriodAndASource(t *testing.T) {
	_, err := credits.Granted("coins:1", catalog.AccountID{}, grants.Month, credits.Coins, now)
	require.ErrorIs(t, err, credits.ErrInvalidKept)
	_, err = credits.Granted("coins:1", ada, "day", credits.Coins, now)
	require.ErrorIs(t, err, grants.ErrInvalidPeriod)
	_, err = credits.Granted("coins:1", ada, grants.Month, "euros", now)
	require.ErrorIs(t, err, credits.ErrInvalidSource)
}

func TestItsOwnerSpendsItOnceAsAPaymentOrderedNow(t *testing.T) {
	spent, paid, err := held(t).Spent(ada, rouen, now.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, grants.Paid{
		Grant: "credit:coins:1", Target: rouen, Period: grants.Month, By: ada, OrderedAt: now.Add(time.Hour),
		At: now.Add(time.Hour),
	}, paid)
	assert.Equal(t, credits.Snapshot{
		ID: "coins:1", Account: ada, Period: grants.Month, Source: credits.Coins, GrantedAt: now, Used: true,
		UsedAt: now.Add(time.Hour),
	}, spent.TakeSnapshot())

	_, _, err = spent.Spent(ada, rouen, now.Add(2*time.Hour))
	require.ErrorIs(t, err, credits.ErrUsed)
}

func TestAnotherAccountSpendsNone(t *testing.T) {
	_, _, err := held(t).Spent(bob, rouen, now)
	require.ErrorIs(t, err, credits.ErrNotYours)
}

func TestACreditGivenAgainIsTheSameOne(t *testing.T) {
	again, err := credits.Granted("coins:1", ada, grants.Month, credits.Coins, now.Add(time.Minute))
	require.NoError(t, err)
	require.NoError(t, held(t).GivenAgain(again), "its time of grant is the first one's")

	for _, other := range []credits.Snapshot{
		{ID: "coins:1", Account: bob, Period: grants.Month, Source: credits.Coins, GrantedAt: now},
		{ID: "coins:1", Account: ada, Period: grants.Year, Source: credits.Coins, GrantedAt: now},
		{ID: "coins:1", Account: ada, Period: grants.Month, Source: credits.Operator, GrantedAt: now},
	} {
		credit, err := other.Restore()
		require.NoError(t, err)
		require.ErrorIs(t, held(t).GivenAgain(credit), credits.ErrGrantedOther)
	}
}

func TestAKeptCreditIsUsedWithATimeOrHeldWithNone(t *testing.T) {
	_, err := credits.Snapshot{
		ID: "coins:1", Account: ada, Period: grants.Month, Source: credits.Coins, GrantedAt: now, Used: true,
	}.Restore()
	require.ErrorIs(t, err, credits.ErrInvalidKept)
	_, err = credits.Snapshot{
		ID: "coins:1", Account: ada, Period: grants.Month, Source: credits.Coins, GrantedAt: now, UsedAt: now,
	}.Restore()
	require.ErrorIs(t, err, credits.ErrInvalidKept)
}
