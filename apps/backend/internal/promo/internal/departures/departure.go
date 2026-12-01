package departures

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
)

type AccountID = accounts.AccountID

var ErrNoTime = errors.New("the decision says no time")

// An account its player asked to delete gets no marketing mail until player forgets it, or it returns.
type Departure struct {
	leaving   bool
	decidedAt time.Time
}

type Decision struct {
	leaving bool
	at      time.Time
}

func Leaves(at time.Time) Decision {
	return Decision{leaving: true, at: at}
}

func Returns(at time.Time) Decision {
	return Decision{at: at}
}

func (d Decision) TimeError() error {
	if d.at.IsZero() {
		return ErrNoTime
	}
	return nil
}

// Only a later decision changes a departure: player tells a leaving and a return on two streams, which may come in
// either order, and either may come twice.
func (d Departure) Decided(decision Decision) Departure {
	if !decision.at.After(d.decidedAt) {
		return d
	}
	return Departure{leaving: decision.leaving, decidedAt: decision.at}
}

func (d Departure) TakeSnapshot() Snapshot {
	return Snapshot{Leaving: d.leaving, DecidedAt: d.decidedAt}
}

type Snapshot struct {
	Leaving   bool
	DecidedAt time.Time
}

func (s Snapshot) Restore() Departure {
	return Departure{leaving: s.Leaving, decidedAt: s.DecidedAt}
}

type Store interface {
	Change(ctx context.Context, account AccountID, change func(Departure) Departure) error
	// The accounts among those asked that are leaving, by the latest decision kept, once each.
	Leaving(ctx context.Context, accounts []AccountID) ([]AccountID, error)
	Forget(ctx context.Context, account AccountID) error
}

// Leavers is who is leaving among a page of accounts, for the marketing mails, which go to none of them.
type Leavers interface {
	Leaving(ctx context.Context, accounts []AccountID) ([]AccountID, error)
}

// Either is leaving when one of them says so: promo's own record of player's facts, and player asked at the send,
// which knows the accounts asked deleted before promo heard player's streams.
func Either(heard, asked Leavers) Leavers {
	return either{heard: heard, asked: asked}
}

type either struct {
	heard, asked Leavers
}

func (e either) Leaving(ctx context.Context, accounts []AccountID) ([]AccountID, error) {
	if len(accounts) == 0 {
		return nil, nil
	}
	heard, err := e.heard.Leaving(ctx, accounts)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store names it.
	}
	asked, err := e.asked.Leaving(ctx, accounts)
	if err != nil {
		return nil, err //nolint:wrapcheck // the adapter names it.
	}
	both := slices.Concat(heard, asked)
	slices.SortFunc(both, func(a, b AccountID) int { return strings.Compare(a.String(), b.String()) })
	return slices.Compact(both), nil
}
