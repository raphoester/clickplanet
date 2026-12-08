// Package mailings is each marketing mail promo sends, kept before it is sent: none goes twice, and a crash between
// the two loses one.
package mailings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
)

type AccountID = accounts.AccountID

var ErrInvalidMailID = errors.New("not a mail id")

// MailID is the m of a mail's links: random, and it names no account.
type MailID uuid.UUID

func MailIDOf(value string) (MailID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return MailID{}, fmt.Errorf("%w: %q", ErrInvalidMailID, value)
	}
	return MailID(id), nil
}

func (id MailID) String() string { return uuid.UUID(id).String() }

// Source is the tag the page sends the shop with each checkout opened in the visit the mail's link started: the shop
// counts the pages opened and paid per source, and never learns what one means.
func (id MailID) Source() string { return sourcePrefix + id.String() }

const sourcePrefix = "mail:"

type IDProvider interface {
	NewMailID() MailID
}

// Outcome is what came of the send.
type Outcome string

const (
	// No answer from the send was kept: a crash between the two, or a send still running.
	Kept    Outcome = "kept"
	Sent    Outcome = "sent"
	Failed  Outcome = "failed"
	Bounced Outcome = "bounced"
)

// Item is what a mail was about, as the audience named it when it went.
type Item struct {
	ID   audiences.ItemID
	Name string
}

type Mailing struct {
	id       MailID
	sequence sequences.SequenceID
	step     int
	account  AccountID
	scenario scenarios.Name
	kind     scenarios.Kind
	language scenarios.Tag
	items    []Item
	keptAt   time.Time
}

// New is the mail a sequence's step sends, kept before it goes.
func New(
	id MailID, sequence sequences.Sequence, kind scenarios.Kind, language scenarios.Tag, items []audiences.Item,
	at time.Time,
) Mailing {
	about := make([]Item, 0, len(items))
	for _, item := range items {
		about = append(about, Item{ID: item.ID(), Name: item.Name()})
	}
	return Mailing{
		id: id, sequence: sequence.ID(), step: sequence.Step(), account: sequence.Account(),
		scenario: sequence.Scenario(), kind: kind, language: language, items: about, keptAt: at,
	}
}

func (m Mailing) ID() MailID { return m.id }

func (m Mailing) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: m.id, Sequence: m.sequence, Step: m.step, Account: m.account, Scenario: m.scenario, Kind: m.kind,
		Language: m.language, Items: append([]Item(nil), m.items...), KeptAt: m.keptAt,
	}
}

type Snapshot struct {
	ID       MailID
	Sequence sequences.SequenceID
	Step     int
	Account  AccountID
	Scenario scenarios.Name
	Kind     scenarios.Kind
	Language scenarios.Tag
	Items    []Item
	KeptAt   time.Time
}

type Store interface {
	// Keeps it before it is sent: false, and nothing kept, when its sequence's step was kept already.
	Keep(ctx context.Context, mailing Mailing) (bool, error)
	// What came of its send.
	Settle(ctx context.Context, id MailID, outcome Outcome) error
	// The first click is kept; a mail no row holds keeps nothing.
	Click(ctx context.Context, id MailID, at time.Time) error
	// Each account's latest mail kept since a moment, every scenario counted: the cap reads it.
	LatestSince(ctx context.Context, since time.Time) (map[AccountID]time.Time, error)
	// Each entry's latest mail: an account enters again once it is old enough.
	LatestByEntry(ctx context.Context) (map[sequences.Entry]time.Time, error)
	Forget(ctx context.Context, account AccountID) error
}
