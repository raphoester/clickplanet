package get_leaving_handler

import (
	"context"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

type Query interface {
	Leaving(ctx context.Context, accounts []players.AccountID) (*playerv1.GetLeavingResponse, error)
}

func New(query Query) GetLeavingHandler {
	return GetLeavingHandler{query: query}
}

type GetLeavingHandler struct {
	query Query
}

func (h GetLeavingHandler) GetLeaving(
	ctx context.Context,
	req *connect.Request[playerv1.GetLeavingRequest],
) (*connect.Response[playerv1.GetLeavingResponse], error) {
	asked := make([]players.AccountID, 0, len(req.Msg.GetAccountIds()))
	for _, id := range req.Msg.GetAccountIds() {
		account, err := players.AccountIDOf(id)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		asked = append(asked, account)
	}

	leaving, err := h.query.Leaving(ctx, asked)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(leaving), nil
}
