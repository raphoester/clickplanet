package letter_post_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/letters/letter_post"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes"
)

type stubMailer struct {
	sent []cpmail.Mail
}

func (s *stubMailer) Send(_ context.Context, mail cpmail.Mail) (cpmail.MessageID, error) {
	s.sent = append(s.sent, mail)
	return "sent@clickplanet.lol", nil
}

func TestALetterGoesFromTheInboxWithItsOwnAddressToReplyTo(t *testing.T) {
	mailer, inbox := &stubMailer{}, notes.NewInbox("support@clickplanet.lol")
	from := cpmail.Named{Address: "support@clickplanet.lol", Name: "ClickPlanet"}

	_, err := letter_post.New(mailer, from, inbox).Send(t.Context(), letters.Mail{
		Letter: letters.LetterID{15: 1}, To: "ada@example.com", Subject: "Re: Your flag", Text: "Thanks!\n\nCould you <crop> it?",
		Thread: []cpmail.MessageID{"l1@clickplanet.lol"},
	})
	require.NoError(t, err)

	require.Len(t, mailer.sent, 1)
	sent := mailer.sent[0]
	assert.Contains(t, sent.HTML, `alt="ClickPlanet"`, "on the letterhead")
	assert.Contains(t, sent.HTML, ">Could you &lt;crop&gt; it?</p>", "a paragraph each")
	assert.NotContains(t, sent.HTML, "nsubscribe", "a letter is not marketing")
	sent.HTML = ""
	assert.Equal(t, cpmail.Mail{
		From: from, To: "ada@example.com", ReplyTo: letters.AddressOf(inbox, letters.LetterID{15: 1}),
		Subject: "Re: Your flag", Text: "Thanks!\n\nCould you <crop> it?\n\n-- \nClickPlanet\nhttps://clickplanet.lol\n",
		Headers: map[string]string{"In-Reply-To": "<l1@clickplanet.lol>", "References": "<l1@clickplanet.lol>"},
	}, sent)
}
