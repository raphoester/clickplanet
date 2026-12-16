package clashtx

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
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

type Outbox interface {
	Record(ctx context.Context, events ...proto.Message) error
}

func New(db cppg.Conn, store Store, feed Feed, outbox Outbox, clock cptime.Clock) Runner {
	return Runner{db: db, store: store, feed: feed, outbox: outbox, clock: clock}
}

type Runner struct {
	db     cppg.Conn
	store  Store
	feed   Feed
	outbox Outbox
	clock  cptime.Clock
}

type Tx struct {
	store  Store
	outbox Outbox
	clock  cptime.Clock
	facts  []clash.Fact
}

func (t *Tx) Clash(ctx context.Context, id clash.ID) (*clash.Clash, error) {
	return t.store.Clash(ctx, id) //nolint:wrapcheck // the store names the clash.
}

func (t *Tx) Keep(ctx context.Context, l *clash.Clash) error {
	if err := t.store.Save(ctx, l); err != nil {
		return err //nolint:wrapcheck // the store names the clash.
	}
	facts := l.Facts()
	if told := roomFacts(l.Snapshot(), facts, t.clock.Now()); len(told) > 0 {
		if err := t.outbox.Record(ctx, told...); err != nil {
			return fmt.Errorf("failed to tell clash %s's room what changed: %w", l.Snapshot().ID, err)
		}
	}
	t.facts = append(t.facts, facts...)
	return nil
}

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

func (r Runner) Run(ctx context.Context, do func(ctx context.Context, tx *Tx) error) error {
	tx := &Tx{store: r.store, outbox: r.outbox, clock: r.clock}
	if err := r.db.InTx(ctx, func(ctx context.Context) error { return do(ctx, tx) }); err != nil {
		return err //nolint:wrapcheck // do names what failed.
	}
	r.feed.Tell(tx.facts...)
	return nil
}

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
