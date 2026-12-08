package save_rule_set_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

type UseCase interface {
	Execute(ctx context.Context, in cprules.Snapshot[*progressionv1.Rules]) error
}

func New(useCase UseCase) SaveRuleSetHandler {
	return SaveRuleSetHandler{useCase: useCase}
}

type SaveRuleSetHandler struct {
	useCase UseCase
}

func (h SaveRuleSetHandler) SaveRuleSet(
	ctx context.Context,
	req *connect.Request[progressionv1.SaveRuleSetRequest],
) (*connect.Response[progressionv1.SaveRuleSetResponse], error) {
	set := req.Msg.GetSet()
	err := h.useCase.Execute(ctx, cprules.Snapshot[*progressionv1.Rules]{
		Name: cprules.SetName(set.GetName()), Rules: set.GetRules(),
	})

	switch {
	case err == nil:
		return connect.NewResponse(&progressionv1.SaveRuleSetResponse{}), nil
	case errors.Is(err, cprules.ErrInvalidSet):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, err
	}
}
