package send_test_mail_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/send_test_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/preview_mail_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type UseCase interface {
	Execute(ctx context.Context, in send_test_mail_usecase.In) (send_test_mail_usecase.Out, error)
}

func New(useCase UseCase) SendTestMailHandler {
	return SendTestMailHandler{useCase: useCase}
}

type SendTestMailHandler struct {
	useCase UseCase
}

func (h SendTestMailHandler) SendTestMail(
	ctx context.Context, req *connect.Request[promov1.SendTestMailRequest],
) (*connect.Response[promov1.SendTestMailResponse], error) {
	in, err := preview_mail_handler.Of(req.Msg.GetScenario(), req.Msg.GetStep(), req.Msg.GetVersion(), req.Msg.GetLanguage())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	out, err := h.useCase.Execute(ctx, send_test_mail_usecase.In{Mail: in, Operator: cpctx.GetOperator(ctx).Account()})
	switch {
	case errors.Is(err, send_test_mail_usecase.ErrNoOperator), errors.Is(err, send_test_mail_usecase.ErrNoAddress):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, preview_mail_handler.Refusal(err) //nolint:wrapcheck // a code, or the error net answers it.
	}
	return connect.NewResponse(&promov1.SendTestMailResponse{To: string(out.To), Subject: out.Subject}), nil
}
