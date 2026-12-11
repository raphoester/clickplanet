package get_shared_scope_takes_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

type Query interface {
	SharedScopeTakes(account ledger.AccountID) (*planetv1.GetSharedScopeTakesResponse, error)
}

func New(query Query) GetSharedScopeTakesHandler {
	return GetSharedScopeTakesHandler{query: query}
}

type GetSharedScopeTakesHandler struct {
	query Query
}

func (h GetSharedScopeTakesHandler) GetSharedScopeTakes(
	_ context.Context,
	req *connect.Request[planetv1.GetSharedScopeTakesRequest],
) (*connect.Response[planetv1.GetSharedScopeTakesResponse], error) {
	account, err := ledger.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	taken, err := h.query.SharedScopeTakes(account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(taken), nil
}
