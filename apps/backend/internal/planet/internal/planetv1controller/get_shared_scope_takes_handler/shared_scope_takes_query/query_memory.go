package shared_scope_takes_query

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Ledger interface {
	ReplayEntries(see func(ledger.Entry))
}

type Grounds interface {
	GroundOf(id clicks.BoardID) (*clicks.Ground, error)
}

func NewMemoryQuery(ledger Ledger, grounds Grounds, kept time.Duration, clock cptime.Clock) *MemoryQuery {
	return &MemoryQuery{ledger: ledger, grounds: grounds, kept: kept, clock: clock}
}

type MemoryQuery struct {
	ledger  Ledger
	grounds Grounds
	kept    time.Duration
	clock   cptime.Clock
}

// Three passes over memory, each holding only what it keeps: the account's scopes, then the accounts on them, then their
// takes. Nothing is copied out of memory but the takes answered.
func (q *MemoryQuery) SharedScopeTakes(account ledger.AccountID) (*planetv1.GetSharedScopeTakesResponse, error) {
	until := q.clock.Now()
	since := until.Add(-q.kept)
	window := handsSince(since)

	scopes := cpcolls.NewSet[string]()
	if err := q.read(window, func(entry ledger.Entry) {
		if entry.Account == account.String() {
			scopes.Add(entry.Scope)
		}
	}); err != nil {
		return nil, err
	}

	accounts := cpcolls.NewSet(account.String())
	if err := q.read(window, func(entry ledger.Entry) {
		if scopes.Contains(entry.Scope) {
			accounts.Add(entry.Account)
		}
	}); err != nil {
		return nil, err
	}

	answer := &planetv1.GetSharedScopeTakesResponse{Since: timestamppb.New(since), Until: timestamppb.New(until)}
	boards := map[clicks.BoardID]string{}
	if err := q.read(window, func(entry ledger.Entry) {
		if !accounts.Contains(entry.Account) {
			return
		}
		answer.Takes = append(answer.Takes, &planetv1.ScopeTake{
			AccountId: entry.Account,
			At:        timestamppb.New(entry.At),
			TileId:    entry.Tile,
			CountryId: entry.Country,
			Scope:     entry.Scope,
			Board:     q.board(boards, entry.Stage.Board),
		})
	}); err != nil {
		return nil, err
	}

	return answer, nil
}

type filter func(entry ledger.Entry) (bool, error)

// A take with no account names nobody, and memory may keep a few minutes past the window until its next sweep.
func handsSince(since time.Time) filter {
	return func(entry ledger.Entry) (bool, error) {
		if entry.Account == "" || entry.At.Before(since) {
			return false, nil
		}
		return entry.ByHand()
	}
}

func (q *MemoryQuery) read(window filter, see func(ledger.Entry)) error {
	var failed error
	q.ledger.ReplayEntries(func(entry ledger.Entry) {
		if failed != nil {
			return
		}
		hand, err := window(entry)
		if err != nil {
			failed = err
			return
		}
		if hand {
			see(entry)
		}
	})
	if failed != nil {
		return fmt.Errorf("failed to read the ledger's memory: %w", failed)
	}
	return nil
}

func (q *MemoryQuery) board(names map[clicks.BoardID]string, id clicks.BoardID) string {
	name, ok := names[id]
	if !ok {
		if ground, err := q.grounds.GroundOf(id); err == nil {
			name = string(ground.Name())
		}
		names[id] = name
	}
	return name
}
