package ask_revert_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/ask_revert_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type ids struct{}

func (ids) NewID() (reverts.ID, error) { return reverts.ID{15: 7}, nil }

var at = time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)

func TestAnAskIsKeptAndWaitsItsTurn(t *testing.T) {
	store := reverts.NewMemoryStore()
	by := reverts.OperatorOf(reverts.AccountID{15: 9}, "Claude")

	revert, err := ask_revert_usecase.New(store, ids{}, cptime.NewFixedClock(at)).Execute(t.Context(),
		ask_revert_usecase.In{Scope: "9.9.9.9", DryRun: true, By: by})
	require.NoError(t, err)

	want := reverts.Snapshot{
		ID: reverts.ID{15: 7}, Caller: ledger.Caller{Scope: "9.9.9.9"}, DryRun: true, By: by, State: reverts.Waiting,
		AskedAt: at, ChangedAt: at,
	}
	assert.Equal(t, want, revert.TakeSnapshot())
	assert.Equal(t, want, store.Kept(reverts.ID{15: 7}))
}

func TestAnAddressIsKeptAsItsScope(t *testing.T) {
	store := reverts.NewMemoryStore()

	revert, err := ask_revert_usecase.New(store, ids{}, cptime.NewFixedClock(at)).Execute(t.Context(),
		ask_revert_usecase.In{Scope: "2001:db8:1:2:3:4:5:6"})
	require.NoError(t, err)

	assert.Equal(t, ledger.Caller{Scope: "2001:db8:1:2::/64"}, revert.TakeSnapshot().Caller)
}

func TestAnAskThatNamesNoPlayerIsRefusedAndKeepsNothing(t *testing.T) {
	for name, in := range map[string]ask_revert_usecase.In{
		"no one":  {},
		"both":    {Scope: "9.9.9.9", Account: "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"},
		"a bot":   {Scope: "bot"},
		"a name":  {Account: "ada"},
		"a blank": {Scope: " "},
	} {
		t.Run(name, func(t *testing.T) {
			store := reverts.NewMemoryStore()

			_, err := ask_revert_usecase.New(store, ids{}, cptime.NewFixedClock(at)).Execute(t.Context(), in)

			require.Error(t, err)
			assert.Equal(t, reverts.Snapshot{}, store.Kept(reverts.ID{15: 7}))
		})
	}
}
