package erase_decision_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/decision_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/erase_decision_usecase"
)

func New(useCase erase_decision_usecase.Executor) EraseDecisionHandler {
	return EraseDecisionHandler{useCase: useCase}
}

type EraseDecisionHandler struct {
	useCase erase_decision_usecase.Executor
}

func (h EraseDecisionHandler) EraseDecision(
	ctx context.Context,
	req *connect.Request[arbitrationv1.EraseDecisionRequest],
) (*connect.Response[arbitrationv1.EraseDecisionResponse], error) {
	id, err := decisions.DecisionIDOf(req.Msg.GetDecisionId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	erased, err := h.useCase.Execute(ctx, id)
	switch {
	case errors.Is(err, decisions.ErrUnknownDecision):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the requester's fault.
	}
	return connect.NewResponse(&arbitrationv1.EraseDecisionResponse{Facts: decision_facts.Of(erased)}), nil
}
