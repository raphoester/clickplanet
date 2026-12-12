package audit_run_revert_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts/usecases/run_revert_usecase/audit_run_revert"
)

type stubUseCase struct {
	revert reverts.Revert
	ran    bool
	err    error
}

func (s stubUseCase) Execute(context.Context) (reverts.Revert, bool, error) {
	return s.revert, s.ran, s.err
}

func (s stubUseCase) Drain(context.Context) (reverts.Revert, bool, error) {
	return s.revert, s.ran, s.err
}

var at = time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)

func ended(t *testing.T, end func(reverts.Revert) (reverts.Revert, error)) reverts.Revert {
	t.Helper()
	row := reverts.Asked(reverts.ID{0: 2}, ledger.Caller{Scope: "9.9.9.9"}, false,
		reverts.OperatorOf(reverts.AccountID{0: 1}, "Claude"), at).TakeSnapshot()
	row.State = reverts.Running
	taken, err := row.Restore()
	require.NoError(t, err)
	revert, err := end(taken)
	require.NoError(t, err)
	return revert
}

func audit(t *testing.T, useCase stubUseCase) string {
	t.Helper()
	var logs bytes.Buffer
	revert, ran, err := audit_run_revert.New(useCase, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context())
	assert.Equal(t, useCase.revert, revert)
	assert.Equal(t, useCase.ran, ran)
	assert.Equal(t, useCase.err, err)
	return logs.String()
}

func TestADoneRevertIsLoggedWithWhoAskedItAndItsCounts(t *testing.T) {
	done := ended(t, func(revert reverts.Revert) (reverts.Revert, error) {
		return revert.Done(reverts.Counts{Touched: 40, Held: 31, Restored: 31, Shields: 4}, at)
	})

	logs := audit(t, stubUseCase{revert: done, ran: true})

	assert.Contains(t, logs, `level=WARN msg="admin player revert" revert=02000000-0000-0000-0000-000000000000 `+
		`scope=9.9.9.9 account="" dryRun=false operator=01000000-0000-0000-0000-000000000000 client=Claude `+
		`touched=40 held=31 restored=31 shields=4 took=`)
}

func TestAFailedRevertIsLoggedWithItsError(t *testing.T) {
	failed := ended(t, func(revert reverts.Revert) (reverts.Revert, error) {
		return revert.Failed(reverts.Counts{Restored: 256}, at)
	})

	logs := audit(t, stubUseCase{revert: failed, ran: true, err: errors.New("failed to restore tiles")})

	assert.Contains(t, logs, `msg="admin player revert failed"`)
	assert.Contains(t, logs, `restored=256`)
	assert.Contains(t, logs, `error="failed to restore tiles"`)
}

func TestAnInterruptedRevertIsLoggedAsOne(t *testing.T) {
	logs := audit(t, stubUseCase{revert: ended(t, func(revert reverts.Revert) (reverts.Revert, error) {
		return revert.Interrupted(at)
	}), ran: true, err: context.Canceled})

	assert.Contains(t, logs, `msg="admin player revert interrupted"`)
}

func TestNothingIsLoggedWhenNoRevertRan(t *testing.T) {
	assert.Empty(t, audit(t, stubUseCase{}))
	assert.Contains(t, audit(t, stubUseCase{err: errors.New("connection refused")}),
		`level=ERROR msg="failed to take the next admin player revert" error="connection refused"`)
}
