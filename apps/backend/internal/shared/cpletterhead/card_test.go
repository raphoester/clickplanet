package cpletterhead_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
)

func flags(n int) []cpletterhead.Item {
	items := make([]cpletterhead.Item, 0, n)
	for i := range n {
		items = append(items, cpletterhead.Item{
			Name:    fmt.Sprintf("Flag %d", i+1),
			Picture: fmt.Sprintf("https://media.clickplanet.lol/flags/%d.png", i+1),
			URL:     fmt.Sprintf("https://clickplanet.lol/play?submission=%d", i+1),
		})
	}
	return items
}

func card(items []cpletterhead.Item) cpletterhead.Card {
	return cpletterhead.Card{
		Headline: "Your flags are waiting!",
		Line:     "Approved. Pay and they go on the map at their capitals.",
		Items:    items,
		Button:   "Open",
		More:     cpletterhead.Link{Label: "and 2 more", URL: "https://clickplanet.lol/play?shop=flags"},
		Fine:     "Until it's paid, another player can take the name.",
	}
}

func written(t *testing.T, c cpletterhead.Card) cpletterhead.Written {
	t.Helper()

	w, err := c.Written()
	require.NoError(t, err)
	return w
}

var sale = &cpletterhead.Sale{
	Cut:    "−50%",
	Plans:  []cpletterhead.Plan{{Name: "Month", Was: "€5", Now: "€2.50"}, {Name: "Year", Was: "€40", Now: "€20"}},
	EndsIn: "Ends in 2 days",
}

func TestOneItemIsABigCardWithTheButtonUnderIt(t *testing.T) {
	one := card(flags(1))
	one.Headline, one.Button = "Flag 1 is waiting!", "Open my flag"

	w := written(t, one)

	assert.Contains(t, w.HTML, `<img src="https://media.clickplanet.lol/flags/1.png" width="240" alt="Flag 1"`)
	assert.Equal(t, 1, strings.Count(w.HTML, "Open my flag"))
	assert.Equal(t, 2, strings.Count(w.HTML, `href="https://clickplanet.lol/play?submission=1"`), "the picture and the button")
	assert.Equal(t, "Flag 1 is waiting!\n\nApproved. Pay and they go on the map at their capitals.\n\nFlag 1\n\n"+
		"Open my flag: https://clickplanet.lol/play?submission=1\n\nUntil it's paid, another player can take the name.\n\n"+
		"-- \nClickPlanet\nhttps://clickplanet.lol\n", w.Text)
}

func TestSeveralItemsAreARowEachUpToFiveAndTheRestBehindMore(t *testing.T) {
	w := written(t, card(flags(7)))

	assert.Equal(t, cpletterhead.MaxRows, strings.Count(w.HTML, ">Open</a>"))
	assert.Contains(t, w.HTML, "Flag 5")
	assert.NotContains(t, w.HTML, "Flag 6")
	assert.Contains(t, w.HTML, `href="https://clickplanet.lol/play?shop=flags"`)
	assert.Equal(t, "Your flags are waiting!\n\nApproved. Pay and they go on the map at their capitals.\n\n"+
		"Flag 1\nOpen: https://clickplanet.lol/play?submission=1\n\nFlag 2\nOpen: https://clickplanet.lol/play?submission=2\n\n"+
		"Flag 3\nOpen: https://clickplanet.lol/play?submission=3\n\nFlag 4\nOpen: https://clickplanet.lol/play?submission=4\n\n"+
		"Flag 5\nOpen: https://clickplanet.lol/play?submission=5\n\nand 2 more: https://clickplanet.lol/play?shop=flags\n\n"+
		"Until it's paid, another player can take the name.\n\n-- \nClickPlanet\nhttps://clickplanet.lol\n", w.Text)

	five := written(t, card(flags(5)))
	assert.Equal(t, 5, strings.Count(five.HTML, ">Open</a>"))
	assert.NotContains(t, five.HTML, "and 2 more")
	assert.NotContains(t, five.Text, "and 2 more")
}

func TestASaleWearsBlackAndGoldWithEachPriceCrossedOut(t *testing.T) {
	plain := written(t, card(flags(2)))
	onSale := card(flags(2))
	onSale.Sale = sale

	w := written(t, onSale)

	assert.Contains(t, w.HTML, `<body style="margin:0;padding:0;background-color:#05070D;">`, "on ink")
	assert.Contains(t, plain.HTML, `<body style="margin:0;padding:0;background-color:#0B1226;">`, "on the navy ground")
	assert.Contains(t, w.HTML, "−50%</td>")
	assert.Contains(t, w.HTML, `text-decoration:line-through;">€5</div>`)
	assert.Contains(t, w.HTML, `">€2.50</div>`)
	assert.Contains(t, w.HTML, "Ends in 2 days")
	assert.NotContains(t, plain.HTML, "line-through")
	assert.Equal(t, "Your flags are waiting!\n\n−50%\n\nApproved. Pay and they go on the map at their capitals.\n\n"+
		"Flag 1\nOpen: https://clickplanet.lol/play?submission=1\n\nFlag 2\nOpen: https://clickplanet.lol/play?submission=2\n\n"+
		"Month: €5 → €2.50\nYear: €40 → €20\n\nEnds in 2 days\n\nUntil it's paid, another player can take the name.\n\n"+
		"-- \nClickPlanet\nhttps://clickplanet.lol\n", w.Text)
}

