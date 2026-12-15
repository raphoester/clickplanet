package log_advance_clashes_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/advance_clashes_usecase/log_advance_clashes"
)

type stub struct{ err error }

func (s stub) Execute(context.Context) error { return s.err }

func TestAFailedStepIsLogged(t *testing.T) {
	var logs bytes.Buffer
	failed := errors.New("planet is away")

	err := log_advance_clashes.New(stub{err: failed}, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context())

	require.ErrorIs(t, err, failed)
	assert.Contains(t, logs.String(), `level=ERROR msg="failed to move the clashes on; the next tick tries again"`)
	assert.Contains(t, logs.String(), `error="planet is away"`)
}

func TestAStepThatPassedLogsNothing(t *testing.T) {
	var logs bytes.Buffer

	require.NoError(t, log_advance_clashes.New(stub{}, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context()))

	assert.Empty(t, logs.String())
}

func TestAClashStuckInAStepIsLoggedWithItsPhaseAndFailures(t *testing.T) {
	var logs bytes.Buffer
	id := clash.NewID()
	failed := errors.Join(advance_clashes_usecase.StepFailed{
		Clash: id, Phase: clash.PhaseSettling, Failures: 5,
		Next: time.Date(2026, 12, 15, 12, 0, 4, 0, time.UTC), Err: context.DeadlineExceeded,
	})

	err := log_advance_clashes.New(stub{err: failed}, slog.New(slog.NewTextHandler(&logs, nil))).Execute(t.Context())

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Contains(t, logs.String(), `level=ERROR msg="a clash's step failed; it is tried again later"`)
	assert.Contains(t, logs.String(), "clash="+id.String()+" phase=settling failures_in_a_row=5 next_try=2026-12-15T12:00:04.000Z")
	assert.Contains(t, logs.String(), `error="context deadline exceeded"`)
}
