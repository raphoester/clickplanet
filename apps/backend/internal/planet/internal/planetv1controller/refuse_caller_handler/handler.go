package refuse_caller_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/refusals"
)

var ErrNoTime = errors.New("a refusal runs until a time, decided at another")

type Refusals interface {
	Decide(ctx context.Context, caller refusals.Caller, decision refusals.Decision) error
}

func New(refusals Refusals) RefuseCallerHandler {
	return RefuseCallerHandler{refusals: refusals}
}

type RefuseCallerHandler struct {
	refusals Refusals
}

func (h RefuseCallerHandler) RefuseCaller(
	ctx context.Context, req *connect.Request[planetv1.RefuseCallerRequest],
) (*connect.Response[planetv1.RefuseCallerResponse], error) {
	caller, err := refusals.ParseCaller(req.Msg.GetScope(), req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if req.Msg.GetUntil() == nil || req.Msg.GetDecidedAt() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrNoTime)
	}

	if err := h.refusals.Decide(ctx, caller,
		refusals.Refused(req.Msg.GetUntil().AsTime(), req.Msg.GetDecidedAt().AsTime())); err != nil {
		return nil, err //nolint:wrapcheck // the book named it; the error net keeps it off the wire.
	}
	return connect.NewResponse(&planetv1.RefuseCallerResponse{}), nil
}
