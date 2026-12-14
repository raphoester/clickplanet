package list_clashes_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const widest = 7 * 24 * time.Hour

var ErrWindow = errors.New("a window starts before it ends, and spans 7 days at most")

type Query interface {
	Ended(ctx context.Context, since, until time.Time) ([]*clashesv1.EndedClash, error)
}

func New(query Query, clock cptime.Clock) ListClashesHandler {
	return ListClashesHandler{query: query, clock: clock}
}

type ListClashesHandler struct {
	query Query
	clock cptime.Clock
}

func (h ListClashesHandler) ListClashes(
	ctx context.Context,
	req *connect.Request[clashesv1.ListClashesRequest],
) (*connect.Response[clashesv1.ListClashesResponse], error) {
	since, until := req.Msg.GetSince().AsTime(), h.clock.Now()
	if req.Msg.GetUntil() != nil {
		until = req.Msg.GetUntil().AsTime()
	}
	if req.Msg.GetSince() == nil || !since.Before(until) || until.Sub(since) > widest {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrWindow)
	}
	clashes, err := h.query.Ended(ctx, since, until)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	res := connect.NewResponse(&clashesv1.ListClashesResponse{Clashes: clashes})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}
