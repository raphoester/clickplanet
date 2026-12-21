package mark_decision_wrong_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/decision_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/mark_wrong_usecase"
)

type MarkDecisionWrongHandler struct{ UseCase *mark_wrong_usecase.UseCase }

func (h MarkDecisionWrongHandler) MarkDecisionWrong(ctx context.Context, req *connect.Request[v1.MarkDecisionWrongRequest]) (*connect.Response[v1.MarkDecisionWrongResponse], error) {
	id, err := decisions.DecisionIDOf(req.Msg.GetDecisionId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	s, err := h.UseCase.Execute(ctx, id, req.Msg.GetNote(), req.Msg.GetLearn())
	if errors.Is(err, decisions.ErrLongNote) {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if errors.Is(err, decisions.ErrUnknownDecision) {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	if err != nil {
		return nil, fmt.Errorf("mark wrong: %w", err)
	}
	return connect.NewResponse(&v1.MarkDecisionWrongResponse{Facts: decision_facts.Of(s)}), nil
}
