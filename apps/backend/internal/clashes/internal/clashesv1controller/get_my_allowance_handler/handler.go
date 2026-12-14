package get_my_allowance_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Query interface {
	Allowance(ctx context.Context, account clash.AccountID, now time.Time) (clash.Allowance, error)
}

func New(query Query, clock cptime.Clock) GetMyAllowanceHandler {
	return GetMyAllowanceHandler{query: query, clock: clock}
}

// Copied from get_my_clash_handler.
type GetMyAllowanceHandler struct {
	query Query
	clock cptime.Clock
}

func (h GetMyAllowanceHandler) GetMyAllowance(
	ctx context.Context,
	_ *connect.Request[clashesv1.GetMyAllowanceRequest],
) (*connect.Response[clashesv1.GetMyAllowanceResponse], error) {
	player, err := caller.PlayerOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	now := h.clock.Now()
	day, err := h.query.Allowance(ctx, player, now)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	_, end := clash.GameDay(now)
	res := connect.NewResponse(&clashesv1.GetMyAllowanceResponse{
		Organised: day.Organised, Joined: day.Joined, DayEndsAtUnixMs: end.UnixMilli(),
	})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}
