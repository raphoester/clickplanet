package get_call_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_call_handler/call_query"
)

type Query interface {
	Call(ctx context.Context, id uuid.UUID) (*arbitrationv1.GetCallResponse, error)
}

func New(query Query) GetCallHandler {
	return GetCallHandler{query: query}
}

type GetCallHandler struct {
	query Query
}

func (h GetCallHandler) GetCall(
	ctx context.Context,
	req *connect.Request[arbitrationv1.GetCallRequest],
) (*connect.Response[arbitrationv1.GetCallResponse], error) {
	id, err := uuid.Parse(req.Msg.GetCallId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	call, err := h.query.Call(ctx, id)
	switch {
	case errors.Is(err, call_query.ErrUnknownCall):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(call), nil
}
