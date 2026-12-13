// Package lobbytx runs a command over lobbies in one transaction: it reads each under its row lock, keeps it, and tells
// its facts once the transaction committed.
package lobbytx

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Store interface {
	Lobby(ctx context.Context, id lobby.ID) (*lobby.Lobby, error)
	Save(ctx context.Context, l *lobby.Lobby) error
	Waiting(ctx context.Context, account lobby.AccountID) (lobby.ID, bool, error)
	Hold(ctx context.Context, ids ...lobby.ID) error
	Serialize(ctx context.Context, account lobby.AccountID) error
}

type Feed interface {
	Tell(facts ...lobby.Fact)
}

func New(db cppg.Conn, store Store, feed Feed) Runner {
	return Runner{db: db, store: store, feed: feed}
}

type Runner struct {
	db    cppg.Conn
	store Store
	feed  Feed
}

// Tx is one transaction: keep saves a lobby changed in it.
type Tx struct {
	store Store
	facts []lobby.Fact
}

func (t *Tx) Lobby(ctx context.Context, id lobby.ID) (*lobby.Lobby, error) {
	return t.store.Lobby(ctx, id) //nolint:wrapcheck // the store names the lobby.
}

func (t *Tx) Keep(ctx context.Context, l *lobby.Lobby) error {
	if err := t.store.Save(ctx, l); err != nil {
		return err //nolint:wrapcheck // the store names the lobby.
	}
	t.facts = append(t.facts, l.Facts()...)
	return nil
}

// Seat holds the account's turn, locks the lobby it waits in and the lobby to in the order of their ids, then takes it
// out of the one it waits in. Copied from Country Clicker's rooms: a player waits in one lobby at a time, and one who
// plays stays where it plays.
func (t *Tx) Seat(ctx context.Context, account lobby.AccountID, to lobby.ID, now time.Time) error {
	if err := t.store.Serialize(ctx, account); err != nil {
		return err //nolint:wrapcheck // the store names the account.
	}
	waiting, ok, err := t.store.Waiting(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the store names the account.
	}
	if !ok || waiting == to {
		return t.store.Hold(ctx, to) //nolint:wrapcheck // the store names the lobby.
	}
	if err := t.store.Hold(ctx, waiting, to); err != nil {
		return err //nolint:wrapcheck // the store names the lobbies.
	}
	before, err := t.store.Lobby(ctx, waiting)
	if err != nil {
		return err //nolint:wrapcheck // the store names the lobby.
	}
	if before.Snapshot().Phase.Over() || !before.Seats(account) {
		return nil
	}
	if before.Snapshot().Phase != lobby.PhaseOpen {
		return fmt.Errorf("%w: lobby %s", lobby.ErrBusy, waiting)
	}
	if err := before.Leave(account, now); err != nil {
		return fmt.Errorf("failed to take account %s out of lobby %s: %w", account, waiting, err)
	}
	return t.Keep(ctx, before)
}

// Run runs do in one transaction, and tells the facts of every lobby it kept once it committed.
func (r Runner) Run(ctx context.Context, do func(ctx context.Context, tx *Tx) error) error {
	tx := &Tx{store: r.store}
	if err := r.db.InTx(ctx, func(ctx context.Context) error { return do(ctx, tx) }); err != nil {
		return err //nolint:wrapcheck // do names what failed.
	}
	r.feed.Tell(tx.facts...)
	return nil
}

// Change reads the lobby under its lock, changes it and keeps it. A change that fails keeps nothing.
func (r Runner) Change(ctx context.Context, id lobby.ID, change func(l *lobby.Lobby) error) error {
	return r.Run(ctx, func(ctx context.Context, tx *Tx) error {
		l, err := tx.Lobby(ctx, id)
		if err != nil {
			return err
		}
		if err := change(l); err != nil {
			return err
		}
		return tx.Keep(ctx, l)
	})
}
