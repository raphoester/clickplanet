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
}

const timeout = 30 * time.Second

// Stores is what an approval reads and changes: the submission, and the flags whose names it may not take.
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
	ReversedRejection bool

	Submission string
	// The operator moved its capital before the verdict.
	Moved     bool
	Latitude  float64
	Longitude float64
}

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
	before := waiting.TakeSnapshot()
	if in.ReversedRejection {
		if waiting, err = waiting.Reconsidered(); err != nil {
			return submissions.Snapshot{}, fmt.Errorf("reconsider rejection: %w", err)
		}
	}
	if in.Moved {
		pin, err := catalog.ParsePin(in.Latitude, in.Longitude)
		if err != nil {
			return submissions.Snapshot{}, err //nolint:wrapcheck // the parse names it.
		}
		if waiting, err = waiting.Moved(pin); err != nil {
			return submissions.Snapshot{}, err //nolint:wrapcheck // the rule names it.
		}
	}
	flags, err := u.stores.Flags.Flags(ctx)
	if err != nil {
		return submissions.Snapshot{}, fmt.Errorf("failed to read the flags' names: %w", err)
	}
	approved, err := waiting.Approved(catalog.NamesOf(flags), u.clock.Now())
	if err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the rule names it.
	}
	kept := approved.TakeSnapshot()
	picture, err := kept.Picture.Restore()
	if err != nil {
		return submissions.Snapshot{}, fmt.Errorf("the submission %s: %w", id, err)
	}
	if err := u.gallery.Release(ctx, id.PictureKey(), picture); err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the gallery names it.
	}
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		current, err := u.stores.Submissions.Submission(ctx, id)
		if err != nil {
			return fmt.Errorf("check submission after picture release: %w", err)
		}
		if row := current.TakeSnapshot(); row.State != before.State || !row.DecidedAt.Equal(before.DecidedAt) {
			return submissions.ErrDecided
		}
		if err := u.stores.Submissions.Save(ctx, approved); err != nil {
			return fmt.Errorf("failed to keep the approval of %s: %w", id, err)
		}
		if err := u.outbox.Record(ctx, approved.Approval(in.ReversedRejection)); err != nil {
			return fmt.Errorf("failed to record the approval of %s: %w", id, err)
		}
		return nil
	}); err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the transaction named it.
	}
	if !in.ReversedRejection {
		u.DropPrivatePicture(ctx, id)
	}
	return kept, nil
}

func (u *UseCase) DropPrivatePicture(ctx context.Context, id submissions.SubmissionID) {
	_ = u.gallery.Drop(ctx, id.PictureKey())
}
