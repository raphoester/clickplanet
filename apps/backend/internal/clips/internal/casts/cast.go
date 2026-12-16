package casts

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type CastID uuid.UUID

var ErrInvalidCastID = errors.New("not a cast id")

func CastIDOf(value string) (CastID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return CastID{}, fmt.Errorf("%w: %q", ErrInvalidCastID, value)
	}
	return CastID(id), nil
}

func (c CastID) String() string { return uuid.UUID(c).String() }

type IDProvider interface {
	NewID() (CastID, error)
}

type AccountID = cpsession.AccountID

var ErrInvalidAccount = errors.New("not an account id")

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: %q", ErrInvalidAccount, value)
	}
	return AccountID(id), nil
}

// A player's number in one cast, from 1.
type Number uint32

type Window struct {
	Since time.Time
	Until time.Time
}

// The ledger keeps who made a change this long: a cast cannot reach further back.
const longest = 72 * time.Hour

var ErrInvalidWindow = errors.New("a cast is made over a since before its until, at most 72 hours apart")

// A zero until is now.
func WindowOf(since, until, now time.Time) (Window, error) {
	if until.IsZero() {
		until = now
	}
	if since.IsZero() || !since.Before(until) || until.Sub(since) > longest {
		return Window{}, ErrInvalidWindow
	}
	return Window{Since: since, Until: until}, nil
}

// A change of the ledger an account made.
type Take struct {
	At       time.Time
	Tile     uint32
	Country  string
	Previous string
	Account  AccountID
}

// Filling empty ground is no fight: a cast counts tiles taken from another flag.
func (t Take) captured() bool {
	return t.Previous != "" && t.Country != "" && t.Previous != t.Country
}

type Cast struct {
	id       CastID
	madeAt   time.Time
	window   Window
	fighters []FighterSnapshot
}

type CastSnapshot struct {
	ID       CastID
	MadeAt   time.Time
	Window   Window
	Fighters []FighterSnapshot
}

type FighterSnapshot struct {
	Number Number
	// Zero, and the name empty, once the account is deleted.
	Account AccountID
	Name    string
}

// A tile taken from another flag, by a fighter of the cast.
type NumberedTake struct {
	At       time.Time
	Tile     uint32
	Country  string
	Previous string
	Fighter  Number
}

type Roster struct {
	seen  *cpcolls.Set[AccountID]
	names map[AccountID]string
	slots map[AccountID]Number
	took  map[AccountID]int
}

func NewRoster() *Roster {
	return &Roster{
		seen: cpcolls.NewSet[AccountID](), names: make(map[AccountID]string),
		slots: make(map[AccountID]Number), took: make(map[AccountID]int),
	}
}

func (r *Roster) Unseen(takes []Take) []AccountID {
	var accounts []AccountID
	for _, take := range takes {
		if !r.seen.Contains(take.Account) {
			r.seen.Add(take.Account)
			accounts = append(accounts, take.Account)
		}
	}
	return accounts
}

func (r *Roster) Add(takes []Take, names map[AccountID]string) []NumberedTake {
	maps.Copy(r.names, names)
	numbered := make([]NumberedTake, 0, len(takes))
	for _, take := range takes {
		if _, named := r.names[take.Account]; !named || !take.captured() {
			continue
		}
		if r.slots[take.Account] == 0 {
			r.slots[take.Account] = Number(len(r.slots) + 1)
		}
		r.took[take.Account]++
		numbered = append(numbered, NumberedTake{
			At: take.At, Tile: take.Tile, Country: take.Country, Previous: take.Previous, Fighter: r.slots[take.Account],
		})
	}
	return numbered
}

func (r *Roster) Rank(id CastID, madeAt time.Time, window Window) (Cast, []Number) {
	fighters := make([]FighterSnapshot, 0, len(r.took))
	for account := range r.took {
		fighters = append(fighters, FighterSnapshot{Account: account, Name: r.names[account]})
	}
	slices.SortFunc(fighters, func(a, b FighterSnapshot) int {
		return cmp.Or(
			cmp.Compare(r.took[b.Account], r.took[a.Account]),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.Account.String(), b.Account.String()),
		)
	})
	numbers := make([]Number, len(fighters))
	for i := range fighters {
		fighters[i].Number = Number(i + 1)
		numbers[r.slots[fighters[i].Account]-1] = fighters[i].Number
	}
	return Cast{id: id, madeAt: madeAt, window: window, fighters: fighters}, numbers
}

func (s CastSnapshot) Restore() Cast {
	return Cast{id: s.ID, madeAt: s.MadeAt, window: s.Window, fighters: s.Fighters}
}

func (c Cast) TakeSnapshot() CastSnapshot {
	return CastSnapshot{ID: c.id, MadeAt: c.madeAt, Window: c.window, Fighters: slices.Clone(c.fighters)}
}

var ErrUnknownFighter = errors.New("a number the cast does not have")

// A fighter whose account was deleted since names no one.
func (c Cast) AccountsOf(numbers []Number) ([]AccountID, error) {
	accounts := make([]AccountID, 0, len(numbers))
	for _, number := range numbers {
		at := slices.IndexFunc(c.fighters, func(fighter FighterSnapshot) bool { return fighter.Number == number })
		if at < 0 {
			return nil, fmt.Errorf("%w: %d", ErrUnknownFighter, number)
		}
		if account := c.fighters[at].Account; account != (AccountID{}) {
			accounts = append(accounts, account)
		}
	}
	return accounts, nil
}

// A run posts its clips within hours of its cast.
const keptFor = 3 * 24 * time.Hour

// The casts made before then are forgotten: which account a number was is needed no longer.
func ForgottenBefore(now time.Time) time.Time {
	return now.Add(-keptFor)
}

var ErrNoCast = errors.New("no cast of that id: forgotten, or never made")
