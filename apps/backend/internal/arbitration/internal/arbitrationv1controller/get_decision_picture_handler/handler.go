package get_decision_picture_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_picture_handler/picture_query"
)

type Query interface {
	Picture(ctx context.Context, id uuid.UUID, position int) (*arbitrationv1.Picture, error)
}

func New(query Query) GetDecisionPictureHandler {
	return GetDecisionPictureHandler{query: query}
}

type GetDecisionPictureHandler struct {
	query Query
}

func (h GetDecisionPictureHandler) GetDecisionPicture(
	ctx context.Context,
	req *connect.Request[arbitrationv1.GetDecisionPictureRequest],
) (*connect.Response[arbitrationv1.GetDecisionPictureResponse], error) {
	id, err := uuid.Parse(req.Msg.GetDecisionId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	picture, err := h.query.Picture(ctx, id, int(req.Msg.GetPosition()))
	switch {
	case errors.Is(err, picture_query.ErrUnknownDecision), errors.Is(err, picture_query.ErrNoPicture):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, picture_query.ErrErased):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the requester's fault.
	}
	return connect.NewResponse(&arbitrationv1.GetDecisionPictureResponse{Picture: picture}), nil
}
