// Package rules is the knobs a new room reads: how many seats, how many a nation, how long the countdown and the match,
// the cap on a guest's clicks, how hard the bots play, how far is near, the capitals' shields and the bombs.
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
	// The shields each capital starts with: ClickPlanet's Capital Siege seed, scaled to the board.
	CapitalShields int
	// Every seat of a nation still standing gets a bomb each time this much of the match has played.
	BombEvery time.Duration
	// A bomb's circle, in tile spacings: ClickPlanet's charges.bomb.rings.
	BombRings float64
	// The bombs a seat holds at most: a grant past it keeps none. 0 plays no bombs.
	BombsHeld int
}

// MaxShields is what a tile's count holds.
const MaxShields = 255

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
	if _, err := r.Bots.Play(); err != nil {
		errs = append(errs, err)
	}
	if r.CapitalShields < 0 || r.CapitalShields > MaxShields {
		errs = append(errs, fmt.Errorf("%d shields on a capital, not 0 to %d", r.CapitalShields, MaxShields))
	}
	if r.BombEvery <= 0 || r.BombRings <= 0 || r.BombsHeld < 0 {
		errs = append(errs, fmt.Errorf("a bomb every %s, of %v rings, %d held", r.BombEvery, r.BombRings, r.BombsHeld))
	}
	return errors.Join(errs...)
}

// Rematch is the rules of a room's next match: the same, with the rematch's countdown.
func (r Rules) Rematch() Rules {
	r.Countdown = r.RematchCountdown
	return r
}

// BotPlay is how a bot of a difficulty plays.
type BotPlay struct {
	// How long it waits between two clicks, on average: a human's pace.
	Interval time.Duration
	// The share of its clicks that go to neutral ground while there is some in reach: the rest attack enemy land.
	NeutralShare float64
	// How many enemy tiles it weighs before it drops a bomb: it drops on the one whose blast hurts its enemies most.
	BombAim int
}

func (d Difficulty) Play() (BotPlay, error) {
	switch d {
	case Easy:
		return BotPlay{Interval: 1600 * time.Millisecond, NeutralShare: 0.9, BombAim: 1}, nil
	case Normal:
		return BotPlay{Interval: time.Second, NeutralShare: 0.8, BombAim: 4}, nil
	case Hard:
		return BotPlay{Interval: 600 * time.Millisecond, NeutralShare: 0.6, BombAim: 12}, nil
	}
	return BotPlay{}, fmt.Errorf("no bot difficulty %q", d)
}

type Store interface {
	InForce(ctx context.Context) (Rules, error)
}
