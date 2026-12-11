package judgements

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
)

type Submissions interface {
	Submission(ctx context.Context, id submissions.SubmissionID) (submissions.Submission, error)
}

type Pictures interface {
	Held(ctx context.Context, key string, picture pictures.Picture) ([]byte, error)
	Published(ctx context.Context, picture pictures.Picture) ([]byte, error)
}

type Flags interface {
	Flags(ctx context.Context) ([]catalog.Flag, error)
}

type Unjudged interface {
	Unjudged(ctx context.Context, limit int) ([]submissions.SubmissionID, error)
}

// Cases reads what the judge sees of a submission: the submission, its picture held in private, and the names of the
// flags in the game, open or closed at their end. A removed flag's place is free for a new flag.
type Cases struct {
	Judgements  Unjudged
	Submissions Submissions
	Pictures    Pictures
	Flags       Flags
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
	taken, err := c.taken(ctx, "")
	if err != nil {
		return Case{}, err
	}
	return Case{Submission: id, Name: kept.Name, Pin: kept.Pin, Picture: png, Taken: taken}, nil
}

func (c Cases) taken(ctx context.Context, own catalog.FlagID) ([]catalog.Name, error) {
	flags, err := c.Flags.Flags(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read the flags' names: %w", err)
	}
	taken := make([]catalog.Name, 0, len(flags))
	for _, flag := range flags {
		if kept := flag.TakeSnapshot(); kept.State != catalog.Removed && kept.ID != own {
			taken = append(taken, kept.Name)
		}
	}
	return taken, nil
}

// Past is a submission judged before, as the judge would see it now: its picture held in private, or public once its
// flag opened, and the flags in the game but its own. ErrPictureGone for a picture the bucket keeps no more.
func (c Cases) Past(ctx context.Context, id submissions.SubmissionID) (Case, error) {
	submission, err := c.Submissions.Submission(ctx, id)
	if err != nil {
		return Case{}, fmt.Errorf("failed to read the submission: %w", err)
	}
	kept := submission.TakeSnapshot()
	picture, err := kept.Picture.Restore()
	if err != nil {
		return Case{}, fmt.Errorf("the submission %s: %w", id, err)
	}
	var png []byte
	switch {
	case kept.Held:
		png, err = c.Pictures.Held(ctx, id.PictureKey(), picture)
	case kept.State == submissions.Approved, kept.State == submissions.Opened:
		png, err = c.Pictures.Published(ctx, picture)
	default:
		return Case{}, fmt.Errorf("%w: %s", ErrPictureGone, id)
	}
	if errors.Is(err, pictures.ErrUnknownHeld) {
		return Case{}, fmt.Errorf("%w: %w", ErrPictureGone, err)
	}
	if err != nil {
		return Case{}, err //nolint:wrapcheck // the gallery names it.
	}
	taken, err := c.taken(ctx, kept.Flag)
	if err != nil {
		return Case{}, err
	}
	return Case{Submission: id, Name: kept.Name, Pin: kept.Pin, Picture: png, Taken: taken}, nil
}
