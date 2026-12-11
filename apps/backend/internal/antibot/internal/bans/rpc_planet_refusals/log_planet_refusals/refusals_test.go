package log_planet_refusals_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans/rpc_planet_refusals/log_planet_refusals"
)

type answering struct {
	err error
}

func (a answering) Enforce(context.Context, bans.Caller, time.Time, time.Time) error {
	return a.err
}

var at = time.Date(2026, 10, 26, 20, 0, 0, 0, time.UTC)

func TestARefusalForGoodIsLoggedWithTheBanItRefused(t *testing.T) {
	var logs bytes.Buffer
	refused := answering{err: fmt.Errorf("%w: no caller", bans.ErrRefused)}

	err := log_planet_refusals.New(refused, slog.New(slog.NewTextHandler(&logs, nil))).
		Enforce(t.Context(), bans.Caller{Scope: "2001:db8::/64"}, at.Add(time.Hour), at)

	require.ErrorIs(t, err, bans.ErrRefused)
	assert.Contains(t, logs.String(), `level=ERROR msg="planet refused a ban for good" scope=2001:db8::/64 account="" `+
		`until=2026-10-26T21:00:00.000Z decided_at=2026-10-26T20:00:00.000Z`)
}

func TestAFailureIsLoggedAndAnAnswerIsNot(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	require.NoError(t, log_planet_refusals.New(answering{}, logger).Enforce(t.Context(), bans.Caller{Scope: "1.2.3.4"}, at, at))
	assert.Empty(t, logs.String())

	err := log_planet_refusals.New(answering{err: errors.New("planet is down")}, logger).
		Enforce(t.Context(), bans.Caller{Scope: "1.2.3.4"}, at, at)
	require.Error(t, err)
	assert.Contains(t, logs.String(), `level=WARN msg="failed to tell planet a ban" scope=1.2.3.4`)
}
