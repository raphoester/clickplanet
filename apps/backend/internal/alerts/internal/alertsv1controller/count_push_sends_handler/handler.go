package count_push_sends_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"

	alertsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1"
)

type Query interface {
	Counts(ctx context.Context, since, until time.Time) (*alertsv1.CountPushSendsResponse, error)
}

func New(query Query) CountPushSendsHandler {
	return CountPushSendsHandler{query: query}
}

type CountPushSendsHandler struct {
	query Query
}

func (h CountPushSendsHandler) CountPushSends(
	ctx context.Context,
	req *connect.Request[alertsv1.CountPushSendsRequest],
) (*connect.Response[alertsv1.CountPushSendsResponse], error) {
	var since, until time.Time
	if asked := req.Msg.GetSince(); asked != nil {
		since = asked.AsTime()
	}
	if asked := req.Msg.GetUntil(); asked != nil {
		until = asked.AsTime()
	}

	counted, err := h.query.Counts(ctx, since, until)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(counted), nil
}
