package admit_caller_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/refusals"
)

var ErrNoTime = errors.New("an admission is decided at a time")

type Refusals interface {
	Decide(ctx context.Context, caller refusals.Caller, decision refusals.Decision) error
}

func New(refusals Refusals) AdmitCallerHandler {
	return AdmitCallerHandler{refusals: refusals}
}

type AdmitCallerHandler struct {
	refusals Refusals
}

func (h AdmitCallerHandler) AdmitCaller(
	ctx context.Context, req *connect.Request[planetv1.AdmitCallerRequest],
) (*connect.Response[planetv1.AdmitCallerResponse], error) {
	caller, err := refusals.ParseCaller(req.Msg.GetScope(), req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if req.Msg.GetDecidedAt() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrNoTime)
	}

	if err := h.refusals.Decide(ctx, caller, refusals.Admitted(req.Msg.GetDecidedAt().AsTime())); err != nil {
		return nil, err //nolint:wrapcheck // the book named it; the error net keeps it off the wire.
	}
	return connect.NewResponse(&planetv1.AdmitCallerResponse{}), nil
}
