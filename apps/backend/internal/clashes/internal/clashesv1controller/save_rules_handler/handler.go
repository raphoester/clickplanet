package save_rules_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

type UseCase interface {
	Execute(ctx context.Context, in *clashesv1.Rules) error
}

func New(useCase UseCase) SaveRulesHandler {
	return SaveRulesHandler{useCase: useCase}
}

type SaveRulesHandler struct {
	useCase UseCase
}

func (h SaveRulesHandler) SaveRules(
	ctx context.Context,
	req *connect.Request[clashesv1.SaveRulesRequest],
) (*connect.Response[clashesv1.SaveRulesResponse], error) {
	err := h.useCase.Execute(ctx, req.Msg.GetRules())
	switch {
	case err == nil:
		return connect.NewResponse(&clashesv1.SaveRulesResponse{}), nil
	case errors.Is(err, clash.ErrInvalidRules):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
