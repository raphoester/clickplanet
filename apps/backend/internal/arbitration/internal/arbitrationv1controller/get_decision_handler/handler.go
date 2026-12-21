package get_decision_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_decision_handler/decision_query"
)

type Query interface {
	Decision(ctx context.Context, id uuid.UUID) (*arbitrationv1.GetDecisionResponse, error)
}

func New(query Query) GetDecisionHandler {
	return GetDecisionHandler{query: query}
}

type GetDecisionHandler struct {
	query Query
}

func (h GetDecisionHandler) GetDecision(
	ctx context.Context,
	req *connect.Request[arbitrationv1.GetDecisionRequest],
) (*connect.Response[arbitrationv1.GetDecisionResponse], error) {
	id, err := uuid.Parse(req.Msg.GetDecisionId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	decision, err := h.query.Decision(ctx, id)
	switch {
	case errors.Is(err, decision_query.ErrUnknownDecision):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the requester's fault.
	}
	return connect.NewResponse(decision), nil
}
