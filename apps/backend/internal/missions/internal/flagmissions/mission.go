package flagmissions

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
)

var ErrNoOrder = errors.New("a flag mission has no order")

type MissionID uuid.UUID

func (id MissionID) String() string { return uuid.UUID(id).String() }

// A tile taken for Flag on Ground from Previous, the flag that held it, none for a blank tile: Position in the ledger,
// Index in its spread or enclose. Account is zero for none.
type Take struct {
	Account  missions.AccountID
	Flag     string
	Previous string
	Ground   string
	Position uint64
	Index    uint32
	At       time.Time
}

func (t Take) fromAFlag() bool {
	return t.Previous != "" && t.Previous != t.Flag
}

// A shield of Owner that a click, a spread, an enclose or a bomb for Flag broke: Position in the ledger, Index in its
// event. Account is zero for none.
type Strike struct {
	Account  missions.AccountID
	Flag     string
	Owner    string
	Position uint64
	Index    uint32
	At       time.Time
}

// What the whole flag is to do in a day: its own fields, and one progress from 0. A new kind is a new type.
type Order interface {
	advancedByTake(progress uint32, take Take) uint32
	advancedByStrike(progress uint32, strike Strike) uint32
	done(progress uint32) bool
}

// Take Goal tiles on Ground, a country's land.
type TakeIn struct {
	Ground string
	Goal   uint32
}

func (o TakeIn) advancedByTake(progress uint32, take Take) uint32 {
	return counted(progress, o.Goal, take.Ground == o.Ground)
}
func (o TakeIn) advancedByStrike(progress uint32, _ Strike) uint32 { return progress }
func (o TakeIn) done(progress uint32) bool                         { return progress >= o.Goal }

// Break Goal shields of Flag.
type BreakShields struct {
	Flag string
	Goal uint32
}

func (o BreakShields) advancedByTake(progress uint32, _ Take) uint32 { return progress }
func (o BreakShields) advancedByStrike(progress uint32, strike Strike) uint32 {
	return counted(progress, o.Goal, strike.Owner == o.Flag)
}
func (o BreakShields) done(progress uint32) bool { return progress >= o.Goal }

func counted(progress, goal uint32, counts bool) uint32 {
	if counts && progress < goal {
		return progress + 1
	}
	return progress
}

type MissionSnapshot struct {
	ID     MissionID
	Order  Order
	Points uint32
}
