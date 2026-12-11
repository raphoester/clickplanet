package record_past_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/tasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/record_past_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in record_past_usecase.In) (bool, error)
}

func New(useCase UseCase) RecordPastHandler {
	return RecordPastHandler{useCase: useCase}
}

type RecordPastHandler struct {
	useCase UseCase
}

func (h RecordPastHandler) RecordPast(
	ctx context.Context,
	req *connect.Request[arbitrationv1.RecordPastRequest],
) (*connect.Response[arbitrationv1.RecordPastResponse], error) {
	task, err := tasks.Of(req.Msg.GetTask())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	recorded, err := h.useCase.Execute(ctx, record_past_usecase.In{
		Task: task, Subject: calls.Subject(req.Msg.GetSubject()), Content: req.Msg.GetContent(),
		Answer: req.Msg.GetAnswer(), DecidedAt: req.Msg.GetDecidedAt().AsTime(), DryRun: req.Msg.GetDryRun(),
	})
	switch {
	case errors.Is(err, calls.ErrInvalidCall):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&arbitrationv1.RecordPastResponse{Recorded: recorded}), nil
}
