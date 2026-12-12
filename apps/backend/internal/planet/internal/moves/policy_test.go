package moves_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestDecisionAtTheActualRoundBoundary(t *testing.T) {
	end := time.Date(2026, 12, 2, 14, 47, 0, 0, time.UTC)
	closeAt := end.Add(-time.Hour)
	clock := cptime.NewFixedClock(closeAt.Add(-time.Nanosecond))
	locked := false
	p := moves.Policy{Clock: clock, Locked: func() bool { return locked }}
	w := moves.Window{Season: "s", ExpiresAt: end, StartedAt: end.Add(-24 * time.Hour), DayEndsAt: end}
	a := allegiances.Allegiance{}
	current := moves.Usage{CurrentMap: true}
	decide := func(w moves.Window) moves.Status { return p.Decide(w, a, current, true, 1) }
	assert.Equal(t, moves.Available, decide(w).State)
	assert.Equal(t, closeAt, decide(w).ClosesAt)
	expired := w
	expired.ExpiresAt = clock.Now()
	assert.Equal(t, moves.Paused, decide(expired).State)
	assert.Equal(t, moves.Paused, p.Decide(w, a, moves.Usage{}, true, 1).State)
	assert.Equal(t, moves.Empty, p.Decide(w, a, current, true, 0).State)
	assert.Equal(t, moves.Paused, p.Decide(w, a, current, false, 1).State)
	assert.Equal(t, moves.Paused, decide(moves.Window{}).State)
	assert.Equal(t, moves.Paused, decide(moves.Window{Season: w.Season, StartedAt: w.StartedAt, RoundEndsAt: end}).State)
	locked = true
	assert.Equal(t, moves.Paused, decide(w).State)
	locked = false
	clock.Advance(time.Nanosecond)
	assert.Equal(t, moves.Paused, decide(w).State)
	assert.Equal(t, moves.Used, p.Decide(w, a, moves.Usage{Used: true}, true, 1).State)
	w.DayEndsAt = end.Add(time.Minute)
	assert.Equal(t, moves.Available, decide(w).State)
	clock.Advance(time.Minute)
	assert.Equal(t, moves.Paused, decide(w).State)
}
