package delete_rejected_picture_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/delete_rejected_picture_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/flagmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissionmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/delete_rejected_picture_usecase"
)

var at = time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

type stubUseCase struct {
	out submissions.Snapshot
	err error
}

func (s stubUseCase) Execute(context.Context, delete_rejected_picture_usecase.In) (submissions.Snapshot, error) {
	return s.out, s.err
}

type noLinks struct{}

func (noLinks) HeldURL(string, time.Duration) (string, error) { return "https://held.test", nil }

// The submission answered, or the code of the refusal.
func deletePicture(useCase stubUseCase) (*flagsv1.KeptSubmission, connect.Code) {
	answer, err := delete_rejected_picture_handler.New(useCase,
		submissionmessage.New(flagmessage.New("https://media.test"), noLinks{})).
		DeleteRejectedPicture(context.Background(),
			connect.NewRequest(&flagsv1.DeleteRejectedPictureRequest{SubmissionId: "s"}))
	if err != nil {
		return nil, connect.CodeOf(err)
	}
	return answer.Msg.GetSubmission(), 0
}

func TestTheSubmissionStaysRejectedWithNoPicture(t *testing.T) {
	deleted := submissions.TestWaiting(submissions.SubmissionID{15: 1}, catalog.AccountID{15: 1}, at)
	deleted.State, deleted.Held = submissions.Rejected, false
	deleted.Rejection = submissions.Rejection{Reason: submissions.Hateful}

	kept, code := deletePicture(stubUseCase{out: deleted})
	require.Zero(t, code)

	assert.Equal(t, flagsv1.SubmissionState_SUBMISSION_STATE_REJECTED, kept.GetState())
	assert.Nil(t, kept.GetPicture())
}

func TestARefusedDeletionIsNotFoundOrAFailedPrecondition(t *testing.T) {
	for err, code := range map[error]connect.Code{
		submissions.ErrUnknownSubmission: connect.CodeNotFound,
		submissions.ErrNotRejected:       connect.CodeFailedPrecondition,
		submissions.ErrPictureGone:       connect.CodeFailedPrecondition,
	} {
		_, refused := deletePicture(stubUseCase{err: err})
		assert.Equal(t, code, refused, err.Error())
	}
}
