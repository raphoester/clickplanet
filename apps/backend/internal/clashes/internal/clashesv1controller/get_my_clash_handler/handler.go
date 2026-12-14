package get_my_clash_handler

import (
	"context"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
)

type Query interface {
	Mine(ctx context.Context, account clash.AccountID) (*clashesv1.Clash, error)
}

func New(query Query) GetMyClashHandler {
	return GetMyClashHandler{query: query}
}

type GetMyClashHandler struct {
	query Query
}

func (h GetMyClashHandler) GetMyClash(
	ctx context.Context,
	_ *connect.Request[clashesv1.GetMyClashRequest],
) (*connect.Response[clashesv1.GetMyClashResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	mine, err := h.query.Mine(ctx, player)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	res := connect.NewResponse(&clashesv1.GetMyClashResponse{Clash: mine})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}
