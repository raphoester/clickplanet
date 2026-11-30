package rename_flag_usecase

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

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

// Stores is what a rename reads and changes: the flags, and the names the approvals hold.
type Stores struct {
	Flags     Flags
	Approvals Approvals
}

type In struct {
	Flag string
	Name string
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

func (u *UseCase) Execute(ctx context.Context, in In) (catalog.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	id, err := catalog.ParseFlagID(in.Flag)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	name, err := catalog.ParseName(in.Name)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}

	var renamed catalog.Flag
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		flag, err := u.stores.Flags.Flag(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to read the flag: %w", err)
		}
		now := u.clock.Now()
		names, err := u.names(ctx, name, now)
		if err != nil {
			return err
		}
		if err := names.Free(name, id); err != nil {
			return err //nolint:wrapcheck // the names say which.
		}
		var fact proto.Message
		renamed, fact = flag.Renamed(name, now)
		if err := u.stores.Flags.Save(ctx, renamed); err != nil {
			return fmt.Errorf("failed to keep the flag: %w", err)
		}
		if err := u.outbox.Record(ctx, fact); err != nil {
			return fmt.Errorf("failed to record that the flag was renamed: %w", err)
		}
		return nil
	}); err != nil {
		return catalog.Snapshot{}, fmt.Errorf("failed to rename the flag %s: %w", id, err)
	}
	return renamed.TakeSnapshot(), nil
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
