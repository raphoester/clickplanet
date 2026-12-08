package log_rule_set_plays_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/rpc_rule_set_plays/log_rule_set_plays"
)

type stubPlays struct {
	defaults schedule.Defaults
}

func (s stubPlays) Play(context.Context, schedule.Turn, time.Time) (schedule.Defaults, error) {
	return s.defaults, nil
}

func (s stubPlays) PlayAntibot(context.Context, schedule.Turn, time.Time) (schedule.Defaults, error) {
	return s.defaults, nil
}

var at = time.Date(2026, 12, 2, 21, 0, 0, 0, time.UTC)

func storm() schedule.Turn {
	return schedule.New().With(schedule.Finale{Set: "storm", StartsAt: at, EndsAt: at.Add(time.Hour)}).TurnAt(at)
}

func TestEachModuleThatPlaysItsDefaultIsSaid(t *testing.T) {
	var logs bytes.Buffer

	defaults, err := log_rule_set_plays.New(stubPlays{defaults: schedule.Defaults{"the missions"}}, slog.New(slog.NewTextHandler(&logs, nil))).
		Play(t.Context(), storm(), at)

	require.NoError(t, err)
	assert.Equal(t, schedule.Defaults{"the missions"}, defaults)
	assert.Contains(t, logs.String(), `level=WARN msg="modules play their default for the schedule's set" set=storm modules="[the missions]"`)
}

func TestNothingIsSaidWhenEveryModuleKeepsTheSet(t *testing.T) {
	var logs bytes.Buffer

	_, err := log_rule_set_plays.New(stubPlays{}, slog.New(slog.NewTextHandler(&logs, nil))).PlayAntibot(t.Context(), storm(), at)

	require.NoError(t, err)
	assert.Empty(t, logs.String())
}
