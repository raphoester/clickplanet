// Package rules is the knobs a new room reads: how many seats, how many a nation, how long the countdown and the match,
// the cap on a guest's clicks, how hard the bots play, how far is near, the bombs, and the size of its map.
package rules

import (
	"context"
	"errors"
	"fmt"
	"slices"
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
	// Every seat of a nation still standing gets a bomb each time this much of the match has played.
	BombEvery time.Duration
	// The bombs a seat holds at most: a grant past it keeps none. 0 plays no bombs.
	BombsHeld int
	// The room's map.
	Size Size
	// The two knobs that count tiles, set from the board of the room's map size, never from the table: the shields
	// each capital starts with, and a bomb's circle in tile spacings (ClickPlanet's charges.bomb.rings).
	CapitalShields int
	BombRings      float64
}

// MaxShields is what a tile's count holds.
const MaxShields = 255

// OnSize is the rules with the map size.
func (r Rules) OnSize(size Size) Rules {
	r.Size = size
	return r
}

// OnBoard is the rules with the knobs the board gives.
func (r Rules) OnBoard(capitalShields int, bombRings float64) Rules {
	r.CapitalShields, r.BombRings = capitalShields, bombRings
	return r
}

// Size is a room's map: one board each, the same Earth at another density.
type Size string

const (
	Tiny   Size = "tiny"
	Small  Size = "small"
	Medium Size = "medium"
	Big    Size = "big"
	Huge   Size = "huge"
)

// DefaultSize is the map of every room Play opens: the density the owner picked from a bench of screenshots.
const DefaultSize = Medium

// sizes is each size's board, smallest first: the densities of the owner's bench (2026-12-08).
var sizes = []struct {
	size  Size
	board string
}{
	{size: Tiny, board: "d150"},
	{size: Small, board: "d120"},
	{size: Medium, board: "d100"},
	{size: Big, board: "d90"},
	{size: Huge, board: "d79"},
}

var ErrNoSize = errors.New("no such map size")

// Sizes is every size, smallest first.
func Sizes() []Size {
	all := make([]Size, len(sizes))
	for i, s := range sizes {
		all[i] = s.size
	}
	return all
}

// Board is the board a room of the size plays.
func (s Size) Board() (string, error) {
	for _, known := range sizes {
		if known.size == s {
			return known.board, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrNoSize, s)
}

// SizeOf is the size whose board is board.
func SizeOf(board string) (Size, error) {
	for _, known := range sizes {
		if known.board == board {
			return known.size, nil
		}
	}
	return "", fmt.Errorf("%w: no size plays the board %q", ErrNoSize, board)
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
	if _, err := r.Bots.Play(); err != nil {
		errs = append(errs, err)
	}
	if r.BombEvery <= 0 || r.BombsHeld < 0 {
		errs = append(errs, fmt.Errorf("a bomb every %s, %d held", r.BombEvery, r.BombsHeld))
	}
	if r.CapitalShields < 0 || r.CapitalShields > MaxShields || r.BombRings < 0 {
		errs = append(errs, fmt.Errorf("%d shields on a capital, not 0 to %d, or %v rings", r.CapitalShields, MaxShields,
			r.BombRings))
	}
	if _, err := r.Size.Board(); err != nil {
		errs = append(errs, err)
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

// Settings are the knobs a room's owner picks for the room's next match.
type Settings struct {
	Length         time.Duration
	Seats          int
	SeatsPerNation int
	Bots           Difficulty
	Size           Size
}

func (r Rules) Settings() Settings {
	return Settings{Length: r.Length, Seats: r.Seats, SeatsPerNation: r.SeatsPerNation, Bots: r.Bots, Size: r.Size}
}

// With is the rules with the owner's settings.
func (r Rules) With(s Settings) Rules {
	r.Length, r.Seats, r.SeatsPerNation, r.Bots, r.Size = s.Length, s.Seats, s.SeatsPerNation, s.Bots, s.Size
	return r
}

var ErrNotOffered = errors.New("the setting is not offered")

// Offer is every value an owner may pick.
type Offer struct {
	Lengths      []time.Duration
	Plans        []SeatPlan
	Difficulties []Difficulty
	// Smallest first.
	Sizes []Size
}

// SeatPlan is a room's seats and how many a nation has.
type SeatPlan struct {
	Seats          int
	SeatsPerNation int
}

// TheOffer is the same for every room: every option is free.
func TheOffer() Offer {
	return Offer{
		Lengths: []time.Duration{3 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute},
		Plans: []SeatPlan{
			{Seats: 4, SeatsPerNation: 1},
			{Seats: 4, SeatsPerNation: 2},
			{Seats: 6, SeatsPerNation: 1},
			{Seats: 6, SeatsPerNation: 2},
			{Seats: 6, SeatsPerNation: 3},
			{Seats: 8, SeatsPerNation: 2},
			{Seats: 8, SeatsPerNation: 4},
			{Seats: 12, SeatsPerNation: 2},
			{Seats: 12, SeatsPerNation: 3},
			{Seats: 12, SeatsPerNation: 4},
			{Seats: 16, SeatsPerNation: 4},
		},
		Difficulties: []Difficulty{Easy, Normal, Hard},
		Sizes:        Sizes(),
	}
}

// Allows is the one place that says whether a room may play the settings.
func (o Offer) Allows(s Settings) error {
	plan := SeatPlan{Seats: s.Seats, SeatsPerNation: s.SeatsPerNation}
	if !slices.Contains(o.Lengths, s.Length) || !slices.Contains(o.Plans, plan) ||
		!slices.Contains(o.Difficulties, s.Bots) || !slices.Contains(o.Sizes, s.Size) {
		return fmt.Errorf("%w: %s, %d seats, %d a nation, %s bots, a %s map", ErrNotOffered, s.Length, s.Seats,
			s.SeatsPerNation, s.Bots, s.Size)
	}
	return nil
}

type Store interface {
	InForce(ctx context.Context) (Rules, error)
}
