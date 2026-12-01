package mail_clicked_handler

import (
	"context"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
)

type UseCase interface {
	Execute(ctx context.Context, id mailings.MailID) error
}

func New(useCase UseCase) MailClickedHandler {
	return MailClickedHandler{useCase: useCase}
}

// No token: a mail's links name no account, and a click tells nothing but that the mail was opened.
type MailClickedHandler struct {
	useCase UseCase
}

func (h MailClickedHandler) MailClicked(
	ctx context.Context, req *connect.Request[promov1.MailClickedRequest],
) (*connect.Response[promov1.MailClickedResponse], error) {
	id, err := mailings.MailIDOf(req.Msg.GetMailId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, id); err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&promov1.MailClickedResponse{}), nil
}
