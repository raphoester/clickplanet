package mail_post_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes/mail_post"
)

type stubMailer struct {
	sent []cpmail.Mail
	err  error
}

func (s *stubMailer) Send(_ context.Context, mail cpmail.Mail) (cpmail.MessageID, error) {
	s.sent = append(s.sent, mail)
	return "sent@clickplanet.lol", s.err
}

var (
	from  = cpmail.Named{Address: "support@clickplanet.lol", Name: "ClickPlanet"}
	inbox = notes.NewInbox("support@clickplanet.lol")
)

func TestAnAnswerGoesFromTheInboxWithTheNotesOwnAddressToReplyTo(t *testing.T) {
	mailer := &stubMailer{}

	id, err := mail_post.New(mailer, from, inbox).Send(t.Context(), notes.Letter{
		Note: notes.NoteID{15: 1}, To: "ada@example.com", Subject: "Re: your idea", Answer: "Thanks!",
		Attribution: "On 11 October 2026, you wrote:", Quoted: "a dark mode",
	})

	require.NoError(t, err)
	assert.Equal(t, cpmail.MessageID("sent@clickplanet.lol"), id)
	require.Len(t, mailer.sent, 1)
	sent := mailer.sent[0]
	sent.HTML = ""
	assert.Equal(t, cpmail.Mail{
		From: from, To: "ada@example.com", ReplyTo: inbox.Of(notes.NoteID{15: 1}), Subject: "Re: your idea",
		Text: "Thanks!\n\nOn 11 October 2026, you wrote:\n> a dark mode\n\n-- \nClickPlanet\nhttps://clickplanet.lol\n",
	}, sent)
}

func TestAnAnswerIsALetterOnTheLetterheadWithItsParagraphsAndTheNoteQuoted(t *testing.T) {
	mailer := &stubMailer{}

	_, err := mail_post.New(mailer, from, inbox).Send(t.Context(), notes.Letter{
		To: "ada@example.com", Answer: "Hi Ada,\n\nFixed <now>.", Attribution: "On 11 October 2026, you wrote:",
		Quoted: "the globe is black\non my phone",
	})

	require.NoError(t, err)
	html := mailer.sent[0].HTML
	assert.Contains(t, html, `alt="ClickPlanet"`)
	assert.Contains(t, html, ">Hi Ada,</p>")
	assert.Contains(t, html, ">Fixed &lt;now&gt;.</p>")
	assert.Contains(t, html, ">the globe is black<br>on my phone</td>")
	assert.NotContains(t, html, "nsubscribe", "an answer is not marketing")
}

func TestALaterAnswerRepliesToTheLastMailAndReferencesThemAll(t *testing.T) {
	mailer := &stubMailer{}

	_, err := mail_post.New(mailer, from, inbox).Send(t.Context(), notes.Letter{
		Note: notes.NoteID{15: 1}, To: "ada@example.com", Subject: "Re: your idea", Answer: "Done.",
		Thread: []cpmail.MessageID{"a1@clickplanet.lol", "r1@mail.example.com"},
	})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"In-Reply-To": "<r1@mail.example.com>",
		"References":  "<a1@clickplanet.lol> <r1@mail.example.com>",
	}, mailer.sent[0].Headers)
}

func TestAMailThatCouldNotBeSentIsNotSent(t *testing.T) {
	_, err := mail_post.New(&stubMailer{err: assert.AnError}, from, inbox).Send(t.Context(), notes.Letter{To: "ada@example.com"})

	require.ErrorIs(t, err, notes.ErrNotSent)
	require.ErrorIs(t, err, assert.AnError)
}
