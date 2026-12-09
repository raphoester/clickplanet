// Package rules is the knobs a new room reads: how many seats, how many a nation, how long the countdown and the match,
// the clicks a seat holds and how fast they come back, how hard the bots play, how far is near, the loot, the size of its map, and what a
// knock-out does with the land.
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
	// ClickPlanet's click quota. A seat holds ClickBurst clicks at most. A nation refills ClicksPerSec, split evenly
	// between its seats, and starts with one ClickBurst, split the same way.
	ClicksPerSec float64
	ClickBurst   int
	// What a click on a tile of another nation spends: a click on a tile of no flag spends one.
	EnemyClickCost float64
	Bots           Difficulty
	// How far apart two capitals may be and still be near: the bots' nations and Play's rooms are near the guests'.
	NearKm        int
	CapitalsApart int
	// Loot is the boxes and charges: every count in tiles or lattice steps, the same on every board.
	Loot Loot
	// The room's map.
	Size Size
	// What a knock-out does with the land of the nation it puts out.
	KnockOut KnockOut
	// The shields each capital starts with, set from the board of the room's map size, never from the table:
	// ClickPlanet's Capital Siege seed, scaled to the board.
	CapitalShields int
}

// Loot is the boxes on the map and the six charges they hold: every count is in tiles, or lattice steps, never km.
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
	// A shield goes on a tile of the placer's nation, up to ShieldPerTile on it. A box holds 1 to ShieldPerBox.
	ShieldHeld, ShieldPerBox, ShieldPerTile int
	// A refill fills the clicks its seat holds to ClickBurst. A box holds one.
	RefillHeld int
}

// Weights is each kind's weight in a box.
type Weights struct {
	Spread, Enclose, Virus, Bomb, Shield, Refill int
}

func (w Weights) Sum() int {
	return w.Spread + w.Enclose + w.Virus + w.Bomb + w.Shield + w.Refill
}

// KnockOut is what a take of a nation's capital does with the rest of its land.
type KnockOut string

const (
	// Every tile but the capital goes blank: ClickPlanet's rule.
	Blank KnockOut = "blank"
	// Every tile goes to the taker's nation, held by the seat that took the capital.
	ToTaker KnockOut = "taker"
)

var ErrNoKnockOut = errors.New("no such knock-out")

func (k KnockOut) Validate() error {
	if k != Blank && k != ToTaker {
		return fmt.Errorf("%w: %q", ErrNoKnockOut, k)
	}
	return nil
}

// MaxShields is what a tile's count holds.
const MaxShields = 255

// OnSize is the rules with the map size.
func (r Rules) OnSize(size Size) Rules {
	r.Size = size
	return r
}

// OnBoard is the rules with the shields the board gives each capital.
func (r Rules) OnBoard(capitalShields int) Rules {
	r.CapitalShields = capitalShields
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

const MinCapitalsApart = 2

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
	if r.ClicksPerSec <= 0 || r.ClickBurst <= 0 || r.EnemyClickCost <= 0 || r.EnemyClickCost > float64(r.ClickBurst) {
		errs = append(errs, fmt.Errorf("clicks of %v a second, %d held, %v on enemy land", r.ClicksPerSec, r.ClickBurst,
			r.EnemyClickCost))
	}
	if r.NearKm <= 0 {
		errs = append(errs, fmt.Errorf("near is %d km", r.NearKm))
	}
	if r.CapitalsApart < MinCapitalsApart {
		errs = append(errs, fmt.Errorf("capitals %d steps apart, not %d or more", r.CapitalsApart, MinCapitalsApart))
	}
	if err := r.Bots.Validate(); err != nil {
		errs = append(errs, err)
	}
	if r.CapitalShields < 0 || r.CapitalShields > MaxShields {
		errs = append(errs, fmt.Errorf("%d shields on a capital, not 0 to %d", r.CapitalShields, MaxShields))
	}
	if err := r.Loot.Validate(); err != nil {
		errs = append(errs, err)
	}
	if _, err := r.Size.Board(); err != nil {
		errs = append(errs, err)
	}
	if err := r.KnockOut.Validate(); err != nil {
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
	if w.Spread < 0 || w.Enclose < 0 || w.Virus < 0 || w.Bomb < 0 || w.Shield < 0 || w.Refill < 0 ||
		(l.BoxesMax > 0 && w.Sum() == 0) {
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
	if l.ShieldHeld < 0 || l.ShieldPerBox < 1 || l.ShieldPerTile < 1 || l.ShieldPerTile > MaxShields {
		errs = append(errs, fmt.Errorf("shields of %d a tile, %d held, %d a box", l.ShieldPerTile, l.ShieldHeld,
			l.ShieldPerBox))
	}
	if l.RefillHeld < 0 {
		errs = append(errs, fmt.Errorf("%d refills held", l.RefillHeld))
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

// BotTurn is how often a bot looks for a move, whatever its difficulty: as fast as a guest clicks. Its clicks are
// what paces it.
const BotTurn = 250 * time.Millisecond

var ErrNoDifficulty = errors.New("no such bot difficulty")

func (d Difficulty) Validate() error {
	if d != Easy && d != Normal && d != Hard {
		return fmt.Errorf("%w: %q", ErrNoDifficulty, d)
	}
	return nil
}

// Settings are the knobs a room's owner picks for the room's next match.
type Settings struct {
	Length         time.Duration
	Seats          int
	SeatsPerNation int
	Bots           Difficulty
	Size           Size
	KnockOut       KnockOut
}

func (r Rules) Settings() Settings {
	return Settings{
		Length: r.Length, Seats: r.Seats, SeatsPerNation: r.SeatsPerNation, Bots: r.Bots, Size: r.Size,
		KnockOut: r.KnockOut,
	}
}

// With is the rules with the owner's settings.
func (r Rules) With(s Settings) Rules {
	r.Length, r.Seats, r.SeatsPerNation, r.Bots, r.Size = s.Length, s.Seats, s.SeatsPerNation, s.Bots, s.Size
	r.KnockOut = s.KnockOut
	return r
}

var ErrNotOffered = errors.New("the setting is not offered")

// Offer is every value an owner may pick.
type Offer struct {
	Lengths      []time.Duration
	Plans        []SeatPlan
	Difficulties []Difficulty
	// Smallest first.
	Sizes     []Size
	KnockOuts []KnockOut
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
		KnockOuts:    []KnockOut{Blank, ToTaker},
	}
}

// Allows is the one place that says whether a room may play the settings.
func (o Offer) Allows(s Settings) error {
	plan := SeatPlan{Seats: s.Seats, SeatsPerNation: s.SeatsPerNation}
	if !slices.Contains(o.Lengths, s.Length) || !slices.Contains(o.Plans, plan) ||
		!slices.Contains(o.Difficulties, s.Bots) || !slices.Contains(o.Sizes, s.Size) ||
		!slices.Contains(o.KnockOuts, s.KnockOut) {
		return fmt.Errorf("%w: %s, %d seats, %d a nation, %s bots, a %s map, a knock-out %s", ErrNotOffered, s.Length,
			s.Seats, s.SeatsPerNation, s.Bots, s.Size, s.KnockOut)
	}
	return nil
}

type Store interface {
	InForce(ctx context.Context) (Rules, error)
}
