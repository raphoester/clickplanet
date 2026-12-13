package stakes

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type ID = clicks.StakeID

type AccountID = cpsession.AccountID

var (
	ErrOff     = errors.New("stakes are switched off")
	ErrInvalid = errors.New("not a stake planet can keep")
	ErrClosed  = errors.New("the stake is closed")
)

const MostTiles = 1000

type Config struct {
	Enabled bool
}

type State int

const (
	Open State = iota + 1
	Released
	Settled
	Voided
)

type Bet struct {
	Account   AccountID
	Epicentre uint32
	Tiles     []uint32
}

type Stake struct {
	id        ID
	state     State
	bets      []Bet
	winner    string
	moved     int
	changedAt time.Time
}

type Snapshot struct {
	ID        ID
	State     State
	Bets      []Bet
	Winner    string
	Moved     int
	ChangedAt time.Time
}

func Opened(id ID, at time.Time) Stake {
	return Stake{id: id, state: Open, changedAt: at.UTC()}
}

func (s Snapshot) Restore() (Stake, error) {
	if s.ID == clicks.NoStake {
		return Stake{}, fmt.Errorf("%w: no id", ErrInvalid)
	}
	if s.State < Open || s.State > Voided {
		return Stake{}, fmt.Errorf("%w: state %d", ErrInvalid, s.State)
	}
	if (s.State == Settled) != (s.Winner != "") || s.Moved < 0 || (s.State != Settled && s.Moved != 0) {
		return Stake{}, fmt.Errorf("%w: stake %s %d won by %q with %d moved", ErrInvalid, s.ID, s.State, s.Winner, s.Moved)
	}
	for _, bet := range s.Bets {
		if bet.Account == cpsession.NoAccount || bet.Epicentre == 0 || len(bet.Tiles) > MostTiles {
			return Stake{}, fmt.Errorf("%w: a bet of stake %s", ErrInvalid, s.ID)
		}
	}
	return Stake{
		id: s.ID, state: s.State, bets: slices.Clone(s.Bets), winner: s.Winner, moved: s.Moved, changedAt: s.ChangedAt.UTC(),
	}, nil
}

func (s Stake) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: s.id, State: s.state, Bets: slices.Clone(s.bets), Winner: s.winner, Moved: s.moved, ChangedAt: s.changedAt,
	}
}

func (s Stake) Kept(account AccountID) (Bet, bool) {
	for _, bet := range s.bets {
		if bet.Account == account {
			return bet, true
		}
	}
	return Bet{}, false
}

func (s Stake) CheckBet(account AccountID, epicentre uint32, count int) error {
	if account == cpsession.NoAccount || epicentre == 0 || count < 0 || count > MostTiles {
		return fmt.Errorf("%w: a bet of %d tiles around tile %d, at most %d", ErrInvalid, count, epicentre, MostTiles)
	}
	if s.state != Open {
		return fmt.Errorf("%w: stake %s takes no bet", ErrClosed, s.id)
	}
	return nil
}

func (s Stake) Placed(bet Bet, at time.Time) Stake {
	s.bets = append(slices.Clone(s.bets), Bet{Account: bet.Account, Epicentre: bet.Epicentre, Tiles: slices.Clone(bet.Tiles)})
	s.changedAt = at.UTC()
	return s
}

func (s Stake) Released(at time.Time) (Stake, error) {
	switch s.state {
	case Released:
		return s, nil
	case Open:
		s.state, s.changedAt = Released, at.UTC()
		return s, nil
	case Settled, Voided:
		return s, fmt.Errorf("%w: stake %s cannot be released", ErrClosed, s.id)
	default:
		return s, fmt.Errorf("%w: state %d", ErrInvalid, s.state)
	}
}

func (s Stake) Settled(winner string, moved int, at time.Time) (Stake, error) {
	if s.state != Open {
		return s, fmt.Errorf("%w: stake %s cannot be settled", ErrClosed, s.id)
	}
	s.state, s.winner, s.moved, s.changedAt = Settled, winner, moved, at.UTC()
	return s, nil
}

func (s Stake) Voided(at time.Time) Stake {
	if s.state == Open {
		s.state, s.changedAt = Voided, at.UTC()
	}
	return s
}

func IDOf(value string) (ID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return clicks.NoStake, fmt.Errorf("%w: stake id %q", ErrInvalid, value)
	}
	return ID(id), nil
}

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return cpsession.NoAccount, fmt.Errorf("%w: account id %q", ErrInvalid, value)
	}
	return AccountID(id), nil
}
