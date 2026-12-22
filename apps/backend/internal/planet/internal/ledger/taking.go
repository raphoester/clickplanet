package ledger

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpipscope"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var (
	ErrInvalidScope   = errors.New("not an address or a scope")
	ErrInvalidAccount = errors.New("not an account id")
	ErrNoCaller       = errors.New("name a scope or an account, and only one")
)

type Taking struct {
	Tile     uint32
	Scope    string
	Account  string
	Country  string
	Previous string
	At       time.Time
	// Its holder moved it to another flag: no take, and no player gains or loses it.
	Moved bool
}

const kindTake = "take"

func (t Taking) Replay(see func(Taking)) {
	see(t)
}

func (t Taking) Strikes(func(Strike)) {}

func (t Taking) Show(see func(Scene)) {
	see(Scene{At: t.At, Change: &Change{
		TileUpdate: clicks.TileUpdate{Tile: t.Tile, Value: t.Country, Previous: t.Previous, Clicked: true},
	}})
}

func (t Taking) Entry() (Entry, error) {
	return Entry{
		Kind: kindTake, Tile: t.Tile, Scope: t.Scope, Account: t.Account, Country: t.Country, Previous: t.Previous, At: t.At,
	}, nil
}

func takingOf(entry Entry) (Event, error) {
	return takingFrom(entry), nil
}

func takingFrom(entry Entry) Taking {
	return Taking{
		Tile: entry.Tile, Scope: entry.Scope, Account: entry.Account, Country: entry.Country, Previous: entry.Previous, At: entry.At,
	}
}

type Position uint64

type Span struct {
	From   Position
	Before Position
}

func (s Span) Holds(position Position) bool {
	return position >= s.From && position < s.Before
}

func (s Span) Through(position Position) Span {
	if s.Before == s.From {
		return Span{From: position, Before: position + 1}
	}
	return Span{From: s.From, Before: position + 1}
}

type AccountID = cpsession.AccountID

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: %q", ErrInvalidAccount, value)
	}
	return AccountID(id), nil
}

type Caller struct {
	Scope   string
	Account string
}

func ParseCaller(scope, account string) (Caller, error) {
	switch {
	case (scope == "") == (account == ""):
		return Caller{}, ErrNoCaller
	case account != "":
		id, err := uuid.Parse(account)
		if err != nil {
			return Caller{}, fmt.Errorf("%w: %q", ErrInvalidAccount, account)
		}
		return Caller{Account: id.String()}, nil
	}

	parsed, ok := cpipscope.Parse(scope)
	if !ok {
		return Caller{}, fmt.Errorf("%w: %q", ErrInvalidScope, scope)
	}

	return Caller{Scope: parsed}, nil
}

func (t Taking) Cleared() bool {
	return t.Country == ""
}

func (t Taking) Credited() bool {
	return t.Account != "" && !t.Cleared() && !t.Moved
}

func (c Caller) Made(taking Taking) bool {
	if c.Account != "" {
		return taking.Account == c.Account
	}

	return taking.Scope == c.Scope
}
