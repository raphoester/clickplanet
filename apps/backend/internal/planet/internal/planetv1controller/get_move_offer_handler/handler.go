package get_move_offer_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/movemessage"
)

type Offers interface {
	Status(ctx context.Context, account moves.AccountID, w moves.Window) (moves.Status, error)
}

func New(offers Offers) GetMoveOfferHandler {
	return GetMoveOfferHandler{offers: offers}
}

type GetMoveOfferHandler struct {
	offers Offers
}

func (h GetMoveOfferHandler) GetMoveOffer(ctx context.Context, req *connect.Request[planetv1.GetMoveOfferRequest]) (*connect.Response[planetv1.GetMoveOfferResponse], error) {
	account, err := moves.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	status, err := h.offers.Status(ctx, account, movemessage.Window(req.Msg.GetWindow()))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net handles storage errors.
	}
	return connect.NewResponse(&planetv1.GetMoveOfferResponse{Status: movemessage.Encode(status)}), nil
}
