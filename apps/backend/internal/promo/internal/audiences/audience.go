// Package audiences names who may be in a scenario now, and what each mail is about: the code that decides who may
// enter, while everything else of a scenario is data. A new audience is a PR; a new sequence over one is an edit.
package audiences

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
)

type AccountID = accounts.AccountID

var ErrUnknownAudience = errors.New("no audience of that name")

// Name is an audience's, as a scenario names it.
type Name string

// FlagWaiting is an account with a flag approved in the last 30 days, not paid for, whose name no other flag holds;
// its items are those flags.
const FlagWaiting Name = "flag-waiting"

// Names is every audience the code knows, in order.
func Names() []Name {
	return []Name{FlagWaiting}
}

func NameOf(name string) (Name, error) {
	if !slices.Contains(Names(), Name(name)) {
		return "", fmt.Errorf("%w: %q, and the code knows %v", ErrUnknownAudience, name, Names())
	}
	return Name(name), nil
}

// ItemID is what an item is: a flag-waiting item's is its submission's.
type ItemID string

// Item is a thing a mail is about: its name, a public picture, the page that opens it, and the moment it joined the
// audience.
type Item struct {
	id       ItemID
	name     string
	picture  string
	link     string
	joinedAt time.Time
}

func NewItem(id ItemID, name, picture, link string, joinedAt time.Time) Item {
	return Item{id: id, name: name, picture: picture, link: link, joinedAt: joinedAt}
}

func (i Item) ID() ItemID          { return i.id }
func (i Item) Name() string        { return i.name }
func (i Item) Picture() string     { return i.picture }
func (i Item) Link() string        { return i.link }
func (i Item) JoinedAt() time.Time { return i.joinedAt }

// Members is each account an audience names now, with its items, the newest first.
type Members map[AccountID][]Item

// Audience reads who it names now, once per round.
type Audience interface {
	Members(ctx context.Context, now time.Time) (Members, error)
	// The page that lists every item of an account's, for the ones past those a mail lists.
	More() string
}
