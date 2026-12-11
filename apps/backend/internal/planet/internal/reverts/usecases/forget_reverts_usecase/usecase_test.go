package forget_reverts_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/forget_reverts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func TestADeletedAccountIsNamedByNoRevert(t *testing.T) {
	store := reverts.NewMemoryStore()
	gone, operator := reverts.AccountID{15: 1}, reverts.AccountID{15: 9}
	require.NoError(t, store.Add(t.Context(), reverts.Asked(reverts.ID{15: 1}, ledger.Caller{Account: gone.String()}, false,
		reverts.OperatorOf(operator, ""), time.Now())))
	require.NoError(t, store.Add(t.Context(), reverts.Asked(reverts.ID{15: 2}, ledger.Caller{Scope: "9.9.9.9"}, false,
		reverts.OperatorOf(gone, "Claude"), time.Now())))

	require.NoError(t, forget_reverts_usecase.New(store).Execute(t.Context(), gone))

	assert.Equal(t, ledger.Caller{}, store.Kept(reverts.ID{15: 1}).Caller)
	assert.Equal(t, reverts.OperatorOf(operator, ""), store.Kept(reverts.ID{15: 1}).By)
	assert.Equal(t, reverts.OperatorOf(cpsession.NoAccount, "Claude"), store.Kept(reverts.ID{15: 2}).By)
	assert.Equal(t, ledger.Caller{Scope: "9.9.9.9"}, store.Kept(reverts.ID{15: 2}).Caller)
}
