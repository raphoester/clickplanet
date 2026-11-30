package add_time_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Flags interface {
	Flag(ctx context.Context, id catalog.FlagID) (catalog.Flag, error)
	Flags(ctx context.Context) ([]catalog.Flag, error)
	Save(ctx context.Context, flags ...catalog.Flag) error
	LockName(ctx context.Context, name catalog.Name) error
}

// Approvals is the names the approved submissions decided after a time hold for the flags they will open.
type Approvals interface {
	Reserved(ctx context.Context, after time.Time) ([]catalog.Name, error)
}

// Stores is what an addition of time reads and changes: the flags, and the names the approvals hold.
type Stores struct {
	Flags     Flags
	Approvals Approvals
}

type In struct {
	Flag string
	Days uint32
}

const timeout = 5 * time.Second

func New(clock cptime.Clock, db cpatomic.Transactioner, stores Stores, outbox cpatomic.Outbox) *UseCase {
	return &UseCase{clock: clock, db: db, stores: stores, outbox: outbox}
}

type UseCase struct {
	clock  cptime.Clock
	db     cpatomic.Transactioner
	stores Stores
	outbox cpatomic.Outbox
}

// A flag that comes back is told opened again: the time added to an open one changes nothing the others know. A removed
// one comes back only while no new flag took its name, and no approved submission holds it.
func (u *UseCase) Execute(ctx context.Context, in In) (catalog.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	id, err := catalog.ParseFlagID(in.Flag)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	days, err := catalog.ParseDays(in.Days)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}

	var added catalog.Flag
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		flag, err := u.stores.Flags.Flag(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to read the flag: %w", err)
		}
		// A removed flag that comes back takes its name again.
		now := u.clock.Now()
		names, err := u.names(ctx, flag.TakeSnapshot().Name, now)
		if err != nil {
			return err
		}
		added, err = flag.TimeAdded(days, names, now)
		if err != nil {
			return err //nolint:wrapcheck // the flag names it.
		}
		if err := u.stores.Flags.Save(ctx, added); err != nil {
			return fmt.Errorf("failed to keep the flag: %w", err)
		}
		if flag.TakeSnapshot().State == added.TakeSnapshot().State {
			return nil
		}
		if err := u.outbox.Record(ctx, added.Facts()...); err != nil {
			return fmt.Errorf("failed to record that the flag came back: %w", err)
		}
		return nil
	}); err != nil {
		return catalog.Snapshot{}, fmt.Errorf("failed to add time to the flag %s: %w", id, err)
	}
	return added.TakeSnapshot(), nil
}

// names is every name a flag has, and those the approvals of the last 7 days hold for their flags, once the name the
// change gives is locked: another change that gives it reads them once this one committed.
func (u *UseCase) names(ctx context.Context, name catalog.Name, now time.Time) (catalog.Names, error) {
	if err := u.stores.Flags.LockName(ctx, name); err != nil {
		return catalog.Names{}, fmt.Errorf("failed to lock the name: %w", err)
	}
	reserved, err := u.stores.Approvals.Reserved(ctx, submissions.ReservationCutoff(now))
	if err != nil {
		return catalog.Names{}, fmt.Errorf("failed to read the names the approvals hold: %w", err)
	}
	flags, err := u.stores.Flags.Flags(ctx)
	if err != nil {
		return catalog.Names{}, fmt.Errorf("failed to read the flags' names: %w", err)
	}
	return catalog.NamesOf(flags, reserved...), nil
}
