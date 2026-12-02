package get_offers_handler

import (
	"context"

	"connectrpc.com/connect"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
)

type Query interface {
	Offers(ctx context.Context) (*coinsv1.GetOffersResponse, error)
}

func New(query Query) GetOffersHandler {
	return GetOffersHandler{query: query}
}

type GetOffersHandler struct {
	query Query
}

func (h GetOffersHandler) GetOffers(
	ctx context.Context, _ *connect.Request[coinsv1.GetOffersRequest],
) (*connect.Response[coinsv1.GetOffersResponse], error) {
	offers, err := h.query.Offers(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(offers), nil
}
