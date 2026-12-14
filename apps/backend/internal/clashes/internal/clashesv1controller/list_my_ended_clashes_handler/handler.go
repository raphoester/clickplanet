package list_my_ended_clashes_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// How far back a page that was away reads its clashes' ends.
const window = 24 * time.Hour

type Query interface {
	EndedOf(ctx context.Context, account clash.AccountID, since time.Time) ([]*clashesv1.EndedClash, error)
}

func New(query Query, clock cptime.Clock) ListMyEndedClashesHandler {
	return ListMyEndedClashesHandler{query: query, clock: clock}
}

// Copied from get_my_clash_handler.
type ListMyEndedClashesHandler struct {
	query Query
	clock cptime.Clock
}

func (h ListMyEndedClashesHandler) ListMyEndedClashes(
	ctx context.Context,
	_ *connect.Request[clashesv1.ListMyEndedClashesRequest],
) (*connect.Response[clashesv1.ListMyEndedClashesResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	ended, err := h.query.EndedOf(ctx, player, h.clock.Now().Add(-window))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	res := connect.NewResponse(&clashesv1.ListMyEndedClashesResponse{Clashes: ended})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}
