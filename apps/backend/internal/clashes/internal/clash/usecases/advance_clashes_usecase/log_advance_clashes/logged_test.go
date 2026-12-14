package log_advance_clashes_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
