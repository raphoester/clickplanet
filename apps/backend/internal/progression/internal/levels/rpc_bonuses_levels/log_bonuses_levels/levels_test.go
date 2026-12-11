package log_bonuses_levels_test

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

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels/rpc_bonuses_levels/log_bonuses_levels"
)

type stubBonuses struct {
	err error
}

func (s stubBonuses) KeepUnlocks(context.Context, accounts.AccountID, []levels.Kind, time.Time) error {
	return s.err
}

func (s stubBonuses) PayLevelUp(context.Context, accounts.AccountID, levels.Level, []levels.Kind) error {
	return s.err
}

var (
	ada    = accounts.AccountID{15: 1}
	monday = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
)

func TestARefusalForGoodIsSaid(t *testing.T) {
	var logs bytes.Buffer
	refused := fmt.Errorf("%w: bad kind", levels.ErrRefused)
	logged := log_bonuses_levels.New(stubBonuses{err: refused}, slog.New(slog.NewTextHandler(&logs, nil)))

	require.ErrorIs(t, logged.KeepUnlocks(t.Context(), ada, []levels.Kind{"bomb"}, monday), levels.ErrRefused)
	require.ErrorIs(t, logged.PayLevelUp(t.Context(), ada, 7, []levels.Kind{"bomb"}), levels.ErrRefused)

	assert.Contains(t, logs.String(), `level=ERROR msg="the bonuses module refused an account's unlocks for good" account=`+ada.String())
	assert.Contains(t, logs.String(), `level=ERROR msg="the bonuses module refused a level-up for good" account=`+ada.String()+` level=7`)
}

func TestNothingIsSaidOfACallMade(t *testing.T) {
	var logs bytes.Buffer
	logged := log_bonuses_levels.New(stubBonuses{}, slog.New(slog.NewTextHandler(&logs, nil)))

	require.NoError(t, logged.KeepUnlocks(t.Context(), ada, []levels.Kind{"bomb"}, monday))
	require.NoError(t, logged.PayLevelUp(t.Context(), ada, 7, []levels.Kind{"bomb"}))

	assert.Empty(t, logs.String())
}

func TestNothingIsSaidOfAFailureTriedAgain(t *testing.T) {
	var logs bytes.Buffer
	down := errors.New("bonuses down")
	logged := log_bonuses_levels.New(stubBonuses{err: down}, slog.New(slog.NewTextHandler(&logs, nil)))

	require.ErrorIs(t, logged.KeepUnlocks(t.Context(), ada, []levels.Kind{"bomb"}, monday), down)
	require.ErrorIs(t, logged.PayLevelUp(t.Context(), ada, 7, []levels.Kind{"bomb"}), down)

	assert.Empty(t, logs.String())
}
