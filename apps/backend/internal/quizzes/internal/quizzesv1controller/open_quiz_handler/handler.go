package open_quiz_handler

import (
	"context"

	"connectrpc.com/connect"
	quizzesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/quizzes/internal/quizzes/usecases/open_quiz_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/quizzes/internal/quizzesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type UseCase interface {
	Execute(ctx context.Context, in open_quiz_usecase.In) (open_quiz_usecase.Out, error)
}

func New(useCase UseCase, clock cptime.Clock) OpenQuizHandler {
	return OpenQuizHandler{useCase: useCase, clock: clock}
}

type OpenQuizHandler struct {
	useCase UseCase
	clock   cptime.Clock
}

func (h OpenQuizHandler) OpenQuiz(
	ctx context.Context,
	req *connect.Request[quizzesv1.OpenQuizRequest],
) (*connect.Response[quizzesv1.OpenQuizResponse], error) {
	out, err := h.useCase.Execute(ctx, open_quiz_usecase.In{Caller: caller.Of(ctx), Token: req.Msg.GetToken()})
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, open_quiz_usecase.ErrNoSuchQuiz)
	}

	return connect.NewResponse(&quizzesv1.OpenQuizResponse{
		Question:       out.Question,
		Choices:        out.Options,
		DeadlineUnixMs: out.Deadline.UnixMilli(),
		AnswerSeconds:  out.Window.Seconds(),
		LeftMs:         new(max(0, out.Deadline.Sub(h.clock.Now()).Milliseconds())),
	}), nil
}
