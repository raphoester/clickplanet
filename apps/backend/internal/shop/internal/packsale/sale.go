// Package packsale is a cut off the euro price of every Shekel pack, from one moment until another.
package packsale

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalid = errors.New("not a Shekel sale")

// Name tells the page which title fits the date. A name it does not know shows as a plain sale.
type Name string

const (
	Plain       Name = "sale"
	BlackFriday Name = "black_friday"
	Christmas   Name = "christmas"
	NewYear     Name = "new_year"
	SeasonStart Name = "season_start"
)

func (n Name) known() bool {
	switch n {
	case Plain, BlackFriday, Christmas, NewYear, SeasonStart:
		return true
	default:
		return false
	}
}

// Sale takes the same percent off every pack's euro price. The zero Sale is none: it never runs.
type Sale struct {
	name       Name
	percentOff uint32
	from       time.Time
	until      time.Time
}

type Snapshot struct {
	Name Name
	// 30 is 30% off.
	PercentOff uint32
	From       time.Time
	// The sale's end, excluded.
	Until time.Time
}

func (s Snapshot) Restore() (Sale, error) {
	if !s.Name.known() {
		return Sale{}, fmt.Errorf("%w: the name %q is none of sale, black_friday, christmas, new_year, season_start",
			ErrInvalid, s.Name)
	}
	if s.PercentOff == 0 || s.PercentOff >= 100 {
		return Sale{}, fmt.Errorf("%w: %d%% off is not between 1 and 99", ErrInvalid, s.PercentOff)
	}
	if s.From.IsZero() || !s.From.Before(s.Until) {
		return Sale{}, fmt.Errorf("%w: from %s until %s", ErrInvalid, s.From, s.Until)
	}
	return Sale{name: s.Name, percentOff: s.PercentOff, from: s.From, until: s.Until}, nil
}

func (s Sale) TakeSnapshot() Snapshot {
	return Snapshot{Name: s.name, PercentOff: s.percentOff, From: s.from, Until: s.until}
}

// Runs is true from the sale's start until its end, the end excluded.
func (s Sale) Runs(at time.Time) bool {
	return s.percentOff > 0 && !at.Before(s.from) && at.Before(s.until)
}

// At is the sale while it runs at that moment, else the zero Sale.
func (s Sale) At(at time.Time) Sale {
	if !s.Runs(at) {
		return Sale{}
	}
	return s
}

// Price is a list price in cents with the sale's cut taken off, rounded up once to a whole cent.
// The zero Sale leaves it as it is.
func (s Sale) Price(listCents uint32) uint32 {
	return uint32((uint64(listCents)*uint64(100-s.percentOff) + 99) / 100)
}

func (s Sale) On() bool { return s.percentOff > 0 }

func (s Sale) PercentOff() uint32 { return s.percentOff }

func (s Sale) Name() Name { return s.name }

func (s Sale) Until() time.Time { return s.until }
