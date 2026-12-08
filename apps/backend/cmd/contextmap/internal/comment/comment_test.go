package comment_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/comment"
)

var (
	before = arrows.Map{Modules: []string{"promo", "shop"}}
	after  = arrows.Map{
		Modules: []string{"promo", "shop"},
		Arrows:  []arrows.Arrow{{From: "promo", To: "shop", Kind: arrows.Calls, Items: []string{"InternalService/GetSale"}}},
	}
	images = comment.Images{Local: "https://assets/local", Full: "https://assets/full"}
)

func TestAnArrowTheBodyNamesIsExplained(t *testing.T) {
	body := "## Summary\nA sale.\n\n## Context map\n\n- `promo → shop`: a mail shows the sale.\n\n## Tests\npromo → nothing"

	text := comment.Text(arrows.Compare(before, after), images, body, false)

	assert.Contains(t, text, "| + | `promo → shop` | call (sync Connect) | +`InternalService/GetSale` | ✅ |")
	assert.NotContains(t, text, "does not name")
	assert.Contains(t, text, "![The local context map](https://assets/local.png)")
	assert.Contains(t, text, "[Open the SVG](https://assets/local.svg)")
}

func TestAnArrowNamedOutsideTheSectionIsNotExplained(t *testing.T) {
	body := "## Summary\npromo -> shop\n\n## Context map\nNothing new."

	text := comment.Text(arrows.Compare(before, after), images, body, false)

	assert.Contains(t, text, "does not name `promo → shop`")
}

func TestNoChangeSaysSoAndShowsTheFullMapAlone(t *testing.T) {
	text := comment.Text(arrows.Compare(after, after), images, "", true)

	assert.Contains(t, text, "No change to the context map.")
	assert.NotContains(t, text, "https://assets/local")
	assert.Contains(t, text, "https://assets/full.png")
	assert.Contains(t, text, "make context-map")
}
