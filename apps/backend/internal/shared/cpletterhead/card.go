package cpletterhead

import (
	"errors"
	"fmt"
	"html"
	"net/url"
	"strings"
)

// MaxRows is how many items a card lists, one row each; it links the rest with More.
const MaxRows = 5

var ErrLinkInvalid = errors.New("a mail's link is an absolute http or https URL")

// Card is a mail about things to open: one item as a big card (its picture, its name, the red button), or several as a
// row each (picture, name and the button), under a headline and a line, over a fine print. Its caller passes every word
// and link as it should read; the card decides nothing but how it looks.
type Card struct {
	Headline string
	Line     string
	Items    []Item
	// The red button's words: under one item, or on each row of several.
	Button string
	// Where the items past MaxRows are, in words the caller wrote for their count ("and 2 more").
	More Link
	Fine string
	// A running sale: the card wears its look, black and gold.
	Sale *Sale
	// What a marketing mail ends with; a card without one has no footer of its own.
	Footer *Footer
}

type Item struct {
	Name string
	// A public picture of it, which shows its name in its place where pictures are not shown.
	Picture string
	URL     string
}

type Link struct {
	Label string
	URL   string
}

// Sale is the sale nudge's look: the cut on a gold tag, each plan's price crossed out beside the sale's, and the time
// left, written when the mail is: a mail shows no live clock.
type Sale struct {
	Cut    string // "−50%"
	Plans  []Plan
	EndsIn string // "Ends in 2 days"
}

type Plan struct {
	Name string
	Was  string
	Now  string
}

type Footer struct {
	// Why the mail came, optional.
	Line        string
	Unsubscribe Link
}

func (c Card) Written() (Written, error) {
	if err := c.linkError(); err != nil {
		return Written{}, err
	}
	look := gameLook
	if c.Sale != nil {
		look = saleLook
	}
	return Written{
		HTML: page{look: look, panel: c.html(look), footer: c.Footer.html()}.HTML(),
		Text: c.plain(),
	}, nil
}

// Each item has its link and its picture; More and Unsubscribe may have none.
func (c Card) linkError() error {
	links := make([]string, 0, 2*len(c.Items))
	for _, item := range c.Items {
		links = append(links, item.URL, item.Picture)
	}
	if c.More.URL != "" {
		links = append(links, c.More.URL)
	}
	if c.Footer != nil && c.Footer.Unsubscribe.URL != "" {
		links = append(links, c.Footer.Unsubscribe.URL)
	}
	for _, link := range links {
		parsed, err := url.Parse(link)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return fmt.Errorf("%w: %q", ErrLinkInvalid, link)
		}
	}
	return nil
}

func (c Card) shown() []Item {
	if len(c.Items) > MaxRows {
		return c.Items[:MaxRows]
	}
	return c.Items
}

func (c Card) more() bool {
	return len(c.Items) > MaxRows && c.More.URL != ""
}

func (c Card) html(look look) string {
	blocks := []string{
		headline(c.Headline),
		c.Sale.tag(),
		line(c.Line),
	}
	switch len(c.Items) {
	case 0:
	case 1:
		blocks = append(blocks, look.bigItem(c.Items[0]))
	default:
		listed := make([]string, 0, MaxRows)
		for _, item := range c.shown() {
			listed = append(listed, look.row(item, c.Button))
		}
		blocks = append(blocks, rows(12, listed...))
		if c.more() {
			blocks = append(blocks, fmt.Sprintf(`<p style="margin:0;text-align:center;font-family:%s;font-size:16px;`+
				`line-height:24px;"><a href="%s" style="color:%s;font-weight:700;text-decoration:underline;">%s</a></p>`,
				textFont, attr(c.More.URL), gold, escaped(c.More.Label)))
		}
	}
	blocks = append(blocks, c.Sale.plans(), c.Sale.endsIn())
	if len(c.Items) == 1 && c.Button != "" {
		blocks = append(blocks, button(c.Items[0].URL, c.Button, 20, "14px 32px", "center"))
	}
	if c.Fine != "" {
		blocks = append(blocks, fmt.Sprintf(`<p style="margin:0;text-align:center;font-family:%s;font-size:13px;`+
			`line-height:19px;color:%s;">%s</p>`, textFont, textMuted, escaped(c.Fine)))
	}
	return rows(20, blocks...)
}

