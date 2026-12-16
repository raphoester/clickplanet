package ssh_replay_source

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheClashWaitIsBoundedAndBestEffort(t *testing.T) {
	for _, test := range []struct {
		name    string
		answers []string
		waited  time.Duration
	}{
		{"quiet", []string{"0\n"}, 0},
		{"finishes", []string{"2\n", "1\n", "0\n"}, 20 * time.Second},
		{"still playing", []string{"1"}, 90 * time.Second},
		{"unreadable", []string{"not a count"}, 0},
		{"unreachable", []string{"failed"}, 0},
		{"stalled", []string{"stalled"}, 90 * time.Second},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				var calls int
				waitForClashes(t.Context(), slog.New(slog.DiscardHandler), func(ctx context.Context, command string) ([]byte, error) {
					require.Contains(t, command, "phase IN ('locking', 'locked', 'playing')")
					answer := test.answers[min(calls, len(test.answers)-1)]
					calls++
					switch answer {
					case "failed":
						return nil, errors.New("unavailable")
					case "stalled":
						<-ctx.Done()
						return nil, ctx.Err()
					}
					return []byte(answer), nil
				})
				assert.Positive(t, calls)
				assert.Equal(t, test.waited, time.Since(start))
				require.NoError(t, t.Context().Err())
			})
		})
	}
}
