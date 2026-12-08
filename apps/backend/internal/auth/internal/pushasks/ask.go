package pushasks

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/accounts"
)

type AskID uuid.UUID

type AccountID = accounts.AccountID

type Step string

const (
	StepShown Step = "shown"
	StepYes   Step = "yes"
	StepNo    Step = "no"
)

func (s Step) known() bool {
	switch s {
	case StepShown, StepYes, StepNo:
		return true
	default:
		return false
	}
}

func (s Step) answer() bool {
	return s == StepYes || s == StepNo
}

type Device string

const (
	DeviceAndroid Device = "android"
	DeviceIPhone  Device = "iphone"
	DeviceDesktop Device = "desktop"
	DeviceOther   Device = "other"
)

func (d Device) known() bool {
	switch d {
	case DeviceAndroid, DeviceIPhone, DeviceDesktop, DeviceOther:
		return true
	default:
		return false
	}
}

const maxShown = 2

var (
	ErrInvalidAsk    = errors.New("the push ask is invalid")
	ErrNotAskable    = errors.New("the account is not asked again")
	ErrNotAnswerable = errors.New("the account has no ask to answer")
)

// One step of the ask whether a player wants alerts on its phone: the card shown, or its yes or its no.
type Ask struct {
	id      AskID
	account AccountID
	step    Step
	device  Device
	at      time.Time
}

// The steps an account took, oldest first.
type Asked []Ask

// Never once answered, shown twice at most, and never twice on one UTC day: a card closed with no answer comes back
// once, on a later day.
func (a Asked) Shown(id AskID, account AccountID, device Device, now time.Time) (Ask, error) {
	shown := 0
	for _, ask := range a {
		switch {
		case ask.step.answer():
			return Ask{}, fmt.Errorf("%w: answered", ErrNotAskable)
		case sameDay(ask.at, now):
			return Ask{}, fmt.Errorf("%w: shown today", ErrNotAskable)
		}
		shown++
	}
	if shown >= maxShown {
		return Ask{}, fmt.Errorf("%w: shown %d times", ErrNotAskable, shown)
	}
	return newAsk(id, account, StepShown, device, now)
}

func (a Asked) Answered(id AskID, account AccountID, yes bool, device Device, now time.Time) (Ask, error) {
	if len(a) == 0 {
		return Ask{}, fmt.Errorf("%w: never shown", ErrNotAnswerable)
	}
	for _, ask := range a {
		if ask.step.answer() {
			return Ask{}, fmt.Errorf("%w: answered", ErrNotAnswerable)
		}
	}
	step := StepNo
	if yes {
		step = StepYes
	}
	return newAsk(id, account, step, device, now)
}

func sameDay(a, b time.Time) bool {
	return a.UTC().Truncate(24 * time.Hour).Equal(b.UTC().Truncate(24 * time.Hour))
}

func newAsk(id AskID, account AccountID, step Step, device Device, at time.Time) (Ask, error) {
	if account == (AccountID{}) {
		return Ask{}, fmt.Errorf("%w: no account", ErrInvalidAsk)
	}
	return Snapshot{ID: id, Account: account, Step: step, Device: device, At: at}.Restore()
}

// The step with nothing that says whose it was: the step, the device and the time stay.
func (a Ask) Anonymized() Ask {
	a.account = AccountID{}
	return a
}

func AllAnonymized(kept []Ask) []Ask {
	anonymized := make([]Ask, 0, len(kept))
	for _, ask := range kept {
		anonymized = append(anonymized, ask.Anonymized())
	}
	return anonymized
}

func (a Ask) TakeSnapshot() Snapshot {
	return Snapshot{ID: a.id, Account: a.account, Step: a.step, Device: a.device, At: a.at}
}

type Snapshot struct {
	ID AskID
	// Zero once the step is anonymized.
	Account AccountID
	Step    Step
	Device  Device
	At      time.Time
}

func (s Snapshot) Restore() (Ask, error) {
	switch {
	case s.ID == AskID{}:
		return Ask{}, fmt.Errorf("%w: no id", ErrInvalidAsk)
	case !s.Step.known():
		return Ask{}, fmt.Errorf("%w: unknown step %q", ErrInvalidAsk, string(s.Step))
	case !s.Device.known():
		return Ask{}, fmt.Errorf("%w: unknown device %q", ErrInvalidAsk, string(s.Device))
	case s.At.IsZero():
		return Ask{}, fmt.Errorf("%w: no time", ErrInvalidAsk)
	}
	return Ask{id: s.ID, account: s.Account, step: s.Step, device: s.Device, at: s.At}, nil
}

// A store finds steps and saves them. It holds no rule: what an account may do next is a method of Asked.
type Store interface {
	// A step saved again replaces itself. All of them, or none.
	Save(ctx context.Context, asks ...Ask) error
	// The steps that still name the account, oldest first, locked to the end of the transaction that reads them.
	Of(ctx context.Context, account AccountID) (Asked, error)
}

type IDProvider interface {
	NewID() (AskID, error)
}
