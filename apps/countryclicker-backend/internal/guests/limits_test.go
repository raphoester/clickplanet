package guests

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

func TestAClassroomOnOneAddressArrivesAtOnceThenTheScopeWaits(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	limiter := cpratelimit.New("test", Config{}.rateLimiter(), clock)

	for range defaultBurst {
		allowed, _ := limiter.Take("203.0.113.7")
		require.True(t, allowed)
	}
	allowed, _ := limiter.Take("203.0.113.7")
	assert.False(t, allowed, "the bucket is spent")

	clock.Advance(5 * time.Second)
	allowed, _ = limiter.Take("203.0.113.7")
	assert.True(t, allowed, "one more every five seconds")
	allowed, _ = limiter.Take("203.0.113.7")
	assert.False(t, allowed)
}

func TestTheYAMLSetsTheBucket(t *testing.T) {
	config := Config{RateLimiter: cpratelimit.Config{PerSecond: 3, Burst: 7}}

	assert.Equal(t, cpratelimit.Config{PerSecond: 3, Burst: 7}, config.rateLimiter())
}
