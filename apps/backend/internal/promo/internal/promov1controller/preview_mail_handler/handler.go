package preview_mail_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/write_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/scenariomessage"
)

type Writer interface {
	Write(ctx context.Context, in write_mail_usecase.In) (write_mail_usecase.Written, error)
}

func New(writer Writer) PreviewMailHandler {
	return PreviewMailHandler{writer: writer}
}

type PreviewMailHandler struct {
	writer Writer
}

func (h PreviewMailHandler) PreviewMail(
	ctx context.Context, req *connect.Request[promov1.PreviewMailRequest],
) (*connect.Response[promov1.PreviewMailResponse], error) {
	in, err := Of(req.Msg.GetScenario(), req.Msg.GetStep(), req.Msg.GetVersion(), req.Msg.GetLanguage())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if req.Msg.GetAccountId() != "" {
		account, err := accounts.IDOf(req.Msg.GetAccountId())
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		in.Account = &account
	}
	written, err := h.writer.Write(ctx, in)
	if err != nil {
		return nil, Refusal(err)
	}
	return connect.NewResponse(&promov1.PreviewMailResponse{
		Subject: written.Subject, Html: written.HTML, Text: written.Text, Language: string(written.Language),
	}), nil
}

var ErrNoVersion = errors.New("no version: one, several, saleOne or saleSeveral")

// Of is a step's mail as the operator names it.
func Of(scenario string, step uint32, version promov1.MailVersionKind, language string) (write_mail_usecase.In, error) {
	kind, ok := scenariomessage.KindOf(version)
	if !ok {
		return write_mail_usecase.In{}, ErrNoVersion
	}
	return write_mail_usecase.In{
		Scenario: scenario, Step: int(step), Kind: kind, Language: scenarios.Tag(language),
	}, nil
}

// Refusal is the code of what the writer refused.
func Refusal(err error) error {
	switch {
	case errors.Is(err, scenarios.ErrUnknownScenario), errors.Is(err, scenarios.ErrUnknownStep):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, write_mail_usecase.ErrNotInAudience):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, write_mail_usecase.ErrUnknownKind):
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	return err
}
