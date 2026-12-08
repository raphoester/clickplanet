package signin

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

var (
	ErrAddressDisposable = errors.New("this address is from a service that hands them out for nothing")
	ErrTooManyCodes      = errors.New("too many codes went to this address lately")
	ErrWrongCode         = errors.New("this is not the code that was sent")
)

type Address = cpmail.Address

type Blocklist interface {
	Disposable(domain string) bool
}

type Letter struct {
	subject string
	text    string
	html    string
}

func (l Letter) Subject() string {
	return l.subject
}

func (l Letter) Text() string {
	return l.text
}

func (l Letter) HTML() string {
	return l.html
}

// CodeLetter is the sign-in code on the letterhead's letter: plain, with no Unsubscribe.
func CodeLetter(code string) Letter {
	minutes := int(ChallengeTTL.Minutes())
	written := cpletterhead.Letter{Blocks: []cpletterhead.Block{
		cpletterhead.Paragraph("Your ClickPlanet sign-in code is:"),
		cpletterhead.Code(code),
		cpletterhead.Paragraph(fmt.Sprintf("It works for %d minutes, in the browser where you asked for it.", minutes)),
		cpletterhead.Paragraph("Did you not ask for it? Ignore this email. Nobody can sign in without the code."),
	}}.Written()
	return Letter{subject: fmt.Sprintf("Your ClickPlanet code: %s", code), text: written.Text, html: written.HTML}
}

type Mailer interface {
	Send(ctx context.Context, to Address, letter Letter) error
}
