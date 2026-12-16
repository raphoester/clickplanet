package recent_history_query

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestThePaceChargesOnlyTheWorkSinceTheLastRest(t *testing.T) {
	clock := cptime.NewFixedClock(time.Unix(0, 0))
	var rests []time.Duration
	p := newPace(clock, func(ctx context.Context, d time.Duration) error {
		rests = append(rests, d)
		clock.Advance(d + time.Millisecond)
		return ctx.Err()
	})
	clock.Advance(3 * time.Millisecond)
	require.NoError(t, p.yield(t.Context()))
	clock.Advance(time.Millisecond)
	require.NoError(t, p.yield(t.Context()))
	assert.Equal(t, []time.Duration{27 * time.Millisecond, 9 * time.Millisecond}, rests)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, p.yield(ctx), context.Canceled)
	require.ErrorIs(t, sleep(ctx, time.Hour), context.Canceled)
}
