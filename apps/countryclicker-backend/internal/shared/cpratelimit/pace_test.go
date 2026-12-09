package cpratelimit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const key = "1.2.3.4"

func TestAPaceMultipliesTheRateFromTheTakeOnAndLeavesTheBurst(t *testing.T) {
	limiter, clock := newTestLimiter()

	for i := 0; i < 5; i++ {
		require.True(t, allow(limiter, key))
	}
	clock.Advance(2 * time.Second)

	_, states := limiter.TakeAll(1, Key{Name: key, Pace: 0.5})
	assert.InDelta(t, 6.0, states[0].Tokens, 1e-9)
	assert.InDelta(t, 0.5, states[0].PerSecond, 1e-9)
	assert.Equal(t, 10, states[0].Capacity)

	clock.Advance(2 * time.Second)
	assert.InDelta(t, 7.0, limiter.Peek(Key{Name: key, Pace: 4}).Tokens, 1e-9, "a peek sets no pace")

	_, states = limiter.TakeAll(1, Key{Name: key})
	assert.InDelta(t, 0.5, states[0].PerSecond, 1e-9, "a take with no pace keeps the one in force")
}
