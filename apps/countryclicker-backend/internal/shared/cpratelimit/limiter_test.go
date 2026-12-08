package cpratelimit_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

func TestABucketSpendsItsBurstThenRefillsAtItsRate(t *testing.T) {
	at := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	limiter := cpratelimit.New("test", cpratelimit.Config{PerSecond: 0.5, Burst: 2}, func() time.Time { return at })

	assert.True(t, limiter.Take("a"))
	assert.True(t, limiter.Take("a"))
	assert.False(t, limiter.Take("a"))
	assert.True(t, limiter.Take("b"), "each key has its own bucket")

	at = at.Add(time.Second)
	assert.False(t, limiter.Take("a"), "half a token")
	at = at.Add(time.Second)
	assert.True(t, limiter.Take("a"))
}
