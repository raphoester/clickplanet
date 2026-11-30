package fronts

import (
	"errors"
	"maps"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Twice the longest the bus tries a fact: a take told this much before the account's newest is counted already, or lost.
const Window = 48 * time.Hour

var ErrHeardBelow = errors.New("a take below the ledger's bound was counted while the ledger was read")

type Country string

const Nobody Country = ""

type Position uint64

// Part is one TilesTaken, by its ledger event and its first tile's index among the event's takes.
type Part struct {
	Position Position
	Index    uint32
}

type Takes struct {
	Flag Country
	From map[Country]uint32
}

type Taken struct {
	Part  Part
	At    time.Time
	Takes Takes
}

type Forgotten struct {
	Position Position
	Takes    Takes
}

// A revert told before the takes it forgot leaves Tiles below zero until they come.
type Tiles struct {
	For     int64
	Against int64
}

// Every change of a Front is a sum applied once by its fact's identity, so its facts may come twice, late or in any order.
type Front struct {
	account     accounts.AccountID
	tiles       map[Country]Tiles
	filled      bool
	ledgerBelow Position
	heard       bool
	heardFrom   Position
	settled     time.Time
	counted     map[Part]time.Time
	forgotten   *cpcolls.Set[Position]
}

func NewFront(account accounts.AccountID) Front {
	return Snapshot{Account: account}.Restore()
}

type Snapshot struct {
	Account accounts.AccountID
	Tiles   map[Country]Tiles
	// The ledger counted every take before LedgerBelow.
	Filled      bool
	LedgerBelow Position
	// HeardFrom is the lowest position a fact told.
	Heard     bool
	HeardFrom Position
	Settled   time.Time
	Counted   map[Part]time.Time
	Forgotten *cpcolls.Set[Position]
}

func (s Snapshot) Restore() Front {
	return Front{
		account:     s.Account,
		tiles:       cloneOrEmpty(s.Tiles),
		filled:      s.Filled,
		ledgerBelow: s.LedgerBelow,
		heard:       s.Heard,
		heardFrom:   s.HeardFrom,
		settled:     s.Settled,
		counted:     cloneOrEmpty(s.Counted),
		forgotten:   cloneSet(s.Forgotten),
	}
}

func (f Front) TakeSnapshot() Snapshot {
	return Snapshot{
		Account:     f.account,
		Tiles:       maps.Clone(f.tiles),
		Filled:      f.filled,
		LedgerBelow: f.ledgerBelow,
		Heard:       f.heard,
		HeardFrom:   f.heardFrom,
		Settled:     f.settled,
		Counted:     maps.Clone(f.counted),
		Forgotten:   cloneSet(f.forgotten),
	}
}

func cloneSet[T comparable](kept *cpcolls.Set[T]) *cpcolls.Set[T] {
	clone := cpcolls.NewSet[T]()
	if kept != nil {
		clone.AddSet(kept)
	}
	return clone
}

func cloneOrEmpty[K comparable, V any](kept map[K]V) map[K]V {
	if kept == nil {
		return map[K]V{}
	}
	return maps.Clone(kept)
}

type Bound struct {
	Before Position
	End    bool
}

func (f Front) Unfilled() bool {
	return !f.filled
}

func (f Front) Bound() Bound {
	if !f.heard {
		return Bound{End: true}
	}
	return Bound{Before: f.heardFrom}
}

func (f Front) withTaken(taken Taken) Front {
	switch {
	case f.filled && taken.Part.Position < f.ledgerBelow,
		taken.At.Before(f.settled):
		return f
	}
	if _, counted := f.counted[taken.Part]; counted {
		return f
	}

	f.tiles = taken.Takes.addedTo(f.tiles, 1)
	f.counted = maps.Clone(f.counted)
	f.counted[taken.Part] = taken.At
	if !f.heard || taken.Part.Position < f.heardFrom {
		f.heard, f.heardFrom = true, taken.Part.Position
	}
	if settled := taken.At.Add(-Window); settled.After(f.settled) {
		f.settled = settled
		maps.DeleteFunc(f.counted, func(_ Part, at time.Time) bool { return at.Before(settled) })
	}
	return f
}

func (f Front) withForgotten(forgotten Forgotten) Front {
	if f.forgotten.Contains(forgotten.Position) {
		return f
	}
	f.tiles = forgotten.Takes.addedTo(f.tiles, -1)
	f.forgotten = cloneSet(f.forgotten)
	f.forgotten.Add(forgotten.Position)
	return f
}

// The ledger's takes hold the forgotten ones too: each forgotten event comes off once, and one told before is off already.
func (f Front) withLedger(below Position, takes []Takes, forgotten []Forgotten) (Front, error) {
	if f.filled {
		return f, nil
	}
	if f.heard && f.heardFrom < below {
		return f, ErrHeardBelow
	}
	for _, taken := range takes {
		f.tiles = taken.addedTo(f.tiles, 1)
	}
	for _, event := range forgotten {
		f = f.withForgotten(event)
	}
	f.filled, f.ledgerBelow = true, below
	return f, nil
}

func (t Takes) addedTo(tiles map[Country]Tiles, sign int64) map[Country]Tiles {
	if len(t.From) == 0 {
		return tiles
	}
	tiles = maps.Clone(tiles)
	flag := tiles[t.Flag]
	for previous, taken := range t.From {
		flag.For += sign * int64(taken)
		if previous == Nobody || previous == t.Flag {
			continue
		}
		against := tiles[previous]
		against.Against += sign * int64(taken)
		tiles[previous] = against
	}
	tiles[t.Flag] = flag
	return tiles
}
