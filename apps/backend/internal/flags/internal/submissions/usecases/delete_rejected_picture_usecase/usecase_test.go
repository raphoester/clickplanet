package delete_rejected_picture_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/pictures"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/delete_rejected_picture_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

var at = time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

func rejected(id submissions.SubmissionID) submissions.Snapshot {
	submission := submissions.TestWaiting(id, catalog.AccountID{15: 1}, at)
	submission.State, submission.DecidedAt = submissions.Rejected, at
	submission.Rejection = submissions.Rejection{Reason: submissions.NotAPlace}
	return submission
}

func TestOnlyTheNamedRejectedPictureIsDeleted(t *testing.T) {
	named, other := submissions.SubmissionID{15: 1}, submissions.SubmissionID{15: 2}
	store, bucket := submissions.NewMemoryStore(), pictures.NewMemoryBucket()
	store.Seed(rejected(named), rejected(other))
	for _, id := range []submissions.SubmissionID{named, other} {
		require.NoError(t, bucket.Hold(t.Context(), id.PictureKey(), []byte("png")))
	}
	useCase := delete_rejected_picture_usecase.New(cpatomic.FakeTransactioner{}, store, pictures.NewGallery(bucket, pictures.Rules{MaxBytes: 5 << 20}))

	deleted, err := useCase.Execute(t.Context(), delete_rejected_picture_usecase.In{Submission: named.String()})
	require.NoError(t, err)

	assert.False(t, deleted.Held)
	assert.Equal(t, map[string][]byte{other.PictureKey(): []byte("png")}, bucket.HeldPictures())
	held := map[submissions.SubmissionID]bool{}
	for _, kept := range store.Kept() {
		held[kept.ID] = kept.Held
	}
	assert.Equal(t, map[submissions.SubmissionID]bool{named: false, other: true}, held)

	_, err = useCase.Execute(t.Context(), delete_rejected_picture_usecase.In{Submission: named.String()})
	require.ErrorIs(t, err, submissions.ErrPictureGone)
}

func TestAPictureThatWaitsIsNotDeleted(t *testing.T) {
	id := submissions.SubmissionID{15: 1}
	store, bucket := submissions.NewMemoryStore(), pictures.NewMemoryBucket()
	store.Seed(submissions.TestWaiting(id, catalog.AccountID{15: 1}, at))
	require.NoError(t, bucket.Hold(t.Context(), id.PictureKey(), []byte("png")))

	_, err := delete_rejected_picture_usecase.New(cpatomic.FakeTransactioner{}, store, pictures.NewGallery(bucket, pictures.Rules{MaxBytes: 5 << 20})).
		Execute(t.Context(), delete_rejected_picture_usecase.In{Submission: id.String()})

	require.ErrorIs(t, err, submissions.ErrNotRejected)
	assert.Equal(t, map[string][]byte{id.PictureKey(): []byte("png")}, bucket.HeldPictures())
}
