package drawing

import (
	"cmp"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/cmd/contextmap/internal/arrows"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	nodeWidth  = 124.0
	nodeHeight = 28.0
	padding    = 20.0
	legendRoom = 40.0
	charWidth  = 7.3
	lineHeight = 14.0
)

type box struct {
	name   string
	column int
	top    float64
	slot   float64
	x      float64
	height float64
}

func (b box) middle() float64 {
	return b.top + b.slot/2
}

type layout struct {
	boxes  map[string]*box
	width  float64
	height float64
}

func spreadLayoutOf(modules []string, changes []arrows.Change) layout {
	columns := columnsOf(modules, changes)
	ordered := orderedColumns(modules, changes, columns)
	degree := map[string]int{}
	for _, change := range changes {
		degree[change.Arrow.From]++
		degree[change.Arrow.To]++
	}
	crowded := 0
	for _, names := range ordered {
		crowded = max(crowded, len(names))
	}
	tallest := max(560, float64(crowded)*110)
	boxes := map[string]*box{}
	x := padding
	for column, names := range ordered {
		if column > 0 {
			x += nodeWidth + 120
		}
		slot := tallest / float64(len(names))
		for i, name := range names {
			boxes[name] = &box{
				name: name, column: column, x: x, slot: slot,
				top:    legendRoom + padding + float64(i)*slot,
				height: min(slot-12, max(nodeHeight, 4.5*float64(degree[name]))),
			}
		}
	}
	return layout{boxes: boxes, width: x + nodeWidth + padding, height: legendRoom + tallest + 2*padding}
}

func layoutOf(modules []string, changes []arrows.Change, labels map[int]label) layout {
	columns := columnsOf(modules, changes)
	ordered := orderedColumns(modules, changes, columns)
	slots := map[string]float64{}
	for _, module := range modules {
		slots[module] = 40
	}
	widest := map[int]float64{}
	for i, change := range changes {
		l, ok := labels[i]
		if !ok {
			continue
		}
		slots[change.Arrow.To] += l.height() + 6
		widest[columns[change.Arrow.To]] = max(widest[columns[change.Arrow.To]], l.width())
	}
	boxes := map[string]*box{}
	x := padding
	tallest := 0.0
	for column, names := range ordered {
		if column > 0 {
			x += nodeWidth + max(110, widest[column]+56)
		}
		top := 0.0
		for _, name := range names {
			slot := max(slots[name], 40)
			boxes[name] = &box{name: name, column: column, top: top, slot: slot, x: x, height: nodeHeight}
			top += slot
		}
		tallest = max(tallest, top)
	}
	for _, names := range ordered {
		total := 0.0
		for _, name := range names {
			total += boxes[name].slot
		}
		for _, name := range names {
			boxes[name].top += legendRoom + padding + (tallest-total)/2
		}
	}
	return layout{boxes: boxes, width: x + nodeWidth + padding, height: legendRoom + tallest + 2*padding}
}

func columnsOf(modules []string, changes []arrows.Change) map[string]int {
	next := map[string][]string{}
	for _, change := range changes {
		if change.Arrow.From != change.Arrow.To {
			next[change.Arrow.From] = append(next[change.Arrow.From], change.Arrow.To)
		}
	}
	depths := map[string]int{}
	open := cpcolls.NewSet[string]()
	var depth func(string) int
	depth = func(module string) int {
		if d, ok := depths[module]; ok {
			return d
		}
		open.Add(module)
		d := 0
		for _, to := range next[module] {
			if !open.Contains(to) {
				d = max(d, depth(to)+1)
			}
		}
		open.Delete(module)
		depths[module] = d
		return d
	}
	deepest := 0
	for _, module := range modules {
		deepest = max(deepest, depth(module))
	}
	columns := map[string]int{}
	for _, module := range modules {
		columns[module] = deepest - depths[module]
	}
	return columns
}

func orderedColumns(modules []string, changes []arrows.Change, columns map[string]int) [][]string {
	count := 0
	for _, column := range columns {
		count = max(count, column+1)
	}
	ordered := make([][]string, count)
	for _, module := range slices.Sorted(slices.Values(modules)) {
		ordered[columns[module]] = append(ordered[columns[module]], module)
	}
	neighbours := map[string][]string{}
	for _, change := range changes {
		neighbours[change.Arrow.From] = append(neighbours[change.Arrow.From], change.Arrow.To)
		neighbours[change.Arrow.To] = append(neighbours[change.Arrow.To], change.Arrow.From)
	}
	for range 12 {
		rank := map[string]float64{}
		for _, names := range ordered {
			for i, name := range names {
				rank[name] = (float64(i) + 0.5) / float64(len(names))
			}
		}
		for _, names := range ordered {
			centre := map[string]float64{}
			for _, name := range names {
				sum, n := 0.0, 0
				for _, other := range neighbours[name] {
					if columns[other] != columns[name] {
						sum += rank[other]
						n++
					}
				}
				centre[name] = rank[name]
				if n > 0 {
					centre[name] = sum / float64(n)
				}
			}
			slices.SortStableFunc(names, func(a, b string) int {
				return cmp.Compare(centre[a], centre[b])
			})
		}
	}
	return ordered
}
