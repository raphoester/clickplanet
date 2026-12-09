// Package message is a room's chat line: who sent it under which name, its text, and what is kept with it (the
// sender's address and browser, personal data dropped with it at the retention). A text is ClickPlanet's: 280
// characters at most, no control character, no historic script, no banned phrase.
package message

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidMessage = errors.New("invalid chat message")
	ErrNotKept        = errors.New("no message kept under this id")
)

type ID uuid.UUID

func (id ID) String() string {
	return uuid.UUID(id).String()
}

func ParseID(s string) (ID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ID{}, fmt.Errorf("not a message id: %w", err)
	}
	return ID(id), nil
}

// Room is a room's id: its first match's.
type Room uuid.UUID

func (r Room) String() string {
	return uuid.UUID(r).String()
}

func ParseRoom(s string) (Room, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return Room{}, fmt.Errorf("not a room id: %w", err)
	}
	return Room(id), nil
}

// Guest is a guest's id, the guests module's.
type Guest uuid.UUID

func (g Guest) String() string {
	return uuid.UUID(g).String()
}

type Message struct {
	id     ID
	room   Room
	sender Guest
	name   string
	text   string
	sentAt time.Time
}

type Snapshot struct {
	ID     ID
	Room   Room
	Sender Guest
	// The sender's name when it sent it.
	Name   string
	Text   string
	SentAt time.Time
}

// New is sender's message to room, its text checked by limits.
func New(id ID, room Room, sender Guest, name, text string, at time.Time, limits Limits) (Message, error) {
	checked, err := limits.Text(text)
	if err != nil {
		return Message{}, err
	}
	return Message{id: id, room: room, sender: sender, name: name, text: checked, sentAt: at}, nil
}

func (m Message) TakeSnapshot() Snapshot {
	return Snapshot{ID: m.id, Room: m.room, Sender: m.sender, Name: m.name, Text: m.text, SentAt: m.sentAt}
}

// Record is a message as it is kept: with its sender's address and browser.
type Record struct {
	Message   Snapshot
	IP        string
	UserAgent string
}

type Report struct {
	Message  ID
	Reporter Guest
	At       time.Time
}

type Reported struct {
	Room   Room
	Sender Guest
	First  bool
}

type Removal struct {
	Seq     int64
	Message ID
	Room    Room
}

type Store interface {
	Append(ctx context.Context, record Record) error
	// The newest limit messages of room since, oldest first.
	History(ctx context.Context, room Room, since time.Time, limit int) ([]Snapshot, error)
	// ErrNotKept for a message gone or never sent. A second report of a message by the same guest is the first.
	Report(ctx context.Context, report Report) (Reported, error)
	RemovalsAfter(ctx context.Context, seq int64) ([]Removal, error)
	// The messages sent before cutoff go, with their reports.
	DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

// Window is what a room shows: its newest size messages within the retention.
type Window struct {
	size      int
	retention time.Duration
}

func NewWindow(size int, retention time.Duration) Window {
	return Window{size: size, retention: retention}
}

func (w Window) Size() int { return w.size }

func (w Window) Since(now time.Time) time.Time {
	return now.Add(-w.retention)
}
