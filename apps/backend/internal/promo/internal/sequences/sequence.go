// Package sequences is a player's way through a scenario: one row per account and scenario run, from the moment it
// started to the step it reached, and when and why it ended.
package sequences

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
)

type AccountID = accounts.AccountID

var (
	ErrInvalidSequence = errors.New("not a sequence")
	// One sequence of an entry runs at a time.
	ErrRunning = errors.New("a sequence of this account and scenario runs already")
)

type SequenceID uuid.UUID

func (id SequenceID) String() string { return uuid.UUID(id).String() }

type IDProvider interface {
	NewSequenceID() SequenceID
}

// EndReason is why a sequence ended.
type EndReason string

const (
	// Its last step went, or was skipped.
	Finished EndReason = "finished"
	// The audience no longer names it: every flag paid for, or taken.
	Left EndReason = "left"
	// The account said no to the marketing mails.
	OptedOut EndReason = "opted_out"
	// Its address bounced for good.
	Bounced EndReason = "bounced"
	// Its player asked the account deleted.
	Leaving EndReason = "leaving"
	// It waited on a step an edit of its scenario removed.
	StepRemoved EndReason = "step_removed"
)

// Entry is an account in a scenario: at most one sequence of an entry runs at a time.
type Entry struct {
	Account  AccountID
	Scenario scenarios.Name
}

type Sequence struct {
	id       SequenceID
	account  AccountID
	scenario scenarios.Name
	// The moment its first step's wait counts from: its oldest new item's, so a flag approved days ago is due at once.
	startedAt time.Time
	// When the round started it: no step is overdue before it.
	enteredAt time.Time
	// The step it waits on, 0 for the first.
	step int
	// The moment that step's wait counts from: the start, or the mail or the skip before it.
	waitsFrom time.Time
	endedAt   time.Time
	ended     EndReason
}

func Start(id SequenceID, account AccountID, scenario scenarios.Name, startedAt, enteredAt time.Time) Sequence {
	return Sequence{
		id: id, account: account, scenario: scenario, startedAt: startedAt, enteredAt: enteredAt, waitsFrom: startedAt,
	}
}

func (s Sequence) ID() SequenceID           { return s.id }
func (s Sequence) Account() AccountID       { return s.account }
func (s Sequence) Scenario() scenarios.Name { return s.scenario }
func (s Sequence) Entry() Entry             { return Entry{Account: s.account, Scenario: s.scenario} }
func (s Sequence) Step() int                { return s.step }
func (s Sequence) WaitsFrom() time.Time     { return s.waitsFrom }
func (s Sequence) EnteredAt() time.Time     { return s.enteredAt }
func (s Sequence) Running() bool            { return s.ended == "" }

// Moved on: the step it waited on went or was skipped at that moment, and it finishes with its scenario's last.
func (s Sequence) Moved(at time.Time, steps int) Sequence {
	s.step++
	s.waitsFrom = at
	if s.step >= steps {
		return s.Closed(Finished, at)
	}
	return s
}

// Closed for that reason at that moment. An ended sequence stays as it ended.
func (s Sequence) Closed(reason EndReason, at time.Time) Sequence {
	if !s.Running() {
		return s
	}
	s.ended, s.endedAt = reason, at
	return s
}

func (s Sequence) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: s.id, Account: s.account, Scenario: s.scenario, StartedAt: s.startedAt, EnteredAt: s.enteredAt,
		Step: s.step, WaitsFrom: s.waitsFrom, EndedAt: s.endedAt, Ended: s.ended,
	}
}

type Snapshot struct {
	ID        SequenceID
	Account   AccountID
	Scenario  scenarios.Name
	StartedAt time.Time
	EnteredAt time.Time
	Step      int
	WaitsFrom time.Time
	// Zero and empty while it runs.
	EndedAt time.Time
	Ended   EndReason
}

func (s Snapshot) Restore() (Sequence, error) {
	if s.ID == (SequenceID{}) || s.Account == (AccountID{}) || s.Scenario == "" || s.Step < 0 {
		return Sequence{}, fmt.Errorf("%w: %+v", ErrInvalidSequence, s)
	}
	if (s.Ended == "") != s.EndedAt.IsZero() {
		return Sequence{}, fmt.Errorf("%w: ended %q at %s", ErrInvalidSequence, s.Ended, s.EndedAt)
	}
	return Sequence{
		id: s.ID, account: s.Account, scenario: s.Scenario, startedAt: s.StartedAt, enteredAt: s.EnteredAt,
		step: s.Step, waitsFrom: s.WaitsFrom, endedAt: s.EndedAt, ended: s.Ended,
	}, nil
}

type Store interface {
	// Every sequence that runs, whatever its scenario.
	Running(ctx context.Context) ([]Sequence, error)
	// When the last sequence of each entry that ended, ended.
	LastEnded(ctx context.Context) (map[Entry]time.Time, error)
	// A new one, or the one of its id as it is now. ErrRunning for a new one whose entry has one running.
	Save(ctx context.Context, sequence Sequence) error
	Forget(ctx context.Context, account AccountID) error
}
