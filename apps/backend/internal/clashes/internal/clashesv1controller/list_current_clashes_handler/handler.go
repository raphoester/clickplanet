package list_current_clashes_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
)

type Query interface {
	Open(ctx context.Context) ([]*clashesv1.Clash, error)
}

func New(query Query) ListCurrentClashesHandler {
	return ListCurrentClashesHandler{query: query}
}

type ListCurrentClashesHandler struct {
	query Query
}

func (h ListCurrentClashesHandler) ListCurrentClashes(
	ctx context.Context,
	_ *connect.Request[clashesv1.ListCurrentClashesRequest],
) (*connect.Response[clashesv1.ListCurrentClashesResponse], error) {
	clashes, err := h.query.Open(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&clashesv1.ListCurrentClashesResponse{Clashes: clashes}), nil
}
