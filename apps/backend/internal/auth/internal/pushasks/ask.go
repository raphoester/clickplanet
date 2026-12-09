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
	// The browser's own prompt, after a yes: allowed or blocked.
	StepGranted Step = "granted"
	StepDenied  Step = "denied"
)

func (s Step) known() bool {
	switch s {
	case StepShown, StepYes, StepNo, StepGranted, StepDenied:
		return true
	default:
		return false
	}
}

func (s Step) answer() bool {
	return s == StepYes || s == StepNo
}

func (s Step) permission() bool {
	return s == StepGranted || s == StepDenied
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
	ErrNoYes         = errors.New("the account's last answer is no yes, or the browser's answer was told already")
)

// One step of the ask whether a player wants alerts on its phone: the card shown, its yes or its no, or the browser's
// prompt allowed or blocked. A re-ask's step is one of the single ask again of an account whose yes no browser answer
// followed.
type Ask struct {
	id      AskID
	account AccountID
	step    Step
	device  Device
	reask   bool
	at      time.Time
}

// The steps an account took, oldest first.
type Asked []Ask

// The first ask's steps, or the re-ask's.
func (a Asked) round(reask bool) Asked {
	var round Asked
	for _, ask := range a {
		if ask.reask == reask {
			round = append(round, ask)
		}
	}
	return round
}

func (a Asked) answer() (Step, bool) {
	for _, ask := range a {
		if ask.step.answer() {
			return ask.step, true
		}
	}
	return "", false
}

func (a Asked) permitted() bool {
	for _, ask := range a {
		if ask.step.permission() {
			return true
		}
	}
	return false
}

// The ask: never once answered, shown twice at most, and never twice on one UTC day, so a card closed with no answer
// comes back once, on a later day. The re-ask: an account that said yes, and whose browser never answered its prompt
// after (the fake door showed none), is shown the card once more, a single time, on a later UTC day than its last
// step, and only by a page that asks the browser's prompt after a yes.
func (a Asked) Shown(id AskID, account AccountID, device Device, prompts bool, now time.Time) (Ask, error) {
	if len(a.round(true)) > 0 {
		return Ask{}, fmt.Errorf("%w: asked again already", ErrNotAskable)
	}
	if answer, answered := a.answer(); answered {
		switch {
		case answer != StepYes:
			return Ask{}, fmt.Errorf("%w: answered no", ErrNotAskable)
		case !prompts:
			return Ask{}, fmt.Errorf("%w: the page asks no browser", ErrNotAskable)
		case a.permitted():
			return Ask{}, fmt.Errorf("%w: the browser answered", ErrNotAskable)
		case sameDay(a[len(a)-1].at, now):
			return Ask{}, fmt.Errorf("%w: answered today", ErrNotAskable)
		}
		return newAsk(id, account, StepShown, device, true, now)
	}
	for _, ask := range a {
		if sameDay(ask.at, now) {
			return Ask{}, fmt.Errorf("%w: shown today", ErrNotAskable)
		}
	}
	if len(a) >= maxShown {
		return Ask{}, fmt.Errorf("%w: shown %d times", ErrNotAskable, len(a))
	}
	return newAsk(id, account, StepShown, device, false, now)
}

// The answer to the card shown last: the re-ask's once it was shown.
func (a Asked) Answered(id AskID, account AccountID, yes bool, device Device, now time.Time) (Ask, error) {
	reask := len(a.round(true)) > 0
	round := a.round(reask)
	if len(round) == 0 {
		return Ask{}, fmt.Errorf("%w: never shown", ErrNotAnswerable)
	}
	if _, answered := round.answer(); answered {
		return Ask{}, fmt.Errorf("%w: answered", ErrNotAnswerable)
	}
	step := StepNo
	if yes {
		step = StepYes
	}
	return newAsk(id, account, step, device, reask, now)
}

// The browser's answer to its prompt, once, after the yes of the last card shown.
func (a Asked) Permitted(id AskID, account AccountID, granted bool, device Device, now time.Time) (Ask, error) {
	reask := len(a.round(true)) > 0
	round := a.round(reask)
	if answer, answered := round.answer(); !answered || answer != StepYes {
		return Ask{}, fmt.Errorf("%w: no yes", ErrNoYes)
	}
	if round.permitted() {
		return Ask{}, fmt.Errorf("%w: told already", ErrNoYes)
	}
	step := StepDenied
	if granted {
		step = StepGranted
	}
	return newAsk(id, account, step, device, reask, now)
}

func sameDay(a, b time.Time) bool {
	return a.UTC().Truncate(24 * time.Hour).Equal(b.UTC().Truncate(24 * time.Hour))
}

func newAsk(id AskID, account AccountID, step Step, device Device, reask bool, at time.Time) (Ask, error) {
	if account == (AccountID{}) {
		return Ask{}, fmt.Errorf("%w: no account", ErrInvalidAsk)
	}
	return Snapshot{ID: id, Account: account, Step: step, Device: device, Reask: reask, At: at}.Restore()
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
	return Snapshot{ID: a.id, Account: a.account, Step: a.step, Device: a.device, Reask: a.reask, At: a.at}
}

type Snapshot struct {
	ID AskID
	// Zero once the step is anonymized.
	Account AccountID
	Step    Step
	Device  Device
	Reask   bool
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
	return Ask{id: s.ID, account: s.Account, step: s.Step, device: s.Device, reask: s.Reask, at: s.At}, nil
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
