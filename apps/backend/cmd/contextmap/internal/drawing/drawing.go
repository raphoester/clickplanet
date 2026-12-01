package drawing

import (
	"cmp"
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type label struct {
	tone   string
	header string
	lines  []string
}

func (l label) width() float64 {
	widest := float64(len(l.header)) * 6.6
	for _, line := range l.lines {
		widest = max(widest, float64(len([]rune(line)))*charWidth)
	}
	return widest + 12
}

func (l label) height() float64 {
	return float64(len(l.lines)+1)*lineHeight + 8
}

var strength = []arrows.Kind{arrows.Commands, arrows.Calls, arrows.Hears, arrows.Shared, arrows.Speaks}

func Full(m arrows.Map) []byte {
	strongest := map[[2]string]arrows.Arrow{}
	var pairs [][2]string
	for _, arrow := range m.Arrows {
		pair := [2]string{arrow.From, arrow.To}
		previous, ok := strongest[pair]
		if !ok {
			pairs = append(pairs, pair)
		}
		if !ok || slices.Index(strength, arrow.Kind) < slices.Index(strength, previous.Kind) {
			strongest[pair] = arrow
		}
	}
	merged := make([]arrows.Arrow, 0, len(pairs))
	for _, pair := range pairs {
		merged = append(merged, strongest[pair])
	}
	comparison := arrows.Unchanged(arrows.Map{Modules: m.Modules, Arrows: merged})
	l := spreadLayoutOf(comparison.Modules, comparison.Changes)
	return drawn(comparison, l, map[int]label{}, func(change arrows.Change) string { return string(change.Arrow.Kind) }, fullLegend)
}

func Local(c arrows.Comparison) []byte {
	labels := map[int]label{}
	for i, change := range c.Changes {
		if l, ok := labelOf(change); ok {
			labels[i] = l
		}
	}
	return drawn(c, layoutOf(modulesOf(c), c.Changes, labels), labels, toneOf, localLegend)
}

func toneOf(change arrows.Change) string {
	switch change.Status {
	case arrows.Added:
		return "new"
	case arrows.Removed:
		return "gone"
	case arrows.Changed:
		if len(change.Added) > 0 {
			return "new"
		}
		return "gone"
	case arrows.Kept:
		return "kept"
	default:
		return "kept"
	}
}

func labelOf(change arrows.Change) (label, bool) {
	kind := string(change.Arrow.Kind)
	switch change.Status {
	case arrows.Added:
		return label{tone: "new", header: "NEW · " + kind, lines: shortened(change.Added, "")}, true
	case arrows.Removed:
		return label{tone: "gone", header: "REMOVED · " + kind, lines: shortened(change.Removed, "")}, true
	case arrows.Changed:
		lines := append(shortened(change.Added, "+ "), shortened(change.Removed, "− ")...)
		return label{tone: toneOf(change), header: "CHANGED · " + kind, lines: lines}, true
	case arrows.Kept:
		return label{}, false
	default:
		return label{}, false
	}
}

func shortened(items []string, prefix string) []string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, prefix+strings.TrimPrefix(item, "InternalService/"))
	}
	return lines
}

type end struct {
	change int
	y      float64
}

func modulesOf(c arrows.Comparison) []string {
	modules := slices.Clone(c.Modules)
	for _, module := range c.ModulesRemoved {
		if !slices.Contains(modules, module) {
			modules = append(modules, module)
		}
	}
	return modules
}

