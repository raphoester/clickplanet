package takes_by_country

import (
	"errors"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

var ErrHeardBelow = errors.New("a take below the ledger's bound was counted while the ledger was read")

type Country string

const Nobody Country = ""

type Position uint64

type Takes struct {
	Flag Country
	From map[Country]uint32
}

// Take is one TilesTaken, known by its ledger event and its first tile's index among the event's takes.
type Take struct {
	Position   Position
	FirstIndex uint32
	At         time.Time
	Takes      Takes
}

type Forgotten struct {
	Position Position
	Takes    Takes
}

type Bound struct {
	Before Position
	End    bool
}

type Ledger struct {
	End      Position
	Accounts map[accounts.AccountID]LedgerTakes
}

// LedgerTakes holds the forgotten takes too: each forgotten event comes off once.
type LedgerTakes struct {
	Takes     []Takes
	Forgotten []Forgotten
}

func (l Ledger) Below(bound Bound) Position {
	if bound.End {
		return l.End
	}
	return bound.Before
}

func (l Ledger) Of(account accounts.AccountID) LedgerTakes {
	read, ok := l.Accounts[account]
	if !ok {
		return LedgerTakes{Takes: []Takes{}, Forgotten: []Forgotten{}}
	}
	return read
}

type tiles struct {
	taken   int64
	against int64
}

type counts map[Country]tiles

func (c counts) add(takes Takes, sign int64) {
	for previous, taken := range takes.From {
		flag := c[takes.Flag]
		flag.taken += sign * int64(taken)
		c[takes.Flag] = flag
		if previous == Nobody || previous == takes.Flag {
			continue
		}
		against := c[previous]
		against.against += sign * int64(taken)
		c[previous] = against
	}
}
