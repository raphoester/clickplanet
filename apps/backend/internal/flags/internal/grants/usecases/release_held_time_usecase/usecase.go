package release_held_time_usecase

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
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

// Stores is what a release reads and changes: the time held, the submission it opens, and the flags.
type Stores struct {
	Grants      grants.Store
	Submissions submissions.Store
	Flags       Flags
}

func New(
	opening catalog.Opening, clock cptime.Clock, db cpatomic.Transactioner, stores Stores, outbox cpatomic.Outbox,
) *UseCase {
	return &UseCase{opening: opening, clock: clock, db: db, stores: stores, outbox: outbox}
}

type UseCase struct {
	opening catalog.Opening
	clock   cptime.Clock
	db      cpatomic.Transactioner
	stores  Stores
	outbox  cpatomic.Outbox
}

// Execute opens an approved submission's flag with the time paid while it waited, from now, and never before the time
// each payment keeps it open at least until. Time released is held no more: told again, it releases nothing. A payment
// the rules refuse (a name a flag took since the approval) is kept refused with why and told, and the submission stays
// approved: ErrRefused, with why.
func (u *UseCase) Execute(ctx context.Context, submission string) error {
	id, err := submissions.ParseSubmissionID(submission)
	if err != nil {
		return err //nolint:wrapcheck // the parse names it.
	}
	var refusals []error
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		var err error
		refusals, err = u.release(ctx, id)
		return err
	}); err != nil {
		return fmt.Errorf("failed to release the time held for %s: %w", id, err)
	}
	if len(refusals) > 0 {
		return fmt.Errorf("%w: the time held for %s: %w", grants.ErrRefused, id, errors.Join(refusals...))
	}
	return nil
}

// release grants each payment held, the first paid first, and is why the rules refused the ones they refused.
func (u *UseCase) release(ctx context.Context, id submissions.SubmissionID) ([]error, error) {
	approved, err := u.stores.Submissions.Submission(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to read the submission: %w", err)
	}
	held, err := u.stores.Grants.Held(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to read the time held: %w", err)
	}
	if len(held) == 0 {
		return nil, nil
	}
	// Its flag opens under its name: another change that gives it waits for this one.
	if err := u.stores.Flags.LockName(ctx, approved.TakeSnapshot().Name); err != nil {
		return nil, fmt.Errorf("failed to lock the submission's name: %w", err)
	}
	flags, err := u.stores.Flags.Flags(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read the flags' names: %w", err)
	}
	var flag catalog.Flag
	if opened, ok := approved.OpenedFlag(); ok {
		if flag, err = u.stores.Flags.Flag(ctx, opened); err != nil {
			return nil, fmt.Errorf("failed to read the submission's flag: %w", err)
		}
	}
	now := u.clock.Now()
	var facts []proto.Message
	var refusals []error
	// A payment's time went to the flag: the flag and the submission changed.
	changed := false
	kept := make([]grants.Grant, 0, len(held))
	for _, grant := range held {
		granted, released, extended, told, err := grant.Released(approved, flag, u.opening, catalog.NamesOf(flags), now)
		if grants.Refuses(err) {
			refused, fact := grant.Refused(err, now)
			kept, facts, refusals = append(kept, refused), append(facts, fact), append(refusals, err)
			continue
		}
		if err != nil {
			return nil, err //nolint:wrapcheck // the grant names it.
		}
		approved, flag, changed = released, extended, true
		kept, facts = append(kept, granted), append(facts, told...)
	}
	if changed {
		// The flag first: a grant names it.
		if err := u.stores.Flags.Save(ctx, flag); err != nil {
			return nil, fmt.Errorf("failed to keep the flag: %w", err)
		}
		if err := u.stores.Submissions.Save(ctx, approved); err != nil {
			return nil, fmt.Errorf("failed to keep the submission: %w", err)
		}
	}
	for _, grant := range kept {
		if err := u.stores.Grants.Save(ctx, grant); err != nil {
			return nil, fmt.Errorf("failed to keep the grant: %w", err)
		}
	}
	if err := u.outbox.Record(ctx, facts...); err != nil {
		return nil, fmt.Errorf("failed to record what the release told: %w", err)
	}
	return refusals, nil
}
