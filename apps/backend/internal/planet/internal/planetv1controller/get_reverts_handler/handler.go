package get_reverts_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

// Query is the reverts asked of one player, the newest first.
type Query interface {
	Reverts(ctx context.Context, caller ledger.Caller) (*planetv1.GetRevertsResponse, error)
}

func New(query Query) GetRevertsHandler {
	return GetRevertsHandler{query: query}
}

type GetRevertsHandler struct {
	query Query
}

func (h GetRevertsHandler) GetReverts(
	ctx context.Context,
	req *connect.Request[planetv1.GetRevertsRequest],
) (*connect.Response[planetv1.GetRevertsResponse], error) {
	caller, err := ledger.ParseCaller(req.Msg.GetScope(), req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	reverts, err := h.query.Reverts(ctx, caller)
	if err != nil {
		return nil, err //nolint:wrapcheck // the query names it, and the error net answers it.
	}

	return connect.NewResponse(reverts), nil
}
