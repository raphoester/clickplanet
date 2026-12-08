package audit_grant_freezes_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase/audit_grant_freezes"
)

var (
	ada = accounts.AccountID{15: 1}
	in  = grant_freezes_usecase.In{Account: ada, Grant: stats.FreezeGrant{ID: "operator:gift", Freezes: 2}}
)

type stubExecutor struct {
	granted grant_freezes_usecase.Granted
	err     error
}

func (s stubExecutor) Execute(context.Context, grant_freezes_usecase.In) (grant_freezes_usecase.Granted, error) {
	return s.granted, s.err
}

func run(t *testing.T, inner stubExecutor) (string, error) {
	t.Helper()

	var logs bytes.Buffer
	_, err := audit_grant_freezes.New(inner, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context(), in)
	return logs.String(), err
}

func holding(freezes uint32) stats.Stats {
	return stats.StatsSnapshot{FreezesHeld: freezes}.Restore()
}

func TestEveryGrantIsLoggedWithTheFreezesHeldBeforeAndAfter(t *testing.T) {
	logs, err := run(t, stubExecutor{granted: grant_freezes_usecase.Granted{Before: holding(0), After: holding(2)}})

	require.NoError(t, err)
	assert.Contains(t, logs, `level=WARN msg="admin freezes granted" account_id=`+ada.String()+
		` grant_id=operator:gift freezes=2 dry_run=false held_before=0 held_after=2`)
}

func TestARefusalIsLoggedWithTheFreezesHeldBefore(t *testing.T) {
	logs, err := run(t, stubExecutor{granted: grant_freezes_usecase.Granted{Before: holding(2)}, err: stats.ErrFreezesFull})

	require.ErrorIs(t, err, stats.ErrFreezesFull)
	assert.Contains(t, logs, `level=WARN msg="admin freeze grant failed" account_id=`+ada.String()+
		` grant_id=operator:gift freezes=2 dry_run=false held_before=2 error=`)
}