func drawn(c arrows.Comparison, l layout, labels map[int]label, tone func(arrows.Change) string, legend func(*strings.Builder) float64) []byte {
	modules := modulesOf(c)
	outs, ins := endsOf(c.Changes, l)
	var legendSVG strings.Builder
	l.width = max(l.width, legend(&legendSVG)+padding)

	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" font-family="ui-sans-serif, -apple-system, 'Segoe UI', Helvetica, Arial, sans-serif">`, l.width, l.height, l.width, l.height)
	svg.WriteString(style)
	svg.WriteString(`<defs>`)
	for _, name := range []string{"calls", "hears", "commands", "shared", "speaks", "kept", "new", "gone"} {
		fmt.Fprintf(&svg, `<marker id="m-%s" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0 0L10 5L0 10z" class="head %s"/></marker>`, name, name)
	}
	svg.WriteString(`</defs>`)
	fmt.Fprintf(&svg, `<rect class="card" x="0.5" y="0.5" width="%.0f" height="%.0f" rx="10"/>`, l.width-1, l.height-1)
	svg.WriteString(legendSVG.String())

	order := make([]int, 0, len(c.Changes))
	for i := range c.Changes {
		order = append(order, i)
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(rankOf(c.Changes[a]), rankOf(c.Changes[b]))
	})
	for _, i := range order {
		change := c.Changes[i]
		from, to := l.boxes[change.Arrow.From], l.boxes[change.Arrow.To]
		x1, y1, x2, y2 := from.x+nodeWidth, outs[i], to.x, ins[i]
		bend := max(40, (x2-x1)*0.4)
		t := tone(change)
		weight := "thin"
		if change.Status != arrows.Kept {
			weight = "thick"
		}
		fmt.Fprintf(&svg, `<path d="M%.1f %.1f C %.1f %.1f, %.1f %.1f, %.1f %.1f" class="edge %s %s k-%s" marker-end="url(#m-%s)"><title>%s</title></path>`,
			x1, y1, x1+bend, y1, x2-bend, y2, x2-4, y2, t, weight, change.Arrow.Kind, t, html.EscapeString(titleOf(change.Arrow)))
	}
	drawLabels(&svg, c.Changes, labels, l)
	sources := cpcolls.NewSet[string]()
	for _, change := range c.Changes {
		if change.Status != arrows.Kept {
			sources.Add(change.Arrow.From)
		}
	}
	for _, module := range modules {
		b := l.boxes[module]
		class := "node"
		switch {
		case slices.Contains(c.ModulesRemoved, module):
			class += " gone"
		case slices.Contains(c.ModulesAdded, module) || sources.Contains(module):
			class += " new"
		}
		fmt.Fprintf(&svg, `<g class="%s"><rect x="%.1f" y="%.1f" width="%.0f" height="%.0f" rx="6"/><text x="%.1f" y="%.1f" text-anchor="middle">%s</text></g>`,
			class, b.x, b.middle()-b.height/2, nodeWidth, b.height, b.x+nodeWidth/2, b.middle()+4.5, html.EscapeString(module))
	}
	svg.WriteString(`</svg>`)
	return []byte(svg.String())
}

func titleOf(arrow arrows.Arrow) string {
	return arrow.Name() + " " + string(arrow.Kind) + ": " + strings.Join(arrow.Items, ", ")
}

func rankOf(change arrows.Change) int {
	if change.Status == arrows.Kept {
		return 0
	}
	return 1
}

func endsOf(changes []arrows.Change, l layout) (map[int]float64, map[int]float64) {
	leaving, arriving := map[string][]end{}, map[string][]end{}
	for i, change := range changes {
		leaving[change.Arrow.From] = append(leaving[change.Arrow.From], end{change: i, y: l.boxes[change.Arrow.To].middle()})
		arriving[change.Arrow.To] = append(arriving[change.Arrow.To], end{change: i, y: l.boxes[change.Arrow.From].middle()})
	}
	return spread(leaving, l), spread(arriving, l)
}

func spread(ends map[string][]end, l layout) map[int]float64 {
	ys := map[int]float64{}
	for module, list := range ends {
		slices.SortStableFunc(list, func(a, b end) int { return cmp.Compare(a.y, b.y) })
		step := min(5.0, (l.boxes[module].height-8)/float64(len(list)))
		for i, e := range list {
			ys[e.change] = l.boxes[module].middle() + (float64(i)-float64(len(list)-1)/2)*step
		}
	}
	return ys
}

func drawLabels(svg *strings.Builder, changes []arrows.Change, labels map[int]label, l layout) {
	stacked := map[string]float64{}
	for i, change := range changes {
		lb, ok := labels[i]
		if !ok {
			continue
		}
		to := l.boxes[change.Arrow.To]
		top := to.top + 6 + stacked[change.Arrow.To]
		stacked[change.Arrow.To] += lb.height() + 6
		x := to.x - lb.width() - 18
		fmt.Fprintf(svg, `<g class="label %s"><rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4"/>`, lb.tone, x, top, lb.width(), lb.height())
		fmt.Fprintf(svg, `<text class="header" x="%.1f" y="%.1f">%s</text>`, x+6, top+lineHeight, html.EscapeString(lb.header))
		for j, line := range lb.lines {
			fmt.Fprintf(svg, `<text class="item" x="%.1f" y="%.1f">%s</text>`, x+6, top+lineHeight*float64(j+2), html.EscapeString(line))
		}
		svg.WriteString(`</g>`)
	}
}

