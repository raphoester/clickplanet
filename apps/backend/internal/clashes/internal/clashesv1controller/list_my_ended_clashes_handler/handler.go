package list_my_ended_clashes_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
)

type Query interface {
	Unseen(ctx context.Context, account clash.AccountID) ([]*clashesv1.EndedClash, error)
}

func New(query Query) ListMyEndedClashesHandler {
	return ListMyEndedClashesHandler{query: query}
}

// Copied from get_my_clash_handler.
type ListMyEndedClashesHandler struct {
	query Query
}

func (h ListMyEndedClashesHandler) ListMyEndedClashes(
	ctx context.Context,
	_ *connect.Request[clashesv1.ListMyEndedClashesRequest],
) (*connect.Response[clashesv1.ListMyEndedClashesResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	unseen, err := h.query.Unseen(ctx, player)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	res := connect.NewResponse(&clashesv1.ListMyEndedClashesResponse{Clashes: unseen})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}