func headline(words string) string {
	if words == "" {
		return ""
	}
	return fmt.Sprintf(`<h1 style="margin:0;text-align:center;font-family:%s;font-size:28px;line-height:34px;`+
		`font-weight:800;color:%s;">%s</h1>`, textFont, gold, escaped(words))
}

func line(words string) string {
	if words == "" {
		return ""
	}
	return fmt.Sprintf(`<p style="margin:0;text-align:center;font-family:%s;font-size:16px;line-height:24px;`+
		`color:%s;">%s</p>`, textFont, textSoft, escaped(words))
}

// attr is a value as an attribute's.
func attr(value string) string {
	return html.EscapeString(normalized(value))
}

// labelled is a link in the twin, after its words.
func labelled(label, link string) string {
	if label == "" {
		return link
	}
	return label + ": " + link
}

func (l look) bigItem(item Item) string {
	return fmt.Sprintf(`<table role="presentation" align="center" cellpadding="0" cellspacing="0" border="0" `+
		`style="margin:0 auto;"><tr><td align="center"><a href="%s" style="text-decoration:none;">`+
		`<img src="%s" width="240" alt="%s" style="display:block;width:240px;max-width:100%%;height:auto;border:%s;`+
		`border-bottom:%s;border-radius:8px;color:%s;font-family:%s;font-size:16px;"></a></td></tr>`+
		`<tr><td align="center" style="padding-top:12px;font-family:%s;font-size:24px;line-height:30px;font-weight:800;`+
		`color:%s;">%s</td></tr></table>`,
		attr(item.URL), attr(item.Picture), attr(item.Name), l.boxBorder, l.boxBottom, textSoft, textFont,
		textFont, text, escaped(item.Name))
}

func (l look) row(item Item, label string) string {
	return fmt.Sprintf(`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" bgcolor="%s" `+
		`style="background-color:%s;border:%s;border-bottom:%s;border-radius:14px;border-collapse:separate;"><tr>`+
		`<td width="64" style="width:64px;padding:10px 0 10px 12px;"><a href="%s" style="text-decoration:none;">`+
		`<img src="%s" width="64" alt="%s" style="display:block;width:64px;height:auto;border:2px solid %s;`+
		`border-radius:4px;color:%s;font-family:%s;font-size:12px;"></a></td>`+
		`<td style="padding:10px 12px;font-family:%s;font-size:18px;line-height:24px;font-weight:700;color:%s;`+
		`word-break:break-word;">%s</td>`+
		`<td align="right" style="padding:10px 12px 10px 0;">%s</td></tr></table>`,
		l.box, l.box, l.boxBorder, l.boxBottom,
		attr(item.URL), attr(item.Picture), attr(item.Name), ink, textSoft, textFont,
		textFont, text, escaped(item.Name),
		button(item.URL, label, 15, "8px 16px", "right"))
}

// button is the red action button: an outline, and its hard shadow as a thicker bottom border.
func button(link, label string, size int, padding, align string) string {
	if label == "" {
		return ""
	}
	return fmt.Sprintf(`<table role="presentation" align="%s" cellpadding="0" cellspacing="0" border="0">`+
		`<tr><td align="center" bgcolor="%s" style="background-color:%s;border:3px solid %s;`+
		`border-bottom:7px solid %s;border-radius:14px;mso-padding-alt:%s;"><a href="%s" style="display:inline-block;`+
		`padding:%s;font-family:%s;font-size:%dpx;line-height:%dpx;font-weight:800;color:%s;text-decoration:none;`+
		`white-space:nowrap;">%s</a></td></tr></table>`,
		align, action, action, ink, ink, padding, attr(link), padding, textFont, size, size+4, text, escaped(label))
}

func (s *Sale) tag() string {
	if s == nil || s.Cut == "" {
		return ""
	}
	return fmt.Sprintf(`<table role="presentation" align="center" cellpadding="0" cellspacing="0" border="0" `+
		`bgcolor="%s" style="margin:0 auto;background-color:%s;border:3px solid %s;border-bottom:8px solid %s;`+
		`border-radius:20px 14px 14px 20px;border-collapse:separate;"><tr>`+
		`<td style="padding:6px 24px 2px 16px;border-top:4px solid %s;border-bottom:6px solid %s;border-radius:16px 10px 10px 16px;`+
		`font-family:%s;font-size:52px;line-height:60px;font-weight:900;color:%s;white-space:nowrap;">`+
		`<span style="display:inline-block;width:14px;height:14px;margin:0 16px 0 0;vertical-align:middle;`+
		`background-color:%s;border-radius:7px;"></span>%s</td></tr></table>`,
		gold, gold, ink, ink, goldLight, goldShade, textFont, goldInk, ink, escaped(s.Cut))
}

