// Package rules is the knobs a new room reads: how many seats, how many a nation, how long the countdown and the match,
// the cap on a guest's clicks, how hard the bots play, and how far is near.
package rules

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Difficulty string

const (
	Easy   Difficulty = "easy"
	Normal Difficulty = "normal"
	Hard   Difficulty = "hard"
)

type Rules struct {
	Seats          int
	SeatsPerNation int
	Length         time.Duration
	Countdown      time.Duration
	// A rematch's lobby counts down this long, from its first press.
	RematchCountdown time.Duration
	ClicksPerSec     float64
	ClickBurst       int
	Bots             Difficulty
	// How far apart two capitals may be and still be near: the bots' nations and Play's rooms are near the guests'.
	NearKm int
}

// Nations is how many nations a match plays.
func (r Rules) Nations() int {
	return r.Seats / r.SeatsPerNation
}

func (r Rules) Validate() error {
	var errs []error
	if r.Seats <= 0 || r.SeatsPerNation <= 0 || r.Seats%r.SeatsPerNation != 0 || r.Nations() < 2 {
		errs = append(errs, fmt.Errorf("%d seats, %d a nation, are not two nations or more", r.Seats, r.SeatsPerNation))
	}
	if r.Length <= 0 || r.Countdown < 0 || r.RematchCountdown < 0 {
		errs = append(errs, fmt.Errorf("a match of %s after a countdown of %s", r.Length, r.Countdown))
	}
	if r.ClicksPerSec <= 0 || r.ClickBurst <= 0 {
		errs = append(errs, fmt.Errorf("a click cap of %v a second, %d at once", r.ClicksPerSec, r.ClickBurst))
	}
	if r.NearKm <= 0 {
		errs = append(errs, fmt.Errorf("near is %d km", r.NearKm))
	}
	if _, err := r.Bots.Interval(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Rematch is the rules of a room's next match: the same, with the rematch's countdown.
func (r Rules) Rematch() Rules {
	r.Countdown = r.RematchCountdown
	return r
}

// Interval is how long a bot of this difficulty waits between two clicks, on average: a human's pace.
func (d Difficulty) Interval() (time.Duration, error) {
	switch d {
	case Easy:
		return 1600 * time.Millisecond, nil
	case Normal:
		return time.Second, nil
	case Hard:
		return 600 * time.Millisecond, nil
	}
	return 0, fmt.Errorf("no bot difficulty %q", d)
}

type Store interface {
	InForce(ctx context.Context) (Rules, error)
}
