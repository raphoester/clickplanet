package save_rules_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

type UseCase interface {
	Execute(ctx context.Context, in *lobbiesv1.Rules) error
}

func New(useCase UseCase) SaveRulesHandler {
	return SaveRulesHandler{useCase: useCase}
}

type SaveRulesHandler struct {
	useCase UseCase
}

func (h SaveRulesHandler) SaveRules(
	ctx context.Context,
	req *connect.Request[lobbiesv1.SaveRulesRequest],
) (*connect.Response[lobbiesv1.SaveRulesResponse], error) {
	err := h.useCase.Execute(ctx, req.Msg.GetRules())
	switch {
	case err == nil:
		return connect.NewResponse(&lobbiesv1.SaveRulesResponse{}), nil
	case errors.Is(err, lobby.ErrInvalidRules):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