func (s *Sale) plans() string {
	if s == nil || len(s.Plans) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr>`)
	share := 100 / len(s.Plans)
	for _, plan := range s.Plans {
		fmt.Fprintf(&b, `<td width="%d%%" valign="top" style="padding:0 4px;">`+
			`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" bgcolor="%s" `+
			`style="background-color:%s;border:2px solid %s;border-radius:14px;border-collapse:separate;"><tr>`+
			`<td align="center" style="padding:8px 4px 12px;font-family:%s;">`+
			`<div style="font-size:15px;line-height:20px;font-weight:700;color:%s;">%s</div>`+
			`<div style="font-size:16px;line-height:22px;color:%s;text-decoration:line-through;">%s</div>`+
			`<div style="font-size:26px;line-height:32px;font-weight:800;color:%s;">%s</div>`+
			`</td></tr></table></td>`,
			share, goldOnInk12, goldOnInk12, goldOnInk55, textFont,
			textSoft, escaped(plan.Name), textFaint, escaped(plan.Was), gold, escaped(plan.Now))
	}
	b.WriteString(`</tr></table>`)
	return b.String()
}

func (s *Sale) endsIn() string {
	if s == nil || s.EndsIn == "" {
		return ""
	}
	return fmt.Sprintf(`<table role="presentation" align="center" cellpadding="0" cellspacing="0" border="0" `+
		`bgcolor="%s" style="margin:0 auto;background-color:%s;border:2px solid %s;border-radius:14px;`+
		`border-collapse:separate;"><tr><td style="padding:4px 12px;font-family:%s;font-size:16px;line-height:22px;`+
		`font-weight:700;color:%s;">%s</td></tr></table>`,
		goldOnInk12, goldOnInk12, goldOnInk45, textFont, goldLight, escaped(s.EndsIn))
}

func (f *Footer) html() string {
	if f == nil {
		return ""
	}
	var b strings.Builder
	if f.Line != "" {
		fmt.Fprintf(&b, `<br>%s`, escaped(f.Line))
	}
	if f.Unsubscribe.URL != "" {
		fmt.Fprintf(&b, `<br><a href="%s" style="color:%s;text-decoration:underline;">%s</a>`,
			attr(f.Unsubscribe.URL), textMuted, escaped(f.Unsubscribe.Label))
	}
	return b.String()
}

func (f *Footer) plain() string {
	if f == nil {
		return ""
	}
	var lines []string
	if f.Line != "" {
		lines = append(lines, normalized(f.Line))
	}
	if f.Unsubscribe.URL != "" {
		lines = append(lines, labelled(f.Unsubscribe.Label, f.Unsubscribe.URL))
	}
	return strings.Join(lines, "\n")
}

func (c Card) plain() string {
	blocks := []string{c.Headline, c.cut(), c.Line}
	switch len(c.Items) {
	case 0:
	case 1:
		blocks = append(blocks, c.Items[0].Name)
	default:
		for _, item := range c.shown() {
			blocks = append(blocks, item.Name+"\n"+labelled(c.Button, item.URL))
		}
		if c.more() {
			blocks = append(blocks, labelled(c.More.Label, c.More.URL))
		}
	}
	if c.Sale != nil {
		prices := make([]string, 0, len(c.Sale.Plans))
		for _, plan := range c.Sale.Plans {
			prices = append(prices, plan.Name+": "+plan.Was+" → "+plan.Now)
		}
		blocks = append(blocks, strings.Join(prices, "\n"), c.Sale.EndsIn)
	}
	if len(c.Items) == 1 && c.Button != "" {
		blocks = append(blocks, labelled(c.Button, c.Items[0].URL))
	}
	blocks = append(blocks, c.Fine, signature(c.Footer.plain()))
	for i, block := range blocks {
		blocks[i] = normalized(block)
	}
	return paragraphs(blocks...)
}

func (c Card) cut() string {
	if c.Sale == nil {
		return ""
	}
	return c.Sale.Cut
}
