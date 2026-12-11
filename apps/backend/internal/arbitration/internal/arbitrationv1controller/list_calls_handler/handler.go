package list_calls_handler

import (
	"context"

	"connectrpc.com/connect"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/tasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
)

type Query interface {
	Calls(ctx context.Context, task calls.Task, subject calls.Subject) ([]*arbitrationv1.CallFacts, error)
}

func New(query Query) ListCallsHandler {
	return ListCallsHandler{query: query}
}

type ListCallsHandler struct {
	query Query
}

func (h ListCallsHandler) ListCalls(
	ctx context.Context,
	req *connect.Request[arbitrationv1.ListCallsRequest],
) (*connect.Response[arbitrationv1.ListCallsResponse], error) {
	task, err := tasks.Of(req.Msg.GetTask())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	found, err := h.query.Calls(ctx, task, calls.Subject(req.Msg.GetSubject()))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&arbitrationv1.ListCallsResponse{Calls: found}), nil
}
