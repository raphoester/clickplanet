package erase_call_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/erase_call_usecase"
)

func New(useCase erase_call_usecase.Executor) EraseCallHandler {
	return EraseCallHandler{useCase: useCase}
}

type EraseCallHandler struct {
	useCase erase_call_usecase.Executor
}

var wire = map[calls.Task]arbitrationv1.Task{
	calls.FlagSubmission: arbitrationv1.Task_TASK_FLAG_SUBMISSION,
	calls.ChatReport:     arbitrationv1.Task_TASK_CHAT_REPORT,
}

var origins = map[calls.Origin]arbitrationv1.Origin{
	calls.Live:       arbitrationv1.Origin_ORIGIN_LIVE,
	calls.Backfilled: arbitrationv1.Origin_ORIGIN_BACKFILLED,
}

func (h EraseCallHandler) EraseCall(
	ctx context.Context,
	req *connect.Request[arbitrationv1.EraseCallRequest],
) (*connect.Response[arbitrationv1.EraseCallResponse], error) {
	id, err := calls.CallIDOf(req.Msg.GetCallId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	erased, err := h.useCase.Execute(ctx, id)
	switch {
	case errors.Is(err, calls.ErrUnknownCall):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&arbitrationv1.EraseCallResponse{Facts: &arbitrationv1.CallFacts{
		CallId: erased.ID.String(), Task: wire[erased.Task], Subject: string(erased.Subject),
		Origin: origins[erased.Origin], Model: erased.Model, Effort: erased.Effort, StopReason: erased.StopReason,
		InputTokens: uint64(erased.Usage.Input), CacheWriteTokens: uint64(erased.Usage.CacheWrite), //nolint:gosec // the API's counts, never negative.
		CacheReadTokens: uint64(erased.Usage.CacheRead), OutputTokens: uint64(erased.Usage.Output), //nolint:gosec // as above.
		Dollars: erased.Dollars, AskedAt: timestamppb.New(erased.AskedAt), AnsweredAt: timestamppb.New(erased.AnsweredAt),
		ErasedAt: timestamppb.New(erased.ErasedAt),
	}}), nil
}
