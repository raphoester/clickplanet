// Package clashtx runs a command over clashes in one transaction: it reads each under its row lock, keeps it, and tells
// its facts once the transaction committed.
package clashtx

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Store interface {
	Clash(ctx context.Context, id clash.ID) (*clash.Clash, error)
	Save(ctx context.Context, l *clash.Clash) error
	Waiting(ctx context.Context, account clash.AccountID) (clash.ID, bool, error)
	Hold(ctx context.Context, ids ...clash.ID) error
	Serialize(ctx context.Context, account clash.AccountID) error
}

type Feed interface {
	Tell(facts ...clash.Fact)
}

func New(db cppg.Conn, store Store, feed Feed) Runner {
	return Runner{db: db, store: store, feed: feed}
}

type Runner struct {
	db    cppg.Conn
	store Store
	feed  Feed
}

// Tx is one transaction: keep saves a clash changed in it.
type Tx struct {
	store Store
	facts []clash.Fact
}

func (t *Tx) Clash(ctx context.Context, id clash.ID) (*clash.Clash, error) {
	return t.store.Clash(ctx, id) //nolint:wrapcheck // the store names the clash.
}

func (t *Tx) Keep(ctx context.Context, l *clash.Clash) error {
	if err := t.store.Save(ctx, l); err != nil {
		return err //nolint:wrapcheck // the store names the clash.
	}
	t.facts = append(t.facts, l.Facts()...)
	return nil
}

// Seat holds the account's turn, locks the clash it waits in and the clash to in the order of their ids, then takes it
// out of the one it waits in. Copied from Country Clicker's rooms: a player waits in one clash at a time, and one who
// plays stays where it plays.
func (t *Tx) Seat(ctx context.Context, account clash.AccountID, to clash.ID, now time.Time) error {
	if err := t.store.Serialize(ctx, account); err != nil {
		return err //nolint:wrapcheck // the store names the account.
	}
	waiting, ok, err := t.store.Waiting(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the store names the account.
	}
	if !ok || waiting == to {
		return t.store.Hold(ctx, to) //nolint:wrapcheck // the store names the clash.
	}
	if err := t.store.Hold(ctx, waiting, to); err != nil {
		return err //nolint:wrapcheck // the store names the clashes.
	}
	before, err := t.store.Clash(ctx, waiting)
	if err != nil {
		return err //nolint:wrapcheck // the store names the clash.
	}
	if before.Snapshot().Phase.Over() || !before.Seats(account) {
		return nil
	}
	if before.Snapshot().Phase != clash.PhaseOpen {
		return fmt.Errorf("%w: clash %s", clash.ErrBusy, waiting)
	}
	if err := before.Leave(account, now); err != nil {
		return fmt.Errorf("failed to take account %s out of clash %s: %w", account, waiting, err)
	}
	return t.Keep(ctx, before)
}

// Run runs do in one transaction, and tells the facts of every clash it kept once it committed.
func (r Runner) Run(ctx context.Context, do func(ctx context.Context, tx *Tx) error) error {
	tx := &Tx{store: r.store}
	if err := r.db.InTx(ctx, func(ctx context.Context) error { return do(ctx, tx) }); err != nil {
		return err //nolint:wrapcheck // do names what failed.
	}
	r.feed.Tell(tx.facts...)
	return nil
}

// Change reads the clash under its lock, changes it and keeps it. A change that fails keeps nothing.
func (r Runner) Change(ctx context.Context, id clash.ID, change func(l *clash.Clash) error) error {
	return r.Run(ctx, func(ctx context.Context, tx *Tx) error {
		l, err := tx.Clash(ctx, id)
		if err != nil {
			return err
		}
		if err := change(l); err != nil {
			return err
		}
		return tx.Keep(ctx, l)
	})
}