func fullLegend(svg *strings.Builder) float64 {
	x := padding
	for _, kind := range arrows.Kinds {
		fmt.Fprintf(svg, `<path d="M%.0f 26 H%.0f" class="edge %s thick k-%s"/><text class="legend" x="%.0f" y="30">%s</text>`, x, x+28, kind, kind, x+34, html.EscapeString(string(kind)+": "+kind.Pattern()))
		x += 34 + float64(len(kind)+2+len(kind.Pattern()))*6.4 + 22
	}
	return x
}

func localLegend(svg *strings.Builder) float64 {
	x := padding
	for _, entry := range [][2]string{{"new", "new"}, {"gone", "removed"}, {"kept", "kept"}} {
		fmt.Fprintf(svg, `<path d="M%.0f 18 H%.0f" class="edge %s thick"/><text class="legend" x="%.0f" y="22">%s</text>`, x, x+28, entry[0], x+34, entry[1])
		x += 34 + float64(len(entry[1]))*6.4 + 22
	}
	widest := x
	x = padding
	for _, kind := range arrows.Kinds {
		fmt.Fprintf(svg, `<path d="M%.0f 38 H%.0f" class="edge kept thick k-%s"/><text class="legend" x="%.0f" y="42">%s</text>`, x, x+28, kind, x+34, kind)
		x += 34 + float64(len(kind))*6.4 + 18
	}
	return max(widest, x)
}

const style = `<style>
svg{--card:#ffffff;--border:#d0d7de;--node:#f6f8fa;--text:#1f2328;--muted:#8c959f;--calls:#0969da;--hears:#1b7c83;--commands:#9a6700;--shared:#8250df;--speaks:#cf222e;--new:#1a7f37;--gone:#cf222e}
svg.dark{--card:#0d1117;--border:#30363d;--node:#161b22;--text:#e6edf3;--muted:#7d8590;--calls:#4493f8;--hears:#39c5cf;--commands:#d29922;--shared:#ab7df8;--speaks:#f85149;--new:#3fb950;--gone:#f85149}
@media (prefers-color-scheme: dark){svg{--card:#0d1117;--border:#30363d;--node:#161b22;--text:#e6edf3;--muted:#7d8590;--calls:#4493f8;--hears:#39c5cf;--commands:#d29922;--shared:#ab7df8;--speaks:#f85149;--new:#3fb950;--gone:#f85149}}
.card{fill:var(--card);stroke:var(--border)}
.node rect{fill:var(--node);stroke:var(--border)}
.node text{fill:var(--text);font:13px ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
.node.new rect{stroke:var(--new);stroke-width:2}
.node.gone rect{stroke:var(--gone);stroke-width:2;stroke-dasharray:4 3}
.edge{fill:none}
.edge.thin{stroke-width:1.3;opacity:.55}
.edge.thick{stroke-width:2.6}
.edge.kept{stroke:var(--muted)}
.edge.new{stroke:var(--new)}
.edge.gone{stroke:var(--gone)}
.edge.calls{stroke:var(--calls)}
.edge.hears{stroke:var(--hears)}
.edge.commands{stroke:var(--commands)}
.edge.shared{stroke:var(--shared)}
.edge.speaks{stroke:var(--speaks)}
.k-hears{stroke-dasharray:7 4}
.k-commands{stroke-dasharray:12 3 2 3}
.k-shared{stroke-dasharray:2 3}
.k-speaks{stroke-dasharray:1 5;stroke-linecap:round}
.head.kept{fill:var(--muted)}.head.new{fill:var(--new)}.head.gone{fill:var(--gone)}
.head.calls{fill:var(--calls)}.head.hears{fill:var(--hears)}.head.commands{fill:var(--commands)}.head.shared{fill:var(--shared)}.head.speaks{fill:var(--speaks)}
.label rect{fill:var(--card);opacity:.92}
.label .header{font-size:11px;font-weight:700}
.label .item{font:12px ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
.label.new text{fill:var(--new)}
.label.gone text{fill:var(--gone)}
.legend{fill:var(--muted);font-size:12px}
</style>`
