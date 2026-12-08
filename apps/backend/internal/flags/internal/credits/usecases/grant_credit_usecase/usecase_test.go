package grant_credit_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	ada = catalog.AccountID{15: 1}
	bob = catalog.AccountID{15: 2}
)

func TestACreditGivenTwiceIsKeptOnce(t *testing.T) {
	store := credits.NewMemoryStore()
	clock := cptime.NewFixedClock(now)
	grant := grant_credit_usecase.New(clock, cpatomic.FakeTransactioner{}, store)
	in := grant_credit_usecase.In{Credit: "coins:1", Account: ada, Period: grants.Month, Source: credits.Coins}

	require.NoError(t, grant.Execute(t.Context(), in))
	clock.Advance(time.Minute)
	require.NoError(t, grant.Execute(t.Context(), in))

	kept, ok := store.Kept("coins:1")
	require.True(t, ok)
	assert.Equal(t, credits.Snapshot{
		ID: "coins:1", Account: ada, Period: grants.Month, Source: credits.Coins, GrantedAt: now,
	}, kept)
}

func TestAnIdGivenAnotherAccountIsRefused(t *testing.T) {
	store := credits.NewMemoryStore()
	grant := grant_credit_usecase.New(cptime.NewFixedClock(now), cpatomic.FakeTransactioner{}, store)
	require.NoError(t, grant.Execute(t.Context(),
		grant_credit_usecase.In{Credit: "coins:1", Account: ada, Period: grants.Month, Source: credits.Coins}))

	err := grant.Execute(t.Context(),
		grant_credit_usecase.In{Credit: "coins:1", Account: bob, Period: grants.Month, Source: credits.Coins})

	require.ErrorIs(t, err, credits.ErrGrantedOther)
	kept, _ := store.Kept("coins:1")
	assert.Equal(t, ada, kept.Account)
}
