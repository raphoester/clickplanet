// Package cpletterhead is the letterhead every mail of the game wears: an HTML shell in the game's colours and its
// plain-text twin, around one of two bodies, a Letter (a person's words, a code) or a Card (things to open). It holds
// no rule and no words but the game's name: each caller passes what it says, and cpmail sends it.
package cpletterhead

import (
	"fmt"
	"html"
	"strings"
)

// Written is a mail's body in its two forms: the HTML, and its plain-text twin, which every mail carries.
type Written struct {
	HTML string
	Text string
}

const home = "https://clickplanet.lol"

const (
	// The text face: Rubik where it is installed, else the reader's own. A mail client loads no web font.
	textFont = `Rubik,-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif`
	width    = 600
)

// A look is the letterhead's colours: the game's, or the sale's black and gold.
type look struct {
	ground      string
	groundImage string
	panel       string
	panelImage  string
	// An outline, and under it the hard shadow: a thicker bottom border, since a box-shadow is not drawn everywhere.
	panelBorder string
	panelBottom string
	box         string
	boxBorder   string
	boxBottom   string
}

var (
	gameLook = look{
		ground:      ground,
		groundImage: "radial-gradient(circle at 50% 0%," + groundGlow + "," + ground + " 70%)",
		panel:       panel,
		panelBorder: "3px solid " + ink,
		panelBottom: "8px solid " + ink,
		box:         panelRaised,
		boxBorder:   "2px solid " + ink,
		boxBottom:   "5px solid " + ink,
	}
	// The sale nudge's: everything on ink, a gold light behind the panel, outlines in gold. An ink shadow on ink is
	// not seen, so none is drawn.
	saleLook = look{
		ground:      ink,
		panel:       ink,
		panelImage:  "radial-gradient(circle at 50% 0%," + goldGlow + ",rgba(5,7,13,0) 60%)",
		panelBorder: "3px solid " + goldOnInk55,
		panelBottom: "3px solid " + goldOnInk55,
		box:         goldOnInk12,
		boxBorder:   "2px solid " + goldOnInk55,
		boxBottom:   "2px solid " + goldOnInk55,
	}
)

// page is the shell around a body: the wordmark over the panel, and the footer under it.
type page struct {
	look look
	// The panel's HTML, written by the body.
	panel string
	// Under the game's name and address; given HTML.
	footer string
}

func (p page) HTML() string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<meta name="color-scheme" content="dark"><meta name="supported-color-schemes" content="dark">` +
		`<meta name="x-apple-disable-message-reformatting"><title>ClickPlanet</title>` +
		`<style>:root{color-scheme:dark;supported-color-schemes:dark}` +
		`a[x-apple-data-detectors]{color:inherit!important;text-decoration:none!important}</style>` +
		`</head>`)
	fmt.Fprintf(&b, `<body style="margin:0;padding:0;background-color:%s;">`, p.look.ground)
	fmt.Fprintf(&b, `<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" bgcolor="%s" `+
		`style="background-color:%s;%s"><tr><td align="center" style="padding:24px 12px 32px;">`,
		p.look.ground, p.look.ground, backgroundImage(p.look.groundImage))
	fmt.Fprintf(&b, `<!--[if mso]><table role="presentation" width="%d" cellpadding="0" cellspacing="0" border="0">`+
		`<tr><td><![endif]-->`, width)
	fmt.Fprintf(&b, `<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" `+
		`style="width:100%%;max-width:%dpx;">`, width)

	fmt.Fprintf(&b, `<tr><td align="center" style="padding:0 0 20px;"><a href="%s" style="text-decoration:none;">`+
		`<img src="%s" width="%d" height="%d" alt="ClickPlanet" style="display:block;border:0;outline:none;`+
		`width:%dpx;height:%dpx;color:%s;font-family:%s;font-size:24px;font-weight:800;"></a></td></tr>`,
		home, wordmarkURL, wordmarkWidth, wordmarkHeight, wordmarkWidth, wordmarkHeight, gold, textFont)

	fmt.Fprintf(&b, `<tr><td><table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" `+
		`bgcolor="%s" style="background-color:%s;%sborder:%s;border-bottom:%s;border-radius:20px;`+
		`border-collapse:separate;"><tr><td style="padding:28px 20px;">%s</td></tr></table></td></tr>`,
		p.look.panel, p.look.panel, backgroundImage(p.look.panelImage), p.look.panelBorder, p.look.panelBottom, p.panel)

	fmt.Fprintf(&b, `<tr><td align="center" style="padding:20px 8px 0;font-family:%s;font-size:13px;line-height:20px;`+
		`color:%s;">ClickPlanet · <a href="%s" style="color:%s;text-decoration:underline;">clickplanet.lol</a>%s</td></tr>`,
		textFont, textMuted, home, textMuted, p.footer)

	b.WriteString(`</table><!--[if mso]></td></tr></table><![endif]--></td></tr></table></body></html>`)
	return b.String()
}

// The twin's footer: a signature, then what the body adds.
func signature(footer string) string {
	if footer == "" {
		return "-- \nClickPlanet\n" + home + "\n"
	}
	return "-- \nClickPlanet\n" + home + "\n\n" + footer + "\n"
}

func backgroundImage(image string) string {
	if image == "" {
		return ""
	}
	return "background-image:" + image + ";"
}

// escaped is a value as HTML text, its line breaks kept.
func escaped(value string) string {
	return strings.ReplaceAll(html.EscapeString(normalized(value)), "\n", "<br>")
}

func normalized(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
}

// rows is HTML blocks one under the other, with a gap between two.
func rows(gap int, blocks ...string) string {
	var b strings.Builder
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">`)
	first := true
	for _, block := range blocks {
		if block == "" {
			continue
		}
		padding := gap
		if first {
			padding = 0
		}
		first = false
		fmt.Fprintf(&b, `<tr><td style="padding-top:%dpx;">%s</td></tr>`, padding, block)
	}
	b.WriteString(`</table>`)
	return b.String()
}

// paragraphs is a twin's blocks with a blank line between two.
func paragraphs(blocks ...string) string {
	kept := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if block != "" {
			kept = append(kept, strings.TrimRight(block, "\n"))
		}
	}
	return strings.Join(kept, "\n\n") + "\n"
}
