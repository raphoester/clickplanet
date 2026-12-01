package mail_post

import (
	"context"
	"fmt"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes"
)

func New(mail cpmail.Mailer, from cpmail.Named, inbox notes.Inbox) *Post {
	return &Post{mail: mail, from: from, inbox: inbox}
}

type Post struct {
	mail  cpmail.Mailer
	from  cpmail.Named
	inbox notes.Inbox
}

// Send mails the answer on the letterhead's letter: the answer's paragraphs, then the note quoted.
func (p *Post) Send(ctx context.Context, letter notes.Letter) (cpmail.MessageID, error) {
	written := cpletterhead.Letter{Blocks: append(cpletterhead.Paragraphs(letter.Answer),
		cpletterhead.Quote(letter.Attribution, letter.Quoted))}.Written()
	id, err := p.mail.Send(ctx, cpmail.Mail{
		From: p.from, To: letter.To, ReplyTo: p.inbox.Of(letter.Note), Subject: letter.Subject,
		Text: written.Text, HTML: written.HTML, Headers: Threaded(letter.Thread),
	})
	if err != nil {
		return "", fmt.Errorf("%w: %w", notes.ErrNotSent, err)
	}
	return id, nil
}

func Threaded(thread []cpmail.MessageID) map[string]string {
	if len(thread) == 0 {
		return nil
	}
	references := make([]string, 0, len(thread))
	for _, id := range thread {
		references = append(references, id.Header())
	}
	return map[string]string{"In-Reply-To": thread[len(thread)-1].Header(), "References": strings.Join(references, " ")}
}
