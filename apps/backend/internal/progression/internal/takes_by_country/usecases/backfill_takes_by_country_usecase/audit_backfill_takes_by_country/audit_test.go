package audit_backfill_takes_by_country_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase/audit_backfill_takes_by_country"
)

type stubExecutor struct {
	backfilled backfill_takes_by_country_usecase.Backfilled
	err        error
}

func (s stubExecutor) Execute(context.Context, bool) (backfill_takes_by_country_usecase.Backfilled, error) {
	return s.backfilled, s.err
}

func run(t *testing.T, inner stubExecutor, dryRun bool) (string, error) {
	t.Helper()

	var logs bytes.Buffer
	_, err := audit_backfill_takes_by_country.New(inner, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context(), dryRun)
	return logs.String(), err
}

func TestEveryBackfillIsLoggedWithWhatItFilled(t *testing.T) {
	logs, err := run(t, stubExecutor{backfilled: backfill_takes_by_country_usecase.Backfilled{Accounts: 42, Filled: 40, Skipped: 2}}, false)

	require.NoError(t, err)
	assert.Contains(t, logs, `level=WARN msg="admin takes by country backfill" dry_run=false accounts=42 filled=40 skipped=2`)
}

func TestAFailureIsLoggedWithWhatWasDoneBeforeIt(t *testing.T) {
	cause := errors.New("planet is down")

	logs, err := run(t, stubExecutor{backfilled: backfill_takes_by_country_usecase.Backfilled{Accounts: 500}, err: cause}, true)

	require.ErrorIs(t, err, cause)
	assert.Contains(t, logs, `level=WARN msg="admin takes by country backfill failed" dry_run=true accounts=500 filled=0 skipped=0`)
}
