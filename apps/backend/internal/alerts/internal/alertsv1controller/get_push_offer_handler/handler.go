package get_push_offer_handler

import (
	"context"

	"connectrpc.com/connect"

	alertsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1"
)

// Empty: push is off.
type PublicKey string

func New(key PublicKey) GetPushOfferHandler {
	return GetPushOfferHandler{key: key}
}

type GetPushOfferHandler struct {
	key PublicKey
}

func (h GetPushOfferHandler) GetPushOffer(
	context.Context,
	*connect.Request[alertsv1.GetPushOfferRequest],
) (*connect.Response[alertsv1.GetPushOfferResponse], error) {
	return connect.NewResponse(&alertsv1.GetPushOfferResponse{Offered: h.key != "", VapidPublicKey: string(h.key)}), nil
}
