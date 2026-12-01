// Package mails writes a marketing mail onto the letterhead's card: a step's words in one version, filled with what
// it is about and the sale, every link carrying the mail's id, and what every marketing mail ends with, the
// Unsubscribe link and the one-click headers, which no scenario edits.
package mails

import (
	"fmt"
	"net/url"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
)

// The footer's words, the game's own: no edit removes the way out.
const (
	unsubscribe = "Unsubscribe"
	why         = "You get this mail because you play ClickPlanet with this address."
)

// Links are where a mail's links go.
type Links struct {
	// The game's origin, such as https://clickplanet.lol: the Unsubscribe page is at /emails.
	Page string
	// The one-click unsubscribe on the public listener, https://api.clickplanet.lol/promo/unsubscribe.
	OneClick string
}

// Letter is what one mail says and is about.
type Letter struct {
	Words scenarios.Version
	Kind  scenarios.Kind
	// Every item the audience names when it goes, the newest first.
	Items []audiences.Item
	// The audience's page of every item, for the ones past the five a mail lists.
	More string
	// Nil while none runs.
	Sale *sales.Sale
	Mail mailings.MailID
	Key  keys.Key
	Now  time.Time
}

// Composed is a mail but its sender and its address.
type Composed struct {
	Subject string
	HTML    string
	Text    string
	Headers map[string]string
}

func (l Links) Compose(letter Letter) (Composed, error) {
	values := scenarios.Values{Count: len(letter.Items), More: max(0, len(letter.Items)-cpletterhead.MaxRows)}
	if len(letter.Items) == 1 {
		values.Flag = letter.Items[0].Name()
	}
	var look *cpletterhead.Sale
	if letter.Sale != nil {
		values.SalePercent, values.SaleEndsIn = letter.Sale.Percent(), letter.Sale.EndsIn(letter.Now)
		look = letter.Sale.Look(letter.Now)
	}
	words := letter.Words.Filled(values)

	items := make([]cpletterhead.Item, 0, len(letter.Items))
	for _, item := range letter.Items {
		link, err := withMail(item.Link(), letter.Mail)
		if err != nil {
			return Composed{}, err
		}
		items = append(items, cpletterhead.Item{Name: item.Name(), Picture: item.Picture(), URL: link})
	}
	more, err := withMail(letter.More, letter.Mail)
	if err != nil {
		return Composed{}, err
	}
	written, err := cpletterhead.Card{
		Headline: words.Headline, Line: words.Line, Items: items, Button: words.Button,
		More: cpletterhead.Link{Label: words.More, URL: more}, Fine: words.Fine, Sale: look,
		Footer: &cpletterhead.Footer{
			Line: why, Unsubscribe: cpletterhead.Link{Label: unsubscribe, URL: l.Page + "/emails?k=" + string(letter.Key)},
		},
	}.Written()
	if err != nil {
		return Composed{}, fmt.Errorf("failed to write the mail: %w", err)
	}
	return Composed{
		Subject: words.Subject, HTML: written.HTML, Text: written.Text,
		// RFC 8058: Gmail and Yahoo show their own Unsubscribe, and post it from their servers.
		Headers: map[string]string{
			"List-Unsubscribe":      "<" + l.OneClick + "?k=" + string(letter.Key) + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
	}, nil
}

// withMail is a link with the mail's id, the m the page tells promo the first click with.
func withMail(link string, mail mailings.MailID) (string, error) {
	parsed, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("an item's link %q is no address: %w", link, err)
	}
	query := parsed.Query()
	query.Set("m", mail.String())
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}
