package get_map_history_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
)

type Query interface {
	Stream(ctx context.Context, since, until time.Time, step time.Duration, emit func(*planetv1.MapFrame) error) (*planetv1.MapHistory, error)
	History(ctx context.Context, since, until time.Time, step time.Duration) (*planetv1.MapHistory, error)
}

const mostFrames = 5000

var ErrInvalidWindow = errors.New("the window must start before it ends, with a step that makes 5,000 frames at most")

func New(query Query) GetMapHistoryHandler {
	return GetMapHistoryHandler{query: query}
}

type GetMapHistoryHandler struct {
	query Query
}

func (h GetMapHistoryHandler) GetMapHistory(
	ctx context.Context,
	req *connect.Request[planetv1.GetMapHistoryRequest],
) (*connect.Response[planetv1.GetMapHistoryResponse], error) {
	if err := validate(req.Msg); err != nil {
		return nil, err
	}
	history, err := h.query.History(ctx, req.Msg.GetSince().AsTime(), req.Msg.GetUntil().AsTime(), req.Msg.GetStep().AsDuration())
	if err != nil {
		return nil, historyError(err)
	}
	return connect.NewResponse(&planetv1.GetMapHistoryResponse{History: history}), nil
}

func (h GetMapHistoryHandler) StreamMapHistory(
	ctx context.Context,
	req *connect.Request[planetv1.GetMapHistoryRequest],
	stream *connect.ServerStream[planetv1.GetMapHistoryResponse],
) error {
	if err := validate(req.Msg); err != nil {
		return err
	}
	since, until := req.Msg.GetSince().AsTime(), req.Msg.GetUntil().AsTime()
	totals, err := h.query.Stream(ctx, since, until, req.Msg.GetStep().AsDuration(), func(frame *planetv1.MapFrame) error {
		return stream.Send(&planetv1.GetMapHistoryResponse{History: &planetv1.MapHistory{Frames: []*planetv1.MapFrame{frame}}})
	})
	if err != nil {
		return historyError(err)
	}
	return stream.Send(&planetv1.GetMapHistoryResponse{History: totals})
}

func validate(req *planetv1.GetMapHistoryRequest) error {
	since, until, step := req.GetSince().AsTime(), req.GetUntil().AsTime(), req.GetStep().AsDuration()
	if req.GetSince() == nil || req.GetUntil() == nil || !since.Before(until) || step <= 0 ||
		until.Sub(since)/step >= mostFrames {
		return connect.NewError(connect.CodeInvalidArgument, ErrInvalidWindow)
	}
	return nil
}

func historyError(err error) error {
	if errors.Is(err, archives.ErrArchived) {
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	return err
}
