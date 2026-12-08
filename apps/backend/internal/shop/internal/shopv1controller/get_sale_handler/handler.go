package get_sale_handler

import (
	"context"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
)

// Plans is the page's read of the plans and the sale, which another module is told as it is.
type Plans interface {
	ListPlans(context.Context, *connect.Request[shopv1.ListPlansRequest]) (*connect.Response[shopv1.ListPlansResponse], error)
}

func New(plans Plans) GetSaleHandler {
	return GetSaleHandler{plans: plans}
}

// What promo asks for a mail's sale: the plans and the sale by the server's clock, exactly as ListPlans tells the page.
type GetSaleHandler struct {
	plans Plans
}

func (h GetSaleHandler) GetSale(
	ctx context.Context, _ *connect.Request[shopv1.GetSaleRequest],
) (*connect.Response[shopv1.GetSaleResponse], error) {
	listed, err := h.plans.ListPlans(ctx, connect.NewRequest(&shopv1.ListPlansRequest{}))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&shopv1.GetSaleResponse{Plans: listed.Msg.GetPlans(), Sale: listed.Msg.Sale}), nil
}
