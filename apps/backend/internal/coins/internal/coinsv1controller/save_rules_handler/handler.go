package save_rules_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
)

type UseCase interface {
	Execute(ctx context.Context, in *coinsv1.Rules) error
}

func New(useCase UseCase) SaveRulesHandler {
	return SaveRulesHandler{useCase: useCase}
}

type SaveRulesHandler struct {
	useCase UseCase
}

func (h SaveRulesHandler) SaveRules(
	ctx context.Context,
	req *connect.Request[coinsv1.SaveRulesRequest],
) (*connect.Response[coinsv1.SaveRulesResponse], error) {
	err := h.useCase.Execute(ctx, req.Msg.GetRules())
	switch {
	case err == nil:
		return connect.NewResponse(&coinsv1.SaveRulesResponse{}), nil
	case errors.Is(err, rates.ErrInvalidRates), errors.Is(err, offers.ErrInvalidOffers):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
