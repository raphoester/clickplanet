package matches

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

const scope = "203.0.113.7"

func TestAClassroomOnOneAddressPollsTheRoomsEveryThreeSecondsAndIsNeverRefused(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	limiter := cpratelimit.New("test", Config{}.rateLimiter(), clock)

	for poll := range 200 {
		for tab := range 40 {
			allowed, _ := limiter.Take(scope)
			require.Truef(t, allowed, "poll %d of tab %d", poll, tab)
		}
		clock.Advance(3 * time.Second)
	}
}

func TestAnOwnerInThatClassroomChangesTheSettingsFiveTimesASecondAndIsNeverRefused(t *testing.T) {
	const (
		tabs           = 40
		tapsPerSecond  = 5
		secondsTapping = 60
	)
	clock := cptime.NewFixedClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	limiter := cpratelimit.New("test", Config{}.rateLimiter(), clock)

	for second := range secondsTapping {
		if second%3 == 0 {
			for tab := range tabs {
				allowed, _ := limiter.Take(scope)
				require.Truef(t, allowed, "poll of tab %d at second %d", tab, second)
			}
		}
		for tap := range tapsPerSecond {
			allowed, _ := limiter.Take(scope)
			require.Truef(t, allowed, "tap %d of second %d", tap, second)
		}
		clock.Advance(time.Second)
	}
}

func TestTheRoomCallsOfOneScopeStopAtTheBurst(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	limiter := cpratelimit.New("test", Config{}.rateLimiter(), clock)

	for range defaultBurst {
		allowed, _ := limiter.Take(scope)
		require.True(t, allowed)
	}

	allowed, _ := limiter.Take(scope)
	assert.False(t, allowed)
	allowed, _ = limiter.Take("198.51.100.1")
	assert.True(t, allowed, "another scope has its own bucket")
}

func TestThirtySeatsOnOneAddressSpendTheirStocksThenClickAtTheQuotaAndAreNeverRefused(t *testing.T) {
	const (
		seats           = 30
		stock           = 45
		clicksPerSecond = 2
	)
	clock := cptime.NewFixedClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	limiter := cpratelimit.New("test", Config{}.clickLimiter(), clock)

	for click := range seats * stock / 2 {
		allowed, _ := limiter.Take(scope)
		require.Truef(t, allowed, "click %d of the opening stocks", click)
	}
	for second := range 600 {
		clock.Advance(time.Second)
		for click := range seats * clicksPerSecond {
			allowed, _ := limiter.Take(scope)
			require.Truef(t, allowed, "click %d of second %d", click, second)
		}
	}
}

func TestAFloodOfClicksFromOneScopeStopsAtTheBurst(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	limiter := cpratelimit.New("test", Config{}.clickLimiter(), clock)

	for range defaultClickBurst {
		allowed, _ := limiter.Take(scope)
		require.True(t, allowed)
	}

	allowed, _ := limiter.Take(scope)
	assert.False(t, allowed)
}

func TestTheYAMLSetsEachBucket(t *testing.T) {
	config := Config{
		RateLimiter:  cpratelimit.Config{PerSecond: 3, Burst: 7},
		ClickLimiter: cpratelimit.Config{PerSecond: 5, Burst: 9},
	}

	assert.Equal(t, cpratelimit.Config{PerSecond: 3, Burst: 7}, config.rateLimiter())
	assert.Equal(t, cpratelimit.Config{PerSecond: 5, Burst: 9}, config.clickLimiter())
}
