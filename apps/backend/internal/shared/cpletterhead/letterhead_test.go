package cpletterhead_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
)

var (
	images  = regexp.MustCompile(`<img [^>]*>`)
	withAlt = regexp.MustCompile(` alt="[^"]+"`)
)

func everyBody(t *testing.T) map[string]cpletterhead.Written {
	t.Helper()

	onSale := card(flags(3))
	onSale.Sale = sale
	return map[string]cpletterhead.Written{
		"a letter":        cpletterhead.Letter{Blocks: []cpletterhead.Block{cpletterhead.Code("123456")}}.Written(),
		"a card of one":   written(t, card(flags(1))),
		"a card of seven": written(t, card(flags(7))),
		"a card on sale":  written(t, onSale),
	}
}

func TestEveryMailIsDrawnTheWayMailClientsDrawIt(t *testing.T) {
	for name, w := range everyBody(t) {
		assert.Contains(t, w.HTML, `<meta name="color-scheme" content="dark">`, name)
		assert.Contains(t, w.HTML, "max-width:600px;", name)
		assert.Contains(t, w.HTML, `<!--[if mso]><table role="presentation" width="600"`, name, "Outlook takes no max-width")
		assert.NotContains(t, w.HTML, "box-shadow", name, "the hard shadow is a thicker bottom border")
		assert.NotContains(t, w.HTML, "<script", name)
		assert.NotContains(t, w.HTML, "<link", name, "no web font: a client loads none, and it would tell who opened it")
		for _, image := range images.FindAllString(w.HTML, -1) {
			assert.Regexp(t, withAlt, image, name)
		}
	}
}

func TestEveryMailWearsTheWordmarkAndEndsWithTheGamesAddress(t *testing.T) {
	for name, w := range everyBody(t) {
		assert.Regexp(t, `<a href="https://clickplanet.lol" [^>]*><img src="https://clickplanet.lol/static/mail/wordmark-[0-9a-f]{8}\.png" `+
			`width="\d+" height="\d+" alt="ClickPlanet"`, w.HTML, name)
		assert.Contains(t, w.HTML, `ClickPlanet · <a href="https://clickplanet.lol"`, name)
		assert.Contains(t, w.Text, "\n-- \nClickPlanet\nhttps://clickplanet.lol\n", name)
	}
}