func TestTheFooterIsThereOnlyWhenGiven(t *testing.T) {
	without := written(t, card(flags(1)))
	assert.NotContains(t, without.HTML, "nsubscribe")
	assert.NotContains(t, without.Text, "nsubscribe")

	footed := card(flags(1))
	footed.Footer = &cpletterhead.Footer{
		Line:        "You get this because you made a flag.",
		Unsubscribe: cpletterhead.Link{Label: "Unsubscribe", URL: "https://clickplanet.lol/emails?k=key"},
	}
	w := written(t, footed)

	assert.Contains(t, w.HTML, "You get this because you made a flag.")
	assert.Regexp(t, `<a href="https://clickplanet.lol/emails\?k=key" [^>]*>Unsubscribe</a>`, w.HTML)
	assert.True(t, strings.HasSuffix(w.Text, "-- \nClickPlanet\nhttps://clickplanet.lol\n\n"+
		"You get this because you made a flag.\nUnsubscribe: https://clickplanet.lol/emails?k=key\n"), w.Text)
}

func TestEveryValueOfACardIsEscaped(t *testing.T) {
	link := `https://clickplanet.lol/?a=<i>&b="x"`
	linkEscaped := `https://clickplanet.lol/?a=&lt;i&gt;&amp;b=&#34;x&#34;`
	item := cpletterhead.Item{Name: hostile, Picture: link, URL: link}
	plan := cpletterhead.Plan{Name: hostile, Was: hostile, Now: hostile}
	c := cpletterhead.Card{
		Headline: hostile, Line: hostile, Items: []cpletterhead.Item{item}, Button: hostile, Fine: hostile,
		Sale:   &cpletterhead.Sale{Cut: hostile, Plans: []cpletterhead.Plan{plan}, EndsIn: hostile},
		Footer: &cpletterhead.Footer{Line: hostile, Unsubscribe: cpletterhead.Link{Label: hostile, URL: link}},
	}

	one := written(t, c)
	c.Items = append([]cpletterhead.Item{item}, flags(cpletterhead.MaxRows)...)
	c.More = cpletterhead.Link{Label: hostile, URL: link}
	several := written(t, c)

	for name, w := range map[string]cpletterhead.Written{"one": one, "several": several} {
		assert.NotContains(t, w.HTML, "<i>", name)
		assert.NotContains(t, w.HTML, `"x"`, name)
	}
	// The headline, the line, the cut, the plan's three, the time left, the fine print, the footer's two; the item's
	// name and its picture's alt, and the button.
	assert.Equal(t, 13, strings.Count(one.HTML, hostileEscaped))
	assert.Equal(t, 4, strings.Count(one.HTML, linkEscaped), "the picture, its link, the button, unsubscribe")
	// The ten around the items; the item's name and alt, each row's button, and More.
	assert.Equal(t, 10+2+cpletterhead.MaxRows+1, strings.Count(several.HTML, hostileEscaped))
	assert.Equal(t, 5, strings.Count(several.HTML, linkEscaped), "the picture, its link, the button, more, unsubscribe")
}

func TestALinkThatIsNotAnAbsoluteWebURLIsRefused(t *testing.T) {
	for _, link := range []string{"javascript:alert(1)", "/play?submission=1", "mailto:a@example.com", "https://", "data:image/png;base64,AA"} {
		for name, broken := range map[string]func(c *cpletterhead.Card){
			"an item's":   func(c *cpletterhead.Card) { c.Items[0].URL = link },
			"a picture's": func(c *cpletterhead.Card) { c.Items[0].Picture = link },
			"more's":      func(c *cpletterhead.Card) { c.More.URL = link },
			"unsubscribe's": func(c *cpletterhead.Card) {
				c.Footer = &cpletterhead.Footer{Unsubscribe: cpletterhead.Link{Label: "Unsubscribe", URL: link}}
			},
		} {
			c := card(flags(1))
			broken(&c)

			_, err := c.Written()

			require.ErrorIs(t, err, cpletterhead.ErrLinkInvalid, "%s %s", name, link)
		}
	}

	for name, broken := range map[string]func(c *cpletterhead.Card){
		"an item with no link":    func(c *cpletterhead.Card) { c.Items[0].URL = "" },
		"an item with no picture": func(c *cpletterhead.Card) { c.Items[0].Picture = "" },
	} {
		c := card(flags(1))
		broken(&c)

		_, err := c.Written()

		require.ErrorIs(t, err, cpletterhead.ErrLinkInvalid, name)
	}
	c := card(flags(1))
	c.More = cpletterhead.Link{}
	c.Footer = &cpletterhead.Footer{Line: "You get this because you made a flag."}
	_, err := c.Written()
	require.NoError(t, err, "More and Unsubscribe are optional")
}
