package blank_reverts_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/blank_reverts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var at = time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)

func TestAnAddressGoesOnceTheLedgerKeepsItNoMore(t *testing.T) {
	store := reverts.NewMemoryStore()
	for n, asked := range map[byte]time.Time{1: at, 2: at.Add(time.Hour)} {
		id := reverts.ID{15: n}
		require.NoError(t, store.Add(t.Context(), reverts.Asked(id, ledger.Caller{Scope: "9.9.9.9"}, false,
			reverts.OperatorOf(reverts.AccountID{15: 9}, ""), asked)))
		require.NoError(t, store.Change(t.Context(), id, func(revert reverts.Revert) (reverts.Revert, error) {
			return revert.Taken(asked)
		}))
		require.NoError(t, store.Change(t.Context(), id, func(revert reverts.Revert) (reverts.Revert, error) {
			return revert.Done(reverts.Counts{Touched: 3}, asked)
		}))
	}
	clock := cptime.NewFixedClock(at.Add(72*time.Hour + time.Minute))

	require.NoError(t, blank_reverts_usecase.New(store, 72*time.Hour, clock).Execute(t.Context()))

	assert.Equal(t, ledger.Caller{}, store.Kept(reverts.ID{15: 1}).Caller)
	assert.Equal(t, reverts.Counts{Touched: 3}, store.Kept(reverts.ID{15: 1}).Counts, "the rest of the record stays")
	assert.Equal(t, ledger.Caller{Scope: "9.9.9.9"}, store.Kept(reverts.ID{15: 2}).Caller)
}
