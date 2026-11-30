package grant_time_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements"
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

func New(
	opening catalog.Opening, clock cptime.Clock, db cpatomic.Transactioner, stores Stores, outbox cpatomic.Outbox,
) *UseCase {
	return &UseCase{opening: opening, clock: clock, db: db, stores: stores, outbox: outbox}
}

type Judgements interface {
	Judgement(ctx context.Context, submission submissions.SubmissionID) (judgements.Judgement, error)
}

// Stores is what a grant reads and changes: the grant, the submission it may open and the judge's judgement of it, and
// the flags.
type Stores struct {
	Grants      grants.Store
	Submissions submissions.Store
	Judgements  Judgements
	Flags       Flags
}

type UseCase struct {
	opening catalog.Opening
	clock   cptime.Clock
	db      cpatomic.Transactioner
	stores  Stores
	outbox  cpatomic.Outbox
}

// Execute grants a payment's time once, and answers the same every time it is asked: granted or held, nil; taken back
// before it was heard, nil, and nothing granted; refused, ErrRefused with the why it was refused with. One the rules
// refuse is kept refused with why, and told.
func (u *UseCase) Execute(ctx context.Context, paid grants.Paid) error {
	var refusal error
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		grant, err := u.stores.Grants.Grant(ctx, paid.Grant)
		if err != nil {
			return fmt.Errorf("failed to read the grant: %w", err)
		}
		if grant.Heard() {
			refusal = grant.RefusalError()
			return nil
		}
		granted, facts, err := u.grant(ctx, grant, paid)
		if grants.Refuses(err) {
			refused, told := grant.Refused(err, u.clock.Now())
			granted, facts, refusal = refused, []proto.Message{told}, grants.RefusalOf(paid.Grant, err)
		} else if err != nil {
			return err
		}
		if err := u.stores.Grants.Save(ctx, granted); err != nil {
			return fmt.Errorf("failed to keep the grant: %w", err)
		}
		if err := u.outbox.Record(ctx, facts...); err != nil {
			return fmt.Errorf("failed to record what the grant told: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to grant the time of %s: %w", paid.Grant, err)
	}
	return refusal
}

func (u *UseCase) grant(ctx context.Context, grant grants.Grant, paid grants.Paid) (grants.Grant, []proto.Message, error) {
	now := u.clock.Now()
	if id, ok := paid.Target.Flag(); ok {
		flag, err := u.stores.Flags.Flag(ctx, id)
		if err != nil {
			return grant, nil, fmt.Errorf("failed to read the flag: %w", err)
		}
		granted, extended, facts, err := grant.ToFlag(flag, paid, now)
		if err != nil {
			return grant, nil, err //nolint:wrapcheck // the grant names it.
		}
		if err := u.stores.Flags.Save(ctx, extended); err != nil {
			return grant, nil, fmt.Errorf("failed to keep the flag: %w", err)
		}
		return granted, facts, nil
	}

	id, _ := paid.Target.Submission()
	submission, err := u.stores.Submissions.Submission(ctx, id)
	if err != nil {
		return grant, nil, fmt.Errorf("failed to read the submission: %w", err)
	}
	var flag catalog.Flag
	if opened, ok := submission.OpenedFlag(); ok {
		if flag, err = u.stores.Flags.Flag(ctx, opened); err != nil {
			return grant, nil, fmt.Errorf("failed to read the submission's flag: %w", err)
		}
	}
	// An approved submission's flag opens under its name: another change that gives it waits for this one.
	if err := u.stores.Flags.LockName(ctx, submission.TakeSnapshot().Name); err != nil {
		return grant, nil, fmt.Errorf("failed to lock the submission's name: %w", err)
	}
	flags, err := u.stores.Flags.Flags(ctx)
	if err != nil {
		return grant, nil, fmt.Errorf("failed to read the flags' names: %w", err)
	}
	granted, submission, flag, facts, err := grant.ToSubmission(
		submission, flag, u.opening, catalog.NamesOf(flags), paid, now)
	if err != nil {
		return grant, nil, err //nolint:wrapcheck // the grant names it.
	}
	if _, ok := granted.GrantedFlag(); !ok {
		told, err := u.held(ctx, id, submission, now)
		return granted, append(facts, told...), err
	}
	if err := u.stores.Flags.Save(ctx, flag); err != nil {
		return grant, nil, fmt.Errorf("failed to keep the flag: %w", err)
	}
	if err := u.stores.Submissions.Save(ctx, submission); err != nil {
		return grant, nil, fmt.Errorf("failed to keep the submission: %w", err)
	}
	return granted, facts, nil
}

// What the time held for a waiting submission tells: one the judge left unsure waits on the operator now. One not
// judged yet tells it at its judgement.
func (u *UseCase) held(
	ctx context.Context, id submissions.SubmissionID, submission submissions.Submission, now time.Time,
) ([]proto.Message, error) {
	judged, err := u.stores.Judgements.Judgement(ctx, id)
	if errors.Is(err, judgements.ErrUnjudged) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the judgement: %w", err)
	}
	return judged.Facts(submission, now), nil
}
