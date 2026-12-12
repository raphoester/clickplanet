package save_commerce_inputs_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/usecases/save_inputs_usecase"
)

type Saver interface {
	Execute(ctx context.Context, in save_inputs_usecase.In) error
}

type SaveCommerceInputsHandler struct{ save Saver }

func New(save Saver) SaveCommerceInputsHandler { return SaveCommerceInputsHandler{save: save} }

func (h SaveCommerceInputsHandler) SaveCommerceInputs(
	ctx context.Context, req *connect.Request[shopv1.SaveCommerceInputsRequest],
) (*connect.Response[shopv1.SaveCommerceInputsResponse], error) {
	data := req.Msg.GetInputs()
	if data == nil || len(data.GetCosts()) > save_inputs_usecase.MaxCosts {
		return nil, connect.NewError(connect.CodeInvalidArgument, save_inputs_usecase.ErrInvalid)
	}
	in := save_inputs_usecase.In{
		Month: req.Msg.GetMonth(), Currency: req.Msg.GetCurrency(), Complete: data.GetCostsComplete(),
		Net: data.NetSettlement, Revision: data.GetRevision(), Operator: cpctx.GetOperator(ctx).Account(),
		Costs: make([]save_inputs_usecase.Cost, len(data.GetCosts())),
	}
	for i, cost := range data.GetCosts() {
		in.Costs[i] = save_inputs_usecase.Cost{Name: cost.GetName(), Amount: cost.GetAmount()}
	}
	err := h.save.Execute(ctx, in)
	switch {
	case errors.Is(err, save_inputs_usecase.ErrInvalid):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, save_inputs_usecase.ErrChanged):
		return nil, connect.NewError(connect.CodeAborted, save_inputs_usecase.ErrChanged)
	case err != nil:
		return nil, fmt.Errorf("failed to record commerce inputs: %w", err)
	}
	return connect.NewResponse(&shopv1.SaveCommerceInputsResponse{}), nil
}
