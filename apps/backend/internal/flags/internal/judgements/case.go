package judgements

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Submissions interface {
	Submission(ctx context.Context, id submissions.SubmissionID) (submissions.Submission, error)
	Reserved(ctx context.Context, after time.Time) ([]catalog.Name, error)
}

type Pictures interface {
	Held(ctx context.Context, key string, picture pictures.Picture) ([]byte, error)
}

type Flags interface {
	Flags(ctx context.Context) ([]catalog.Flag, error)
}

type Unjudged interface {
	Unjudged(ctx context.Context, limit int) ([]submissions.SubmissionID, error)
}

// Cases reads what the judge sees of a submission: the submission, its picture held in private, and the names of the
// flags in the game, open or closed at their end, with those the approvals of the last 7 days hold for the flags they
// will open. A removed flag's place is free for a new flag.
type Cases struct {
	Judgements  Unjudged
	Submissions Submissions
	Pictures    Pictures
	Flags       Flags
	// When an approval's hold on its name ends is read against it.
	Clock cptime.Clock
}

// Unjudged is the submissions that wait with no judgement, the first sent first, at most limit.
func (c Cases) Unjudged(ctx context.Context, limit int) ([]submissions.SubmissionID, error) {
	unjudged, err := c.Judgements.Unjudged(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list the submissions to judge: %w", err)
	}
	return unjudged, nil
}

func (c Cases) Case(ctx context.Context, id submissions.SubmissionID) (Case, error) {
	submission, err := c.Submissions.Submission(ctx, id)
	if err != nil {
		return Case{}, fmt.Errorf("failed to read the submission: %w", err)
	}
	if !submission.Waiting() {
		return Case{}, fmt.Errorf("%w: %s", ErrNotWaiting, id)
	}
	kept := submission.TakeSnapshot()
	picture, err := kept.Picture.Restore()
	if err != nil {
		return Case{}, fmt.Errorf("the submission %s: %w", id, err)
	}
	png, err := c.Pictures.Held(ctx, id.PictureKey(), picture)
	if err != nil {
		return Case{}, err //nolint:wrapcheck // the gallery names it.
	}
	flags, err := c.Flags.Flags(ctx)
	if err != nil {
		return Case{}, fmt.Errorf("failed to read the flags' names: %w", err)
	}
	reserved, err := c.Submissions.Reserved(ctx, submissions.ReservationCutoff(c.Clock.Now()))
	if err != nil {
		return Case{}, fmt.Errorf("failed to read the names the approvals hold: %w", err)
	}
	return Case{Name: kept.Name, Pin: kept.Pin, Picture: png, Taken: takenOf(flags, reserved)}, nil
}

// takenOf is each name once, whatever its case: the flags' first, then the approvals' no flag has.
func takenOf(flags []catalog.Flag, reserved []catalog.Name) []catalog.Name {
	taken := make([]catalog.Name, 0, len(flags)+len(reserved))
	listed := cpcolls.NewSetWithCapacity[string](len(flags) + len(reserved))
	for _, flag := range flags {
		if kept := flag.TakeSnapshot(); kept.State != catalog.Removed {
			taken = append(taken, kept.Name)
			listed.Add(strings.ToLower(kept.Name.String()))
		}
	}
	for _, name := range reserved {
		if key := strings.ToLower(name.String()); !listed.Contains(key) {
			taken = append(taken, name)
			listed.Add(key)
		}
	}
	return taken
}
