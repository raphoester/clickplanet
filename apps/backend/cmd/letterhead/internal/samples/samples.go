// Package samples is a mail of each shape the letterhead draws, with words and pictures like the real ones: the letters
// (a code, an answer that quotes the note) and the cards (one flag, several, each again on sale).
package samples

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

type Sample struct {
	Name    string
	Subject string
	Written cpletterhead.Written
}

// Flags opened on the game, whose pictures are public.
var flags = []cpletterhead.Item{
	{Name: "Brittany", Picture: picture("ed47508c67e67af2c0711725441736fbe62b614fb9b9c587a05efc51023c3eb6")},
	{Name: "Sacrum Imperium Romanum", Picture: picture("1e4b522afaf726cb52ec484c85a0859b12e62629bc58837a76c585a1af34ba77")},
	{Name: "Corsica", Picture: picture("5632f7666ecd4094ddf4533bfc4cea70a8b8fa2cb96f4ab1cf6fe93456359fea")},
	{Name: "Sardinia", Picture: picture("30138ae3846540681d8d854a955a998a23abda747dd0f2872435915c797310de")},
	{Name: "Wales", Picture: picture("625234995a5a9c1da4e98805b1f62053d49ee570cc82c79494ae5e6914fb32d5")},
	{Name: "Scotland", Picture: picture("e044e22d0d52a24b10503b26b85c66d0c9223e2ddd07842b65d0c9b00ab0a5f8")},
	{Name: "England", Picture: picture("a5bbe1742db6aa08e5850c063ca9feb11b17c99fbf2546f07ed1f2e57bb44edb")},
}

func picture(sha string) string {
	return "https://media.clickplanet.lol/flags/pictures/" + sha + ".png"
}

var sale = &cpletterhead.Sale{
	Cut:    "−50%",
	Plans:  []cpletterhead.Plan{{Name: "Week", Was: "€2", Now: "€1"}, {Name: "Month", Was: "€5", Now: "€2.50"}, {Name: "Year", Was: "€40", Now: "€20"}},
	EndsIn: "Ends in 2 days",
}

// All is every shape, in the words of docs/emails.md's first scenario for the cards.
func All() ([]Sample, error) {
	samples := []Sample{
		{Name: "letter-code", Subject: "Your ClickPlanet code: 482913", Written: cpletterhead.Letter{Blocks: []cpletterhead.Block{
			cpletterhead.Paragraph("Your ClickPlanet sign-in code is:"),
			cpletterhead.Code("482913"),
			cpletterhead.Paragraph("It works for 10 minutes, in the browser where you asked for it."),
			cpletterhead.Paragraph("Did you not ask for it? Ignore this email. Nobody can sign in without the code."),
		}}.Written()},
		{Name: "letter-answer", Subject: "Re: your bug report", Written: cpletterhead.Letter{Blocks: append(
			cpletterhead.Paragraphs("Hi Ada,\n\nThanks for the report: the phone dropped the globe's texture. It is fixed.\n"+
				"Reload the page and the globe comes back.\n\nRaphaël"),
			cpletterhead.Quote("On 11 October 2026, you wrote:", "the globe is black\non my phone"),
		)}.Written()},
	}
	for _, card := range []struct {
		name, subject string
		card          cpletterhead.Card
	}{
		{"card-one", "Brittany is waiting!", one(nil, "Brittany is waiting!")},
		{"card-several", "Your flags are waiting!", several(nil, "Your flags are waiting!")},
		{"card-sale-one", "Last day: −50% on Brittany", one(sale, "Last day: −50% on Brittany")},
		{"card-sale-several", "−50% on your flags", several(sale, "−50% on your flags")},
	} {
		written, err := card.card.Written()
		if err != nil {
			return nil, fmt.Errorf("failed to write %s: %w", card.name, err)
		}
		samples = append(samples, Sample{Name: card.name, Subject: card.subject, Written: written})
	}
	return samples, nil
}

func one(sale *cpletterhead.Sale, headline string) cpletterhead.Card {
	line := "Approved. Pay and it goes on the map at its capital."
	if sale != nil {
		line += " The sale ends in 2 days."
	}
	return card(flags[:1], sale, headline, line, "Open my flag")
}

func several(sale *cpletterhead.Sale, headline string) cpletterhead.Card {
	line := "Approved. Pay and they go on the map at their capitals."
	if sale != nil {
		line += " The sale ends in 2 days."
	}
	return card(flags, sale, headline, line, "Open")
}

func card(items []cpletterhead.Item, sale *cpletterhead.Sale, headline, line, button string) cpletterhead.Card {
	linked := make([]cpletterhead.Item, 0, len(items))
	for i, item := range items {
		item.URL = fmt.Sprintf("https://clickplanet.lol/play?submission=sample-%d", i+1)
		linked = append(linked, item)
	}
	return cpletterhead.Card{
		Headline: headline, Line: line, Items: linked, Button: button, Sale: sale,
		More: cpletterhead.Link{
			Label: fmt.Sprintf("and %d more", len(items)-cpletterhead.MaxRows),
			URL:   "https://clickplanet.lol/play?shop=flags",
		},
		Fine: "Until it's paid, another player can take the name.",
		Footer: &cpletterhead.Footer{
			Line:        "You get this because you made a flag on ClickPlanet.",
			Unsubscribe: cpletterhead.Link{Label: "Unsubscribe", URL: "https://clickplanet.lol/emails?k=sample"},
		},
	}
}

// Write writes each sample's HTML and text into the folder, and answers the files.
func Write(folder string, samples []Sample) ([]string, error) {
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return nil, fmt.Errorf("failed to make %s: %w", folder, err)
	}
	files := make([]string, 0, 2*len(samples))
	for _, sample := range samples {
		for _, part := range []struct{ extension, content string }{{".html", sample.Written.HTML}, {".txt", sample.Written.Text}} {
			file := filepath.Join(folder, sample.Name+part.extension)
			if err := os.WriteFile(file, []byte(part.content), 0o600); err != nil {
				return nil, fmt.Errorf("failed to write %s: %w", file, err)
			}
			files = append(files, file)
		}
	}
	return files, nil
}

// Send mails each sample to one address, and answers the ids sent.
func Send(ctx context.Context, mailer cpmail.Mailer, from cpmail.Named, to cpmail.Address, samples []Sample) ([]cpmail.MessageID, error) {
	ids := make([]cpmail.MessageID, 0, len(samples))
	for _, sample := range samples {
		id, err := mailer.Send(ctx, cpmail.Mail{
			From: from, To: to, Subject: "[letterhead] " + sample.Subject, Text: sample.Written.Text, HTML: sample.Written.HTML,
		})
		if err != nil {
			return ids, fmt.Errorf("failed to send %s: %w", sample.Name, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
