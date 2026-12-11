package delete_rejected_picture_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/submissionmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/usecases/delete_rejected_picture_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in delete_rejected_picture_usecase.In) (submissions.Snapshot, error)
}

func New(useCase UseCase, messages submissionmessage.Messages) DeleteRejectedPictureHandler {
	return DeleteRejectedPictureHandler{useCase: useCase, messages: messages}
}

type DeleteRejectedPictureHandler struct {
	useCase  UseCase
	messages submissionmessage.Messages
}

func (h DeleteRejectedPictureHandler) DeleteRejectedPicture(
	ctx context.Context,
	req *connect.Request[flagsv1.DeleteRejectedPictureRequest],
) (*connect.Response[flagsv1.DeleteRejectedPictureResponse], error) {
	deleted, err := h.useCase.Execute(ctx, delete_rejected_picture_usecase.In{Submission: req.Msg.GetSubmissionId()})
	switch {
	case errors.Is(err, submissions.ErrUnknownSubmission):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, submissions.ErrNotRejected), errors.Is(err, submissions.ErrPictureGone):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	kept, err := h.messages.Kept(deleted)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.DeleteRejectedPictureResponse{Submission: kept}), nil
}
