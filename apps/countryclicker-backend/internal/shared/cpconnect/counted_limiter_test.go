package cpconnect_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpprom"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

type scriptedLimiter struct {
	answers []bool
}

func (l *scriptedLimiter) Take(string) (bool, cpratelimit.State) {
	answer := l.answers[0]
	l.answers = l.answers[1:]
	return answer, cpratelimit.State{}
}

func TestEachLimiterCountsTheCallsItRefusesUnderItsName(t *testing.T) {
	registry := cpprom.NewRegistry()
	rooms := cpconnect.CountRefusals(&scriptedLimiter{answers: []bool{true, false, false}}, "rooms", registry)
	clicks := cpconnect.CountRefusals(&scriptedLimiter{answers: []bool{false}}, "clicks", registry)

	allowed, _ := rooms.Take("1.2.3.4")
	assert.True(t, allowed)
	for range 2 {
		allowed, _ = rooms.Take("1.2.3.4")
		assert.False(t, allowed)
	}
	allowed, _ = clicks.Take("1.2.3.4")
	assert.False(t, allowed)

	for limiter, want := range map[string]float64{"rooms": 2, "clicks": 1} {
		got, found := cpprom.Read(registry, "rate_limit_refusals_total", map[string]string{"limiter": limiter})
		require.True(t, found, limiter)
		assert.InDelta(t, want, got, 0, limiter)
	}
}
