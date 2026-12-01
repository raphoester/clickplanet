package list_unpaid_submissions_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
)

var ErrNoTime = errors.New("approved_after is required")

type Query interface {
	Unpaid(ctx context.Context, approvedAfter time.Time) (*flagsv1.ListUnpaidSubmissionsResponse, error)
}

func New(query Query) ListUnpaidSubmissionsHandler {
	return ListUnpaidSubmissionsHandler{query: query}
}

type ListUnpaidSubmissionsHandler struct {
	query Query
}

func (h ListUnpaidSubmissionsHandler) ListUnpaidSubmissions(
	ctx context.Context,
	req *connect.Request[flagsv1.ListUnpaidSubmissionsRequest],
) (*connect.Response[flagsv1.ListUnpaidSubmissionsResponse], error) {
	if req.Msg.GetApprovedAfter() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrNoTime)
	}
	unpaid, err := h.query.Unpaid(ctx, req.Msg.GetApprovedAfter().AsTime())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(unpaid), nil
}
