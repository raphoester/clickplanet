package approve_submission_usecase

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
	Release(ctx context.Context, key string, picture pictures.Picture) error
	Drop(ctx context.Context, key string) error
}

type Flags interface {
	Flags(ctx context.Context) ([]catalog.Flag, error)
	LockName(ctx context.Context, name catalog.Name) error
}

const timeout = 30 * time.Second

// Stores is what an approval reads and changes: the submission and the names the other approvals hold, and the flags
// whose names it may not take.
type Stores struct {
	Submissions submissions.Store
	Flags       Flags
}

func New(clock cptime.Clock, gallery Gallery, db cpatomic.Transactioner, stores Stores, outbox cpatomic.Outbox) *UseCase {
	return &UseCase{clock: clock, gallery: gallery, db: db, stores: stores, outbox: outbox}
}

type UseCase struct {
	clock   cptime.Clock
	gallery Gallery
	db      cpatomic.Transactioner
	stores  Stores
	outbox  cpatomic.Outbox
}

type In struct {
	Submission string
	// The operator moved its capital before the verdict.
	Moved     bool
	Latitude  float64
	Longitude float64
}

// Execute approves a submission that waits, unless a flag has its name or another approval holds it: checked before its
// picture is public, then again under the name's lock in the transaction that keeps it, so two approvals of one name
// never both keep theirs.
func (u *UseCase) Execute(ctx context.Context, in In) (submissions.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	id, err := submissions.ParseSubmissionID(in.Submission)
	if err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	waiting, err := u.stores.Submissions.Submission(ctx, id)
	if err != nil {
		return submissions.Snapshot{}, fmt.Errorf("failed to read the submission: %w", err)
	}
	approved, err := u.approval(ctx, waiting, in)
	if err != nil {
		return submissions.Snapshot{}, err
	}
	picture, err := approved.TakeSnapshot().Picture.Restore()
	if err != nil {
		return submissions.Snapshot{}, fmt.Errorf("the submission %s: %w", id, err)
	}
	if err := u.gallery.Release(ctx, id.PictureKey(), picture); err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the gallery names it.
	}
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		// The row first, then the name, as every change that takes both.
		waiting, err := u.stores.Submissions.Submission(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to read the submission: %w", err)
		}
		if err := u.stores.Flags.LockName(ctx, waiting.TakeSnapshot().Name); err != nil {
			return fmt.Errorf("failed to lock the name of %s: %w", id, err)
		}
		if approved, err = u.approval(ctx, waiting, in); err != nil {
			return err
		}
		if err := u.stores.Submissions.Save(ctx, approved); err != nil {
			return fmt.Errorf("failed to keep the approval of %s: %w", id, err)
		}
		if err := u.outbox.Record(ctx, approved.Facts()...); err != nil {
			return fmt.Errorf("failed to record the approval of %s: %w", id, err)
		}
		return nil
	}); err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the transaction named it.
	}
	// The picture is public: the private copy is no longer read.
	_ = u.gallery.Drop(ctx, id.PictureKey())
	return approved.TakeSnapshot(), nil
}

// approval is the submission approved, its capital where the operator moved it, unless a flag has its name or another
// approval of the last 7 days holds it.
func (u *UseCase) approval(ctx context.Context, waiting submissions.Submission, in In) (submissions.Submission, error) {
	if in.Moved {
		pin, err := catalog.ParsePin(in.Latitude, in.Longitude)
		if err != nil {
			return waiting, err //nolint:wrapcheck // the parse names it.
		}
		if waiting, err = waiting.Moved(pin); err != nil {
			return waiting, err //nolint:wrapcheck // the rule names it.
		}
	}
	now := u.clock.Now()
	reserved, err := u.stores.Submissions.Reserved(ctx, submissions.ReservationCutoff(now))
	if err != nil {
		return waiting, fmt.Errorf("failed to read the names the approvals hold: %w", err)
	}
	flags, err := u.stores.Flags.Flags(ctx)
	if err != nil {
		return waiting, fmt.Errorf("failed to read the flags' names: %w", err)
	}
	return waiting.Approved(catalog.NamesOf(flags, reserved...), now) //nolint:wrapcheck // the rule names it.
}
