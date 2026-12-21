package delete_rejected_picture_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Gallery interface {
	Drop(ctx context.Context, key string) error
}

type In struct {
	Submission string
}

func New(db cpatomic.Transactioner, store submissions.Store, gallery Gallery) *UseCase {
	return &UseCase{db: db, store: store, gallery: gallery}
}

// UseCase deletes one rejected picture for good, at the operator's word: one that is unlawful to keep.
type UseCase struct {
	db      cpatomic.Transactioner
	store   submissions.Store
	gallery Gallery
}

func (u *UseCase) Execute(ctx context.Context, in In) (submissions.Snapshot, error) {
	id, err := submissions.ParseSubmissionID(in.Submission)
	if err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the parse names it.
	}
	var result submissions.Snapshot
	err = u.db.InTx(ctx, func(ctx context.Context) error {
		deleted, err := u.deletePicture(ctx, id)
		result = deleted
		return err
	})
	if err != nil {
		return submissions.Snapshot{}, fmt.Errorf("delete rejected picture: %w", err)
	}
	return result, nil
}

func (u *UseCase) deletePicture(ctx context.Context, id submissions.SubmissionID) (submissions.Snapshot, error) {
	submission, err := u.store.Submission(ctx, id)
	if err != nil {
		return submissions.Snapshot{}, fmt.Errorf("failed to read the submission: %w", err)
	}
	deleted, err := submission.PictureDeleted()
	if err != nil {
		return submissions.Snapshot{}, err //nolint:wrapcheck // the rule names it.
	}
	// The file goes first: a submission that says so holds none.
	if err := u.gallery.Drop(ctx, id.PictureKey()); err != nil {
		return submissions.Snapshot{}, fmt.Errorf("failed to delete the picture of %s: %w", id, err)
	}
	if err := u.store.Save(ctx, deleted); err != nil {
		return submissions.Snapshot{}, fmt.Errorf("failed to keep that the picture of %s is deleted: %w", id, err)
	}
	return deleted.TakeSnapshot(), nil
}
