package push

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
)

type SendID uuid.UUID

func SendIDOf(value string) (SendID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return SendID{}, fmt.Errorf("%w: %q", ErrInvalidSend, value)
	}
	return SendID(id), nil
}

func (id SendID) String() string { return uuid.UUID(id).String() }

var (
	ErrInvalidSend = errors.New("the push send is invalid")
	ErrNoSend      = errors.New("no push send has this id")
)

// One attack alert the push service took for one browser, and the first tap on it.
type Send struct {
	id       SendID
	account  AccountID
	device   Device
	ping     pings.PingID
	sentAt   time.Time
	openedAt time.Time
}

// True the first time: a second tap keeps the first.
func (s *Send) Open(now time.Time) bool {
	if !s.openedAt.IsZero() {
		return false
	}
	s.openedAt = now
	return true
}

// The send with nothing that says whose it was.
func (s Send) Anonymized() Send {
	s.account = AccountID{}
	return s
}

type SendSnapshot struct {
	ID SendID
	// Zero once anonymized.
	Account AccountID
	Device  Device
	Ping    pings.PingID
	SentAt  time.Time
	// Zero: never tapped.
	OpenedAt time.Time
}

func (s Send) TakeSnapshot() SendSnapshot {
	return SendSnapshot{ID: s.id, Account: s.account, Device: s.device, Ping: s.ping, SentAt: s.sentAt, OpenedAt: s.openedAt}
}

func (s SendSnapshot) Restore() (Send, error) {
	switch {
	case s.ID == SendID{}:
		return Send{}, fmt.Errorf("%w: no id", ErrInvalidSend)
	case s.Ping == pings.PingID{}:
		return Send{}, fmt.Errorf("%w: no ping", ErrInvalidSend)
	case !s.Device.known():
		return Send{}, fmt.Errorf("%w: unknown device %q", ErrInvalidSend, string(s.Device))
	case s.SentAt.IsZero():
		return Send{}, fmt.Errorf("%w: no time", ErrInvalidSend)
	}
	return Send{id: s.ID, account: s.Account, device: s.Device, ping: s.Ping, sentAt: s.SentAt, openedAt: s.OpenedAt}, nil
}

type SendStore interface {
	// A send saved again replaces itself.
	SaveSends(ctx context.Context, sends ...Send) error
	SendOf(ctx context.Context, id SendID) (Send, error)
	SendsOf(ctx context.Context, account AccountID) ([]Send, error)
}
