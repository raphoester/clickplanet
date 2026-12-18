package arbitrate_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/tasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
)

func New(useCase arbitrate_usecase.Executor) ArbitrateHandler {
	return ArbitrateHandler{useCase: useCase}
}

type ArbitrateHandler struct {
	useCase arbitrate_usecase.Executor
}

func (h ArbitrateHandler) Arbitrate(
	ctx context.Context,
	req *connect.Request[arbitrationv1.ArbitrateRequest],
) (*connect.Response[arbitrationv1.ArbitrateResponse], error) {
	task, err := tasks.Of(req.Msg.GetTask())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	instructions := make([]calls.Instruction, 0, len(req.Msg.GetInstructions()))
	for _, instruction := range req.Msg.GetInstructions() {
		instructions = append(instructions, calls.Instruction{Text: instruction.GetText(), Cached: instruction.GetCached()})
	}
	out, err := h.useCase.Execute(ctx, calls.Question{
		Task: task, Subject: calls.Subject(req.Msg.GetSubject()), Instructions: instructions,
		Content: req.Msg.GetContent(), Schema: req.Msg.GetAnswerSchema(), ReplayContext: req.Msg.GetReplayContext(),
	})
	switch {
	case errors.Is(err, cpanthropic.ErrNoKey):
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_NoKey{NoKey: &arbitrationv1.NoKey{}}})
	case errors.Is(err, calls.ErrCapped):
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_Capped{Capped: &arbitrationv1.Capped{}}})
	case errors.Is(err, calls.ErrRejected):
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_Rejected{
			Rejected: &arbitrationv1.Rejected{Why: err.Error()},
		}})
	case errors.Is(err, calls.ErrUnavailable):
		return nil, connect.NewError(connect.CodeUnavailable, err)
	case errors.Is(err, calls.ErrUnknownTask), errors.Is(err, calls.ErrNoSubject), errors.Is(err, calls.ErrNoContent),
		errors.Is(err, calls.ErrBadSchema):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	switch out.Reply.Ending() {
	case calls.Refused:
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_Refused{
			Refused: &arbitrationv1.Refused{Category: out.Reply.Category},
		}})
	case calls.Stopped:
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_Stopped{
			Stopped: &arbitrationv1.Stopped{StopReason: out.Reply.StopReason},
		}})
	case calls.Finished:
	}
	answered := &arbitrationv1.Answered{}
	if out.Reply.Texted {
		answered.Text = proto.String(out.Reply.Text)
	}
	return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_Answered{Answered: answered}})
}

func answer(response *arbitrationv1.ArbitrateResponse) (*connect.Response[arbitrationv1.ArbitrateResponse], error) {
	return connect.NewResponse(response), nil
}
