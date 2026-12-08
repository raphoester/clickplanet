package docs

import (
	"fmt"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
)

const (
	PictureFile = "context-map.svg"
	TableFile   = "context-map-arrows.md"
)

func Table(m arrows.Map) string {
	var text strings.Builder
	text.WriteString("# Every arrow between the modules\n\n")
	text.WriteString("Written by `make context-map` from the code; see [The context map](context-map.md). An arrow means \"depends on\": downstream → upstream.\n\n")
	fmt.Fprintf(&text, "![The full context map](%s)\n\n", PictureFile)
	text.WriteString("| arrow | pattern | what |\n|---|---|---|\n")
	for _, arrow := range m.Arrows {
		items := make([]string, 0, len(arrow.Items))
		for _, item := range arrow.Items {
			items = append(items, "`"+item+"`")
		}
		fmt.Fprintf(&text, "| `%s` | %s | %s |\n", arrow.Name(), arrow.Kind.Pattern(), strings.Join(items, ", "))
	}
	return text.String()
}
