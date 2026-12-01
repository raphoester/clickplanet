package comment

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
)

const Marker = "<!-- context-map -->"

var section = regexp.MustCompile(`(?ms)^##\s+Context map\s*$(.*?)(?:^##\s|\z)`)

type Images struct {
	Local string
	Full  string
}

func picture(alt, path string) string {
	return fmt.Sprintf("![%s](%s.png)\n\n[Open the SVG](%s.svg)", alt, path, path)
}

func Text(c arrows.Comparison, images Images, body string, stale bool) string {
	var text strings.Builder
	text.WriteString(Marker + "\n## Context map\n\n")
	moved := c.Moved()
	if c.Empty() {
		text.WriteString("No change to the context map.\n\n")
	} else {
		fmt.Fprintf(&text, "%s\n\n%s\n\n", summaryOf(c), picture("The local context map", images.Local))
		text.WriteString("| | arrow | pattern | what | in the PR body |\n|---|---|---|---|---|\n")
		explanation := explanationIn(body)
		var unexplained []string
		for _, change := range moved {
			explained := mentioned(explanation, change.Arrow)
			if !explained {
				unexplained = append(unexplained, "`"+change.Arrow.Name()+"`")
			}
			fmt.Fprintf(&text, "| %s | `%s` | %s | %s | %s |\n", signOf(change), change.Arrow.Name(), change.Arrow.Kind.Pattern(), itemsOf(change), mark(explained))
		}
		for _, module := range c.ModulesAdded {
			fmt.Fprintf(&text, "| + | module `%s` | | | |\n", module)
		}
		for _, module := range c.ModulesRemoved {
			fmt.Fprintf(&text, "| − | module `%s` | | | |\n", module)
		}
		if len(unexplained) > 0 {
			fmt.Fprintf(&text, "\n⚠️ The PR body's `## Context map` section does not name %s.\n", strings.Join(unexplained, ", "))
		}
		text.WriteString("\n")
	}
	if stale {
		text.WriteString("⚠️ `apps/backend/docs/context-map.svg` or `context-map-arrows.md` is stale: run `make context-map`.\n\n")
	}
	fmt.Fprintf(&text, "<details><summary>The full backend map</summary>\n\n%s\n\n</details>\n", picture("The full context map", images.Full))
	return text.String()
}

func summaryOf(c arrows.Comparison) string {
	counts := map[arrows.Status]int{}
	for _, change := range c.Moved() {
		counts[change.Status]++
	}
	return fmt.Sprintf("**%d new, %d removed, %d changed arrows.** An arrow means \"depends on\": downstream → upstream.",
		counts[arrows.Added], counts[arrows.Removed], counts[arrows.Changed])
}

func signOf(change arrows.Change) string {
	switch change.Status {
	case arrows.Added:
		return "+"
	case arrows.Removed:
		return "−"
	case arrows.Changed:
		return "~"
	case arrows.Kept:
		return ""
	default:
		return ""
	}
}

func itemsOf(change arrows.Change) string {
	items := make([]string, 0, len(change.Added)+len(change.Removed))
	for _, item := range change.Added {
		items = append(items, "+`"+item+"`")
	}
	for _, item := range change.Removed {
		items = append(items, "−`"+item+"`")
	}
	return strings.Join(items, " ")
}

func mark(explained bool) string {
	if explained {
		return "✅"
	}
	return "⚠️"
}

func explanationIn(body string) string {
	match := section.FindStringSubmatch(strings.ReplaceAll(body, "\r\n", "\n"))
	if match == nil {
		return ""
	}
	return match[1]
}

func mentioned(explanation string, arrow arrows.Arrow) bool {
	for _, arrowhead := range []string{" → ", " -> ", "→", "->"} {
		if strings.Contains(explanation, arrow.From+arrowhead+arrow.To) {
			return true
		}
	}
	return false
}
