// Package send_test_mail_usecase sends a step's mail to the calling operator's own address, with sample items: never
// kept, counted or capped.
package send_test_mail_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/write_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

var (
	ErrNoOperator = errors.New("nobody calls: a test mail goes to the calling operator, and the console listener has none")
	ErrNoAddress  = errors.New("the operator's account holds no address to send the test mail to")
)

type Writer interface {
	Write(ctx context.Context, in write_mail_usecase.In) (write_mail_usecase.Written, error)
}

type Addressees interface {
	Email(ctx context.Context, account accounts.AccountID) (cpmail.Address, bool, error)
}

func New(writer Writer, addressees Addressees, mailer cpmail.Mailer, from cpmail.Named, replyTo cpmail.Address) UseCase {
	return UseCase{writer: writer, addressees: addressees, mailer: mailer, from: from, replyTo: replyTo}
}

type UseCase struct {
	writer     Writer
	addressees Addressees
	mailer     cpmail.Mailer
	from       cpmail.Named
	replyTo    cpmail.Address
}

type In struct {
	Mail     write_mail_usecase.In
	Operator accounts.AccountID
}

type Out struct {
	To      cpmail.Address
	Subject string
}

func (u UseCase) Execute(ctx context.Context, in In) (Out, error) {
	if in.Operator == (accounts.AccountID{}) {
		return Out{}, ErrNoOperator
	}
	address, ok, err := u.addressees.Email(ctx, in.Operator)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the adapter names it.
	}
	if !ok {
		return Out{}, ErrNoAddress
	}
	mail := in.Mail
	mail.Account, mail.Reader = nil, &in.Operator
	written, err := u.writer.Write(ctx, mail)
	if err != nil {
		return Out{}, err //nolint:wrapcheck // the writer names it.
	}
	if _, err := u.mailer.Send(ctx, cpmail.Mail{
		From: u.from, To: address, ReplyTo: u.replyTo, Subject: written.Subject, Text: written.Text,
		HTML: written.HTML, Headers: written.Headers,
	}); err != nil {
		return Out{}, fmt.Errorf("failed to send the test mail: %w", err)
	}
	return Out{To: address, Subject: written.Subject}, nil
}
