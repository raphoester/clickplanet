package archives

import (
	"errors"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
)

var (
	ErrArchived  = errors.New("this read starts before a reset whose rows left the ledger for R2")
	ErrTooRecent = errors.New("this reset is newer than the ledger's head: the rewinds still read the rows before it")
	ErrOff       = errors.New("the ledger's archive is off")
)

// Key names where a file is kept.
type Key string

// File is the ledger's rows of a span, kept on R2.
type File struct {
	Span ledger.Span
	Key  Key
	Rows int64
}

// Order moves every row before the first position a reset's map kept.
type Order struct {
	Reset  resets.ID
	Before ledger.Position
	At     time.Time
}

// Count is what an order moves: the rows before it still in postgres, and those in files already.
type Count struct {
	Before   ledger.Position
	Left     int64
	Archived int64
}

// A file holds this many positions at most: about 10 MB once gzipped.
const filePositions = 200_000

// Next is the span of the next file: from the first row left, filePositions at most, never at or past before.
func Next(first, before ledger.Position) ledger.Span {
	return ledger.Span{From: first, Before: min(first+filePositions, before)}
}

// Ordered refuses an order the rewinds still read rows before: its reset must be at or before the ledger's head.
func Ordered(reset resets.Reset, before, head ledger.Position, at time.Time) (Order, error) {
	if before > head {
		return Order{}, ErrTooRecent
	}
	return Order{Reset: reset.ID, Before: before, At: at}, nil
}
