package arrows

import (
	"slices"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Status string

const (
	Kept    Status = "kept"
	Added   Status = "added"
	Removed Status = "removed"
	Changed Status = "changed"
)

type Change struct {
	Arrow   Arrow
	Status  Status
	Added   []string
	Removed []string
}

type Comparison struct {
	Changes        []Change
	Modules        []string
	ModulesAdded   []string
	ModulesRemoved []string
}

func Compare(before, after Map) Comparison {
	old := map[[3]string]Arrow{}
	for _, arrow := range before.Arrows {
		old[keyOf(arrow)] = arrow
	}
	var changes []Change
	for _, arrow := range after.Arrows {
		previous, ok := old[keyOf(arrow)]
		delete(old, keyOf(arrow))
		if !ok {
			changes = append(changes, Change{Arrow: arrow, Status: Added, Added: arrow.Items})
			continue
		}
		added, removed := missing(arrow.Items, previous.Items), missing(previous.Items, arrow.Items)
		status := Kept
		if len(added) > 0 || len(removed) > 0 {
			status = Changed
		}
		changes = append(changes, Change{Arrow: arrow, Status: status, Added: added, Removed: removed})
	}
	for _, arrow := range sorted(valuesOf(old)) {
		changes = append(changes, Change{Arrow: arrow, Status: Removed, Removed: arrow.Items})
	}
	slices.SortStableFunc(changes, func(a, b Change) int {
		return compareArrows(a.Arrow, b.Arrow)
	})
	return Comparison{
		Changes:        changes,
		Modules:        after.Modules,
		ModulesAdded:   missing(after.Modules, before.Modules),
		ModulesRemoved: missing(before.Modules, after.Modules),
	}
}

func Unchanged(m Map) Comparison {
	changes := make([]Change, 0, len(m.Arrows))
	for _, arrow := range m.Arrows {
		changes = append(changes, Change{Arrow: arrow, Status: Kept})
	}
	return Comparison{Changes: changes, Modules: m.Modules}
}

func (c Comparison) Moved() []Change {
	var moved []Change
	for _, change := range c.Changes {
		if change.Status != Kept {
			moved = append(moved, change)
		}
	}
	return moved
}

func (c Comparison) Empty() bool {
	return len(c.Moved()) == 0 && len(c.ModulesAdded) == 0 && len(c.ModulesRemoved) == 0
}

func (c Comparison) Local() Comparison {
	sources := cpcolls.NewSet(c.ModulesAdded...)
	for _, change := range c.Moved() {
		sources.Add(change.Arrow.From)
	}
	var changes []Change
	modules := cpcolls.NewSet[string]()
	modules.AddSet(sources)
	for _, change := range c.Changes {
		if sources.Contains(change.Arrow.From) {
			changes = append(changes, change)
			modules.Add(change.Arrow.From, change.Arrow.To)
		}
	}
	var names []string
	for _, module := range append(slices.Clone(c.Modules), c.ModulesRemoved...) {
		if modules.Contains(module) {
			names = append(names, module)
		}
	}
	return Comparison{Changes: changes, Modules: names, ModulesAdded: c.ModulesAdded, ModulesRemoved: c.ModulesRemoved}
}

func keyOf(a Arrow) [3]string {
	return [3]string{a.From, a.To, string(a.Kind)}
}

func compareArrows(a, b Arrow) int {
	left, right := keyOf(a), keyOf(b)
	return slices.CompareFunc(left[:], right[:], strings.Compare)
}

func valuesOf(arrows map[[3]string]Arrow) []Arrow {
	values := make([]Arrow, 0, len(arrows))
	for _, arrow := range arrows {
		values = append(values, arrow)
	}
	return values
}

func missing(items, from []string) []string {
	var out []string
	for _, item := range items {
		if !slices.Contains(from, item) {
			out = append(out, item)
		}
	}
	return out
}
