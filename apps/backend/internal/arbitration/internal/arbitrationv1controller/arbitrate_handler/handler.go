package arbitrate_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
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
	task := decisions.Task(req.Msg.GetTaskName())
	instructions := make([]decisions.Instruction, 0, len(req.Msg.GetInstructions()))
	for _, instruction := range req.Msg.GetInstructions() {
		instructions = append(instructions, decisions.Instruction{Text: instruction.GetText(), Cached: instruction.GetCached()})
	}
	out, err := h.useCase.Execute(ctx, decisions.Question{
		Task: task, Subject: decisions.Subject(req.Msg.GetSubject()), Instructions: instructions,
		Content: req.Msg.GetContent(), Schema: req.Msg.GetAnswerSchema(),
	})
	switch {
	case errors.Is(err, cpanthropic.ErrNoKey), errors.Is(err, cpopenai.ErrNoKey):
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_NoKey{NoKey: &arbitrationv1.NoKey{}}})
	case errors.Is(err, decisions.ErrCapped):
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_Capped{Capped: &arbitrationv1.Capped{}}})
	case errors.Is(err, decisions.ErrInvalidRequest):
		return answer(&arbitrationv1.ArbitrateResponse{Outcome: &arbitrationv1.ArbitrateResponse_InvalidRequest{
			InvalidRequest: &arbitrationv1.InvalidRequest{Why: err.Error()},
		}})
	case errors.Is(err, decisions.ErrUnavailable):
		return nil, connect.NewError(connect.CodeUnavailable, err)
	case errors.Is(err, decisions.ErrUnknownTask), errors.Is(err, decisions.ErrNoSubject), errors.Is(err, decisions.ErrNoContent),
		errors.Is(err, decisions.ErrBadSchema):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the requester's fault.
	}
	switch out.Reply.Ending() {
	case decisions.Refused:
		return answer(&arbitrationv1.ArbitrateResponse{DecisionId: out.Decision.ID.String(), Outcome: &arbitrationv1.ArbitrateResponse_Refused{
			Refused: &arbitrationv1.Refused{Category: out.Reply.Category},
		}})
	case decisions.Stopped:
		return answer(&arbitrationv1.ArbitrateResponse{DecisionId: out.Decision.ID.String(), Outcome: &arbitrationv1.ArbitrateResponse_Stopped{
			Stopped: &arbitrationv1.Stopped{StopReason: out.Reply.StopReason},
		}})
	case decisions.Finished:
	}
	answered := &arbitrationv1.Answered{}
	if out.Reply.Texted {
		answered.Text = proto.String(out.Reply.Text)
	}
	return answer(&arbitrationv1.ArbitrateResponse{DecisionId: out.Decision.ID.String(), Outcome: &arbitrationv1.ArbitrateResponse_Answered{Answered: answered}})
}

func answer(response *arbitrationv1.ArbitrateResponse) (*connect.Response[arbitrationv1.ArbitrateResponse], error) {
	return connect.NewResponse(response), nil
}
