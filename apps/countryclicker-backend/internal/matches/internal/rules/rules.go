// Package rules is the knobs a new room reads: how many seats, how many a nation, how long the countdown and the match,
// the cap on a guest's clicks, how hard the bots play, how far is near, the capitals' shields and the loot.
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
	// The shields each capital starts with: ClickPlanet's Capital Siege seed, scaled to the board.
	CapitalShields int
	Loot           Loot
}

// Loot is the boxes on the map and the four charges they hold: every count is in tiles, or lattice steps, never km.
type Loot struct {
	// A box drops on the map each time this much of the match has played, while fewer than BoxesMax lie on it.
	BoxEvery time.Duration
	BoxesMax int
	// The share of the boxes dropped near a front, where two nations meet, while there is one.
	FrontShare float64
	// A box's content is drawn at the loot, a kind's chance its weight over the sum: ClickPlanet's weights.
	Weights Weights
	// A spread click takes the tiles SpreadRings steps around the one clicked. A box holds 1 to SpreadPerBox clicks.
	SpreadHeld, SpreadPerBox, SpreadRings int
	// An enclose fills each pocket it closes of EncloseMaxTiles tiles at most. A box holds 1 to EnclosePerBox.
	EncloseHeld, EnclosePerBox, EncloseMaxTiles int
	// A virus infects one tile next to each it holds every VirusEvery, VirusInfections at most, the first counted.
	VirusHeld       int
	VirusEvery      time.Duration
	VirusInfections int
	// A bomb lands within BombRange steps of the bomber's land, and clears BombRings rings around it.
	BombsHeld, BombRange, BombRings int
}

// Weights is each kind's weight in a box.
type Weights struct {
	Spread, Enclose, Virus, Bomb int
}

func (w Weights) Sum() int {
	return w.Spread + w.Enclose + w.Virus + w.Bomb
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
	if err := r.Loot.Validate(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (l Loot) Validate() error {
	var errs []error
	if l.BoxEvery <= 0 || l.BoxesMax < 0 || l.FrontShare < 0 || l.FrontShare > 1 {
		errs = append(errs, fmt.Errorf("a box every %s, %d at most, %v near a front", l.BoxEvery, l.BoxesMax, l.FrontShare))
	}
	w := l.Weights
	if w.Spread < 0 || w.Enclose < 0 || w.Virus < 0 || w.Bomb < 0 || (l.BoxesMax > 0 && w.Sum() == 0) {
		errs = append(errs, fmt.Errorf("box weights %+v", w))
	}
	if l.SpreadHeld < 0 || l.SpreadPerBox < 1 || l.SpreadRings < 1 || l.SpreadRings > MostRings {
		errs = append(errs, fmt.Errorf("spreads of %d rings, %d held, %d a box", l.SpreadRings, l.SpreadHeld, l.SpreadPerBox))
	}
	if l.EncloseHeld < 0 || l.EnclosePerBox < 1 || l.EncloseMaxTiles < 1 {
		errs = append(errs, fmt.Errorf("enclosures of %d tiles, %d held, %d a box", l.EncloseMaxTiles, l.EncloseHeld,
			l.EnclosePerBox))
	}
	if l.VirusHeld < 0 || l.VirusEvery <= 0 || l.VirusInfections < 1 {
		errs = append(errs, fmt.Errorf("viruses every %s, %d infections, %d held", l.VirusEvery, l.VirusInfections,
			l.VirusHeld))
	}
	if l.BombsHeld < 0 || l.BombRange < 1 || l.BombRings < 1 || l.BombRings > MostRings {
		errs = append(errs, fmt.Errorf("bombs of %d rings within %d steps, %d held", l.BombRings, l.BombRange, l.BombsHeld))
	}
	return errors.Join(errs...)
}

// MostRings is the widest spread or blast: ClickPlanet's charges.MostSpreadRings.
const MostRings = 3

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
	// How many targets it weighs before it uses a charge: the bomb whose blast hurts its enemies most, the virus with
	// the most ground around it, the click that closes a pocket.
	Aim int
	// The share of its turns it goes for a box in reach, when there is one.
	LootShare float64
}

func (d Difficulty) Play() (BotPlay, error) {
	switch d {
	case Easy:
		return BotPlay{Interval: 1600 * time.Millisecond, NeutralShare: 0.9, Aim: 1, LootShare: 0.3}, nil
	case Normal:
		return BotPlay{Interval: time.Second, NeutralShare: 0.8, Aim: 4, LootShare: 0.6}, nil
	case Hard:
		return BotPlay{Interval: 600 * time.Millisecond, NeutralShare: 0.6, Aim: 12, LootShare: 0.9}, nil
	}
	return BotPlay{}, fmt.Errorf("no bot difficulty %q", d)
}

// Settings are the knobs a room's owner picks for the room's next match.
type Settings struct {
	Length         time.Duration
	Seats          int
	SeatsPerNation int
	Bots           Difficulty
}

func (r Rules) Settings() Settings {
	return Settings{Length: r.Length, Seats: r.Seats, SeatsPerNation: r.SeatsPerNation, Bots: r.Bots}
}

// With is the rules with the owner's settings.
func (r Rules) With(s Settings) Rules {
	r.Length, r.Seats, r.SeatsPerNation, r.Bots = s.Length, s.Seats, s.SeatsPerNation, s.Bots
	return r
}

var ErrNotOffered = errors.New("the setting is not offered")

// Offer is every value an owner may pick.
type Offer struct {
	Lengths      []time.Duration
	Plans        []SeatPlan
	Difficulties []Difficulty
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
	}
}

// Allows is the one place that says whether a room may play the settings.
func (o Offer) Allows(s Settings) error {
	plan := SeatPlan{Seats: s.Seats, SeatsPerNation: s.SeatsPerNation}
	if !slices.Contains(o.Lengths, s.Length) || !slices.Contains(o.Plans, plan) ||
		!slices.Contains(o.Difficulties, s.Bots) {
		return fmt.Errorf("%w: %s, %d seats, %d a nation, %s bots", ErrNotOffered, s.Length, s.Seats,
			s.SeatsPerNation, s.Bots)
	}
	return nil
}

type Store interface {
	InForce(ctx context.Context) (Rules, error)
}
