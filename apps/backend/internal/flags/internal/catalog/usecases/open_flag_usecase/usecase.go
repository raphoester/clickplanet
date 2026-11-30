package open_flag_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Gallery interface {
	Draw(ctx context.Context, id pictures.UploadID) (pictures.Picture, error)
	Discard(ctx context.Context, id pictures.UploadID) error
}

type Flags interface {
	Flags(ctx context.Context) ([]catalog.Flag, error)
	Save(ctx context.Context, flags ...catalog.Flag) error
	LockName(ctx context.Context, name catalog.Name) error
}

// Approvals is the names the approved submissions decided after a time hold for the flags they will open.
type Approvals interface {
	Reserved(ctx context.Context, after time.Time) ([]catalog.Name, error)
}

// Stores is what an opening reads and changes: the flags, and the names the approvals hold.
type Stores struct {
	Flags     Flags
	Approvals Approvals
}

type In struct {
	Name      string
	Upload    string
	Latitude  float64
	Longitude float64
	EndsAt    time.Time
}

const timeout = 30 * time.Second

func New(
	opening catalog.Opening, clock cptime.Clock, gallery Gallery, db cpatomic.Transactioner, stores Stores,
	outbox cpatomic.Outbox,
) *UseCase {
	return &UseCase{opening: opening, clock: clock, gallery: gallery, db: db, stores: stores, outbox: outbox}
}

type UseCase struct {
	opening catalog.Opening
	clock   cptime.Clock
	gallery Gallery
	db      cpatomic.Transactioner
	stores  Stores
	outbox  cpatomic.Outbox
}

func (u *UseCase) Execute(ctx context.Context, in In) (catalog.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	name, err := catalog.ParseName(in.Name)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	pin, err := catalog.ParsePin(in.Latitude, in.Longitude)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	upload, err := pictures.ParseUploadID(in.Upload)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	// Before the picture is public, and again under the name's lock as it is kept.
	if err := u.free(ctx, name); err != nil {
		return catalog.Snapshot{}, err
	}
	picture, err := u.gallery.Draw(ctx, upload)
	if err != nil {
		return catalog.Snapshot{}, fmt.Errorf("failed to draw the flag's picture: %w", err)
	}
	flag, err := u.opening.Open(name, picture, pin, in.EndsAt)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the opening names it.
	}

	// Never a flag the other modules are not told of, nor a fact of a flag not kept.
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		if err := u.stores.Flags.LockName(ctx, name); err != nil {
			return fmt.Errorf("failed to lock the name: %w", err)
		}
		if err := u.free(ctx, name); err != nil {
			return err
		}
		if err := u.stores.Flags.Save(ctx, flag); err != nil {
			return fmt.Errorf("failed to keep the flag: %w", err)
		}
		if err := u.outbox.Record(ctx, flag.Facts()...); err != nil {
			return fmt.Errorf("failed to record that the flag was opened: %w", err)
		}
		return nil
	}); err != nil {
		return catalog.Snapshot{}, fmt.Errorf("failed to open the flag %q: %w", name, err)
	}
	// The flag is open: a file left in the private folder harms nobody.
	_ = u.gallery.Discard(ctx, upload)
	return flag.TakeSnapshot(), nil
}

// free refuses a name another flag has, or an approval of the last 7 days holds for its flag.
func (u *UseCase) free(ctx context.Context, name catalog.Name) error {
	reserved, err := u.stores.Approvals.Reserved(ctx, submissions.ReservationCutoff(u.clock.Now()))
	if err != nil {
		return fmt.Errorf("failed to read the names the approvals hold: %w", err)
	}
	flags, err := u.stores.Flags.Flags(ctx)
	if err != nil {
		return fmt.Errorf("failed to read the flags' names: %w", err)
	}
	return catalog.NamesOf(flags, reserved...).Free(name, "") //nolint:wrapcheck // the names say which.
}
