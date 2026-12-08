package moves

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var (
	ErrNoOffer   = errors.New("no offer to move the tiles to this flag waits")
	ErrAnswered  = errors.New("the offer was answered already")
	ErrNoAccount = errors.New("only an account is offered a move")
)

type AccountID = cpsession.AccountID

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: %q", ErrNoAccount, value)
	}
	return AccountID(id), nil
}

type State string

const (
	// The account may move its tiles to the flag, or keep them: until it answers, it changes no tile.
	Waiting State = "waiting"
	Moved   State = "moved"
	Kept    State = "kept"
	// The account held no tile when the offer would have started: nothing to move, and no offer shown.
	Empty State = "empty"
)

// Offer is the one move of every tile an account holds to a flag it just held, once per account and flag: a payment
// that opened the flag, or claimed it.
type Offer struct {
	account   AccountID
	flag      string
	state     State
	decidedAt time.Time
}

// Offered is the offer of a flag the account now holds, unless one was made already: never twice for one flag.
func (o Offer) Offered(account AccountID, flag string, at time.Time) Offer {
	if o.state != "" {
		return o
	}
	return Offer{account: account, flag: flag, state: Waiting, decidedAt: at}
}

func (o Offer) MovedAt(at time.Time) (Offer, error) {
	return o.answered(Moved, at)
}

func (o Offer) KeptAt(at time.Time) (Offer, error) {
	return o.answered(Kept, at)
}

func (o Offer) EmptyAt(at time.Time) (Offer, error) {
	return o.answered(Empty, at)
}

func (o Offer) answered(state State, at time.Time) (Offer, error) {
	switch o.state {
	case Waiting:
		o.state, o.decidedAt = state, at
		return o, nil
	case "":
		return o, ErrNoOffer
	case Moved, Kept, Empty:
	}
	return o, fmt.Errorf("%w: %s", ErrAnswered, o.state)
}

// Of is true for the offer of this flag.
func (o Offer) Of(flag string) bool {
	return o.flag == flag
}

func (o Offer) TakeSnapshot() Snapshot {
	return Snapshot{Account: o.account, Flag: o.flag, State: o.state, DecidedAt: o.decidedAt}
}

// Snapshot is an offer as it is kept: the zero Snapshot is no offer.
type Snapshot struct {
	Account   AccountID
	Flag      string
	State     State
	DecidedAt time.Time
}

func (s Snapshot) Restore() (Offer, error) {
	switch s.State {
	case "", Waiting, Moved, Kept, Empty:
		return Offer{account: s.Account, flag: s.Flag, state: s.State, decidedAt: s.DecidedAt}, nil
	}
	return Offer{}, fmt.Errorf("the offer of %s to %s is %q, which is no state", s.Account, s.Flag, s.State)
}
