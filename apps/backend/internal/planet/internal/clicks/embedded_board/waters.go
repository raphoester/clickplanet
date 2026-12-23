package embedded_board

import (
	"math"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

func (s *sea) Waters(tile uint32) []int32 { return s.coasts()[tile] }

// Join sea points once, on demand, using canonical ids so a face boundary never divides a lake.
// Only the coast index survives construction. No lattice walk runs on a click or an invasion beat.
func (s *sea) coastalWaters() map[uint32][]int32 {
	n := s.shape.cols
	parent := make(waterSets, latticeSize(n))
	for i := range parent {
		parent[i] = -1
	}
	for _, id := range s.points {
		parent[id] = dry
	}
	for _, face := range s.ids {
		for i := 0; i <= n; i++ {
			for j := 0; i+j <= n; j++ {
				id := face.of(n, i, j)
				if parent[id] == dry {
					continue
				}
				// Visit each undirected edge in only one direction.
				if i+j < n {
					parent.join(id, face.of(n, i+1, j))
					parent.join(id, face.of(n, i, j+1))
				}
				if j > 0 {
					parent.join(id, face.of(n, i+1, j-1))
				}
			}
		}
	}

	coasts := make(map[uint32][]int32)
	for i, point := range s.points {
		tile := uint32(i + 1) //nolint:gosec // board tile ids fit in uint32.
		if len(s.geography.Neighbours(tile)) == clicks.MaxDegree {
			continue
		}
		var waters []int32
		for _, near := range s.around(s.placesOf(canonicalID(point))[0]) {
			if parent[near.id] == dry {
				continue
			}
			water := int32(parent.root(near.id)) //nolint:gosec // canonical ids fit in int32, like s.points.
			if !slices.Contains(waters, water) {
				waters = append(waters, water)
			}
		}
		coasts[tile] = waters
	}
	return coasts
}

// A root stores the negative size of its component. Land never joins a component.
type waterSets []int32

const dry = math.MinInt32

func (p waterSets) root(id canonicalID) canonicalID {
	for p[id] >= 0 {
		next := canonicalID(p[id])
		if p[next] >= 0 {
			p[id] = p[next]
		}
		id = next
	}
	return id
}

func (p waterSets) join(a, b canonicalID) {
	if p[b] == dry {
		return
	}
	a, b = p.root(a), p.root(b)
	if a == b {
		return
	}
	if p[a] > p[b] {
		a, b = b, a
	}
	p[a] += p[b]
	p[b] = int32(a) //nolint:gosec // canonical ids fit in int32.
}
