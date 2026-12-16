package log_minigame_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame/log_minigame"
)

type game struct{}

func (game) Play(_ context.Context, setup minigame.Setup) (minigame.Ranking, error) {
	setup.Ticks.Observe(-time.Millisecond)
	setup.Ticks.Observe(10 * time.Millisecond)
	setup.Ticks.Observe(10500 * time.Microsecond)
	setup.Ticks.Observe(19 * time.Millisecond)
	return minigame.Ranking{}, nil
}

func TestLatenessIsMeasuredForEachMatchAndOnlyAboveTenMilliseconds(t *testing.T) {
	var output bytes.Buffer
	logged := log_minigame.New(game{}, "planes", slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{})))
	for range 2 {
		output.Reset()
		_, err := logged.Play(t.Context(), minigame.Setup{Match: minigame.NewMatchID()})
		require.NoError(t, err)
		assert.Contains(t, output.String(), "a minigame ended")
		assert.Contains(t, output.String(), "tick_late_max_ms=19 ticks_late_over_10_ms=2")
	}
}
