package organism

import (
	"math"
	"time"
)

const (
	currentHalfLife   = 5 * time.Second
	referenceHalfLife = 72 * time.Hour
	idleBeats         = 4
)

// Activity belongs to the world, including the intervals between events.
// An invasion uses its opening Average for the whole event. Its own battles
// can only influence the baseline of a future invasion.
type Activity struct {
	Power   float64
	Average float64
	Idle    int
}

// Smooth weights the next interval by 1 - 2^(-interval/halfLife).
func Smooth(previous, observed float64, interval, halfLife time.Duration) float64 {
	return previous + (observed-previous)*-math.Expm1(-math.Ln2*float64(interval)/float64(halfLife))
}

// Observe consumes exactly one beat of accepted clicks from the whole world.
// Missed, refused and automatic actions never enter this total.
func (a *Activity) Observe(clicks int) {
	rate := float64(max(0, clicks)) / Period.Seconds()
	a.Average = Smooth(a.Average, rate, Period, referenceHalfLife)
	a.Power = Smooth(a.Power, rate, Period, currentHalfLife)
	if clicks > 0 {
		a.Idle = 0
		return
	}
	a.Idle = min(a.Idle+1, idleBeats)
	if a.Idle >= idleBeats {
		a.Power = 0
	}
}
