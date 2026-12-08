package cpletterhead_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
)

const (
	hostile = `<i>"Bob" & 'Al'</i>`
	// html.EscapeString's.
	hostileEscaped = `&lt;i&gt;&#34;Bob&#34; &amp; &#39;Al&#39;&lt;/i&gt;`
)

func TestALettersTwinIsItsBlocksInOrderThenTheSignature(t *testing.T) {
	letter := cpletterhead.Letter{Blocks: append([]cpletterhead.Block{
		cpletterhead.Paragraph("Your code is:"),
		cpletterhead.Code("123456"),
	}, append(cpletterhead.Paragraphs("Hi Ada,\r\n\r\n\r\nFixed.\nReload the page.\n\n  \n"),
		cpletterhead.Quote("On 11 October 2026, you wrote:", "the globe is black\non my phone"))...)}

	assert.Equal(t, "Your code is:\n\n123456\n\nHi Ada,\n\nFixed.\nReload the page.\n\n"+
		"On 11 October 2026, you wrote:\n> the globe is black\n> on my phone\n\n"+
		"-- \nClickPlanet\nhttps://clickplanet.lol\n", letter.Written().Text)
}

func TestALettersBlocksAreDrawnInOrderWithTheirLineBreaks(t *testing.T) {
	written := cpletterhead.Letter{Blocks: []cpletterhead.Block{
		cpletterhead.Paragraph("first\nline"),
		cpletterhead.Code("123456"),
		cpletterhead.Quote("On 11 October 2026, you wrote:", "quoted"),
	}}.Written().HTML

	first := strings.Index(written, "first<br>line")
	code := strings.Index(written, "123456")
	attribution := strings.Index(written, "On 11 October 2026, you wrote:")
	quoted := strings.Index(written, "quoted")
	assert.Positive(t, first)
	assert.Less(t, first, code)
	assert.Less(t, code, attribution)
	assert.Less(t, attribution, quoted)
}

func TestEveryValueOfALetterIsEscaped(t *testing.T) {
	written := cpletterhead.Letter{Blocks: []cpletterhead.Block{
		cpletterhead.Paragraph(hostile),
		cpletterhead.Code(hostile),
		cpletterhead.Quote(hostile, hostile),
	}}.Written()

	assert.NotContains(t, written.HTML, "<i>")
	assert.Equal(t, 4, strings.Count(written.HTML, hostileEscaped))
	assert.Equal(t, 4, strings.Count(written.Text, hostile), "the twin is text: nothing in it is escaped")
}

func TestALetterHasNoUnsubscribe(t *testing.T) {
	written := cpletterhead.Letter{Blocks: []cpletterhead.Block{cpletterhead.Paragraph("Thanks!")}}.Written()

	assert.NotContains(t, written.HTML, "nsubscribe")
	assert.NotContains(t, written.Text, "nsubscribe")
}
