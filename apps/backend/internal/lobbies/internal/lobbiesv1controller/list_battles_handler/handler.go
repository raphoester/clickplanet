package list_battles_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const widest = 7 * 24 * time.Hour

var ErrWindow = errors.New("a window starts before it ends, and spans 7 days at most")

type Query interface {
	Ended(ctx context.Context, since, until time.Time) ([]*lobbiesv1.Battle, error)
}

func New(query Query, clock cptime.Clock) ListBattlesHandler {
	return ListBattlesHandler{query: query, clock: clock}
}

type ListBattlesHandler struct {
	query Query
	clock cptime.Clock
}

func (h ListBattlesHandler) ListBattles(
	ctx context.Context,
	req *connect.Request[lobbiesv1.ListBattlesRequest],
) (*connect.Response[lobbiesv1.ListBattlesResponse], error) {
	since, until := req.Msg.GetSince().AsTime(), h.clock.Now()
	if req.Msg.GetUntil() != nil {
		until = req.Msg.GetUntil().AsTime()
	}
	if req.Msg.GetSince() == nil || !since.Before(until) || until.Sub(since) > widest {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrWindow)
	}
	battles, err := h.query.Ended(ctx, since, until)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	res := connect.NewResponse(&lobbiesv1.ListBattlesResponse{Battles: battles})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}
