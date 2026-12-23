package organism

import "slices"

// SavedCrossings holds the active portion of a chart. The rest of the
// checkpoint, including the sea clock, is independent of bridge order.
type SavedCrossings struct {
	Tides []savedTide
	Lanes []savedLane
}

// Slot numbers belong to a particular chart. A negative destination retires
// a pair instead of transferring its paid launch, sap or cut to a new beach.
type CrossingMap struct {
	tides, lanes []int
	ends         [][2]uint32
}

// CrossingMaps matches charts in both directions once per world. The reverse
// map keeps checkpoints readable during a rollback. A flush only visits the
// active crossings and never rebuilds either chart.
func CrossingMaps(before, after []Passage) (upgrade, rollback CrossingMap) {
	roots := func(chart []Passage) [][2]uint32 {
		a := make([][2]uint32, len(chart))
		for i, strip := range chart {
			a[i] = strip[0]
		}
		return a
	}
	upgrade.ends, rollback.ends = slices.Concat(before...), slices.Concat(after...)
	upgrade.tides, rollback.tides = matchSlots(roots(before), roots(after))
	upgrade.lanes, rollback.lanes = matchSlots(upgrade.ends, rollback.ends)
	return upgrade, rollback
}

func matchSlots(before, after [][2]uint32) ([]int, []int) {
	byPair := make(map[[2]uint32]int, len(after))
	reverse := make([]int, len(after))
	for i, p := range after {
		byPair[p] = i
		reverse[i] = -1
	}
	forward := make([]int, len(before))
	for i, p := range before {
		forward[i] = -1
		if j, ok := byPair[p]; ok {
			forward[i], reverse[j] = j, i
		}
	}
	return forward, reverse
}

// Project only the slots shared with the destination chart. Callers must
// have checked the source indices, or hold a fresh in-memory checkpoint.
func (m CrossingMap) project(s *Checkpoint) SavedCrossings {
	var out SavedCrossings
	for _, t := range s.Tides {
		if index := m.tides[t.Index]; index >= 0 {
			t.Index = index
			out.Tides = append(out.Tides, t)
		}
	}
	for _, p := range s.Lanes {
		if index := m.lanes[p.Index]; index >= 0 {
			p.Index = index
			out.Lanes = append(out.Lanes, p)
		}
	}
	return out
}

// Upgrade checks even the retired slots against the original board. A corrupt
// record and an intentionally removed crossing must not look alike.
func (m CrossingMap) Upgrade(s *Checkpoint) (*Checkpoint, error) {
	for _, t := range s.Tides {
		if t.Index < 0 || t.Index >= len(m.tides) {
			return nil, ErrCheckpoint
		}
	}
	for _, p := range s.Lanes {
		if p.Index < 0 || p.Index >= len(m.ends) || m.ends[p.Index] != p.Ends {
			return nil, ErrCheckpoint
		}
	}
	return m.project(s).On(s), nil
}

// ForRollback keeps the current routes in an additive field and leaves the
// previous server only the records it can restore in its original layout.
func (m CrossingMap) ForRollback(s *Checkpoint) *SavedCrossings {
	if s == nil || len(s.Lanes)+len(s.Tides) == 0 {
		return nil
	}
	native := &SavedCrossings{Tides: s.Tides, Lanes: s.Lanes}
	compat := m.project(s)
	s.Tides, s.Lanes = compat.Tides, compat.Lanes
	return native
}

// On overlays the matching routes without changing the saved copy.
func (r SavedCrossings) On(s *Checkpoint) *Checkpoint {
	next := *s
	next.Tides, next.Lanes = r.Tides, r.Lanes
	return &next
}
