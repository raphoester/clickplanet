package close_flag_usecase

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Flags interface {
	Flag(ctx context.Context, id catalog.FlagID) (catalog.Flag, error)
	Save(ctx context.Context, flags ...catalog.Flag) error
}

type In struct {
	Flag string
	Note string
}

const timeout = 5 * time.Second

func New(clock cptime.Clock, db cpatomic.Transactioner, flags Flags, submitted submissions.Store, outbox cpatomic.Outbox) *UseCase {
	return &UseCase{clock: clock, db: db, flags: flags, submitted: submitted, outbox: outbox}
}

type UseCase struct {
	clock     cptime.Clock
	db        cpatomic.Transactioner
	flags     Flags
	submitted submissions.Store
	outbox    cpatomic.Outbox
}

// Execute removes the flag for good, open or closed at its end: closed again for the other modules, so the pages hear
// it removed.
func (u *UseCase) Execute(ctx context.Context, in In) (catalog.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	id, err := catalog.ParseFlagID(in.Flag)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	note, err := catalog.ParseNote(in.Note)
	if err != nil {
		return catalog.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}

	var removed catalog.Flag
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		flag, err := u.flags.Flag(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to read the flag: %w", err)
		}
		removed, err = flag.Removed(note, u.clock.Now())
		if err != nil {
			return err //nolint:wrapcheck // the flag names it.
		}
		if err := u.flags.Save(ctx, removed); err != nil {
			return fmt.Errorf("failed to keep the flag: %w", err)
		}
		opened, err := u.submitted.Opened(ctx, id)
		if err != nil {
			return fmt.Errorf("read submissions that opened %s: %w", id, err)
		}
		removal := &flagsv1.FlagRemoved{Flag: id.String(), RemovedAt: timestamppb.New(removed.TakeSnapshot().DecidedAt)}
		for _, submission := range opened {
			removal.SubmissionIds = append(removal.SubmissionIds, submission.TakeSnapshot().ID.String())
		}
		if err := u.outbox.Record(ctx, append(removed.Facts(), removal)...); err != nil {
			return fmt.Errorf("failed to record that the flag was removed: %w", err)
		}
		return nil
	}); err != nil {
		return catalog.Snapshot{}, fmt.Errorf("failed to remove the flag %s: %w", id, err)
	}
	return removed.TakeSnapshot(), nil
}
