package cpletterhead

import (
	"fmt"
	"strings"
)

// Letter is a person's words or a code, kept plain: its blocks one under the other on the panel, between the
// letterhead's header and footer. It has no Unsubscribe: a letter is never marketing.
type Letter struct {
	Blocks []Block
}

// Block is one part of a letter: a paragraph, a code or a quote.
type Block struct {
	kind        blockKind
	text        string
	attribution string
}

type blockKind int

const (
	paragraphBlock blockKind = iota
	codeBlock
	quoteBlock
)

// Paragraph is one paragraph; a line break in it is kept.
func Paragraph(text string) Block {
	return Block{kind: paragraphBlock, text: text}
}

// Paragraphs is a text as a person writes it: a blank line between two paragraphs.
func Paragraphs(text string) []Block {
	var blocks []Block
	for _, part := range strings.Split(normalized(text), "\n\n") {
		if trimmed := strings.Trim(part, "\n"); strings.TrimSpace(trimmed) != "" {
			blocks = append(blocks, Paragraph(trimmed))
		}
	}
	return blocks
}

// Code is a code to type, set big on a box of its own.
func Code(code string) Block {
	return Block{kind: codeBlock, text: code}
}

// Quote is a text quoted under the line that says whose it is ("On 2 October 2026, you wrote:").
func Quote(attribution, text string) Block {
	return Block{kind: quoteBlock, text: text, attribution: attribution}
}

func (l Letter) Written() Written {
	htmls := make([]string, 0, len(l.Blocks))
	texts := make([]string, 0, len(l.Blocks))
	for _, block := range l.Blocks {
		htmls = append(htmls, block.html())
		texts = append(texts, block.plain())
	}
	return Written{
		HTML: page{look: gameLook, panel: rows(16, htmls...)}.HTML(),
		Text: paragraphs(append(texts, signature(""))...),
	}
}

func (b Block) html() string {
	switch b.kind {
	case codeBlock:
		return fmt.Sprintf(`<table role="presentation" align="center" cellpadding="0" cellspacing="0" border="0" `+
			`bgcolor="%s" style="margin:4px auto;background-color:%s;border:%s;border-bottom:%s;border-radius:14px;`+
			`border-collapse:separate;"><tr><td style="padding:12px 24px 12px 30px;font-family:%s;font-size:36px;`+
			`line-height:44px;font-weight:700;letter-spacing:6px;color:%s;">%s</td></tr></table>`,
			gameLook.box, gameLook.box, gameLook.boxBorder, gameLook.boxBottom, textFont, gold, escaped(b.text))
	case quoteBlock:
		return fmt.Sprintf(`<p style="margin:0 0 8px;font-family:%s;font-size:14px;line-height:20px;color:%s;">%s</p>`+
			`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0"><tr>`+
			`<td style="border-left:3px solid %s;padding:2px 0 2px 12px;font-family:%s;font-size:15px;line-height:22px;`+
			`color:%s;">%s</td></tr></table>`,
			textFont, textMuted, escaped(b.attribution), textFaint, textFont, textSoft, escaped(b.text))
	default:
		return fmt.Sprintf(`<p style="margin:0;font-family:%s;font-size:16px;line-height:24px;color:%s;">%s</p>`,
			textFont, text, escaped(b.text))
	}
}

func (b Block) plain() string {
	switch b.kind {
	case quoteBlock:
		return b.attribution + "\n> " + strings.ReplaceAll(normalized(b.text), "\n", "\n> ")
	default:
		return normalized(b.text)
	}
}
