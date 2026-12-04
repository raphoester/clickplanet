package get_loss_recap_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type Query interface {
	Recap(ctx context.Context, account allegiances.Account, flag string, since time.Time) (*planetv1.GetLossRecapResponse, error)
}

func New(query Query) GetLossRecapHandler {
	return GetLossRecapHandler{query: query}
}

type GetLossRecapHandler struct {
	query Query
}

func (h GetLossRecapHandler) GetLossRecap(
	ctx context.Context,
	req *connect.Request[planetv1.GetLossRecapRequest],
) (*connect.Response[planetv1.GetLossRecapResponse], error) {
	recap, err := h.query.Recap(ctx, allegiances.AccountOf(clicks.PayerOf(ctx)), req.Msg.GetCountryId(),
		time.UnixMilli(req.Msg.GetSinceUnixMs()).UTC())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(recap), nil
}
