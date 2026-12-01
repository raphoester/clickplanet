package get_move_offer_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

type Offers interface {
	Pending(ctx context.Context, account moves.AccountID) (moves.Offer, int, error)
}

func New(offers Offers) GetMoveOfferHandler {
	return GetMoveOfferHandler{offers: offers}
}

type GetMoveOfferHandler struct {
	offers Offers
}

// GetMoveOffer answers none to a guest, which no payment made a holder.
func (h GetMoveOfferHandler) GetMoveOffer(
	ctx context.Context,
	_ *connect.Request[planetv1.GetMoveOfferRequest],
) (*connect.Response[planetv1.GetMoveOfferResponse], error) {
	payer := clicks.PayerOf(ctx)
	account, err := moves.AccountIDOf(payer.Account)
	if !payer.Linked || err != nil {
		return connect.NewResponse(&planetv1.GetMoveOfferResponse{}), nil
	}
	offer, tiles, err := h.offers.Pending(ctx, account)
	switch {
	case errors.Is(err, moves.ErrNoOffer):
		return connect.NewResponse(&planetv1.GetMoveOfferResponse{}), nil
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.GetMoveOfferResponse{Offer: &planetv1.MoveOffer{
		CountryId: offer.TakeSnapshot().Flag, Tiles: uint32(tiles), //nolint:gosec // bounded by the map.
	}}), nil
}
