// Package reverts keeps each revert an operator asks, from the ask to its end: RevertPlayer keeps it and answers at
// once, and a runner gives the tiles back in the background, one revert at a time, since each reads the season's whole
// ledger.
package reverts

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

var (
	ErrNoRevert   = errors.New("no such revert")
	ErrNotWaiting = errors.New("the revert waits no more")
	ErrNotRunning = errors.New("the revert does not run")
)

type ID uuid.UUID

func (id ID) String() string { return uuid.UUID(id).String() }

type IDProvider interface {
	NewID() (ID, error)
}

type AccountID = cpsession.AccountID

type State string

const (
	// It waits its turn, or the world's map while an arena plays. A server stopped while it ran puts it back here.
	Waiting State = "waiting"
	Running State = "running"
	Done    State = "done"
	// An error stopped it before it forgot the takes: it never runs again on its own.
	Failed State = "failed"
	// The server died while it ran: it never runs again on its own, since it may be what killed the server.
	Stopped State = "stopped"
)

// Operator is who asked: the operator's account, and the app it connected ("Claude"), empty for its own page. Nobody
// for a call on the console listener, which has no gate.
type Operator struct {
	account AccountID
	client  string
}

func OperatorOf(account AccountID, client string) Operator {
	return Operator{account: account, client: client}
}

func (o Operator) Account() AccountID { return o.account }

func (o Operator) Client() string { return o.client }

// Counts is what a revert found and gave back: the tiles of the map in play the caller's takes changed (touched), those
// that still show them (held), those given back (restored), and the shields given back with them.
type Counts struct {
	Touched  int
	Held     int
	Restored int
	Shields  int
}

type Revert struct {
	id        ID
	caller    ledger.Caller
	dryRun    bool
	by        Operator
	state     State
	askedAt   time.Time
	changedAt time.Time
	counts    Counts
}

func Asked(id ID, caller ledger.Caller, dryRun bool, by Operator, at time.Time) Revert {
	return Revert{id: id, caller: caller, dryRun: dryRun, by: by, state: Waiting, askedAt: at, changedAt: at}
}

// Taken is the revert as the runner takes it: running, unless it ran already, when the server that ran it died.
func (r Revert) Taken(at time.Time) (Revert, error) {
	switch r.state {
	case Waiting:
		r.state, r.changedAt = Running, at
		return r, nil
	case Running:
		r.state, r.changedAt = Stopped, at
		return r, nil
	case Done, Failed, Stopped:
	}
	return r, fmt.Errorf("%w: %s is %s", ErrNotWaiting, r.id, r.state)
}

func (r Revert) Running() bool {
	return r.state == Running
}

func (r Revert) Done(counts Counts, at time.Time) (Revert, error) {
	return r.ended(Done, counts, at)
}

// Failed keeps what it gave back before the error.
func (r Revert) Failed(counts Counts, at time.Time) (Revert, error) {
	return r.ended(Failed, counts, at)
}

// Interrupted is a revert the server stopped as it ran: it waits again, to run from the start at the next boot.
func (r Revert) Interrupted(at time.Time) (Revert, error) {
	return r.ended(Waiting, Counts{}, at)
}

func (r Revert) ended(state State, counts Counts, at time.Time) (Revert, error) {
	if r.state != Running {
		return r, fmt.Errorf("%w: %s is %s", ErrNotRunning, r.id, r.state)
	}
	r.state, r.counts, r.changedAt = state, counts, at
	return r, nil
}

func (r Revert) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: r.id, Caller: r.caller, DryRun: r.dryRun, By: r.by, State: r.state,
		AskedAt: r.askedAt, ChangedAt: r.changedAt, Counts: r.counts,
	}
}

// Snapshot is a revert as it is kept. Its caller is the zero Caller once it names nobody: the account deleted, or the
// address past the ledger's retention.
type Snapshot struct {
	ID        ID
	Caller    ledger.Caller
	DryRun    bool
	By        Operator
	State     State
	AskedAt   time.Time
	ChangedAt time.Time
	Counts    Counts
}

func (s Snapshot) Restore() (Revert, error) {
	if s.Caller.Scope != "" && s.Caller.Account != "" {
		return Revert{}, fmt.Errorf("the revert %s names a scope and an account", s.ID)
	}
	switch s.State {
	case Waiting, Running, Done, Failed, Stopped:
		return Revert{
			id: s.ID, caller: s.Caller, dryRun: s.DryRun, by: s.By, state: s.State,
			askedAt: s.AskedAt, changedAt: s.ChangedAt, counts: s.Counts,
		}, nil
	}
	return Revert{}, fmt.Errorf("the revert %s is %q, which is no state", s.ID, s.State)
}
