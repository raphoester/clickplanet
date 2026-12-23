package organism

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Each tree in the supply graph starts at a heart. In depth-first order a
// branch is one contiguous interval. If its lowest back edge cannot get
// above the parent, removing that one tile cuts off the entire interval.
// The walk is iterative: even a very long coastline uses no recursive stack.
type supplyNode struct {
	parent, next, low, end int
	root                   uint32
	hasHeart               bool
}

type supplyGraph struct {
	order       []uint32
	index       map[uint32]int
	nodes       []supplyNode
	components  [][]uint32
	unsupported *cpcolls.Set[uint32]
}

// Reuse only scratch space, never decisions from an earlier beat. Shrink
// after a large loss instead of retaining the high-water mark forever.
func (s *supplyGraph) reset(size int) {
	if size >= cap(s.order) || cap(s.order) > 4*(size+1) {
		n := size + size/4 + 1
		s.order = make([]uint32, 1, n)
		s.index = make(map[uint32]int, n)
		s.nodes = make([]supplyNode, 1, n)
		s.components = nil
		return
	}
	s.order = s.order[:1]
	s.nodes = s.nodes[:1]
	s.components = s.components[:0]
	clear(s.index)
}

func (v *Invasion) survey(groups []*basin) *supplyGraph {
	// Index zero is reserved for absent neighbours and the end of a walk.
	s := &v.supply
	s.reset(len(v.Cells))
	visit := func(id, root uint32, parent int) int {
		i := len(s.order)
		s.index[id] = i
		s.order = append(s.order, id)
		s.nodes = append(s.nodes, supplyNode{parent: parent, low: i, root: root, hasHeart: v.Hearts[id] != nil})
		return i
	}
	for _, g := range groups {
		root := g.heart.Tile
		if v.Hearts[root] == nil || s.index[root] != 0 {
			continue
		}
		start := visit(root, root, 0)
		for i := start; i != 0; {
			node := &s.nodes[i]
			links := v.connected(s.order[i])
			if node.next < len(links) {
				id := links[node.next]
				node.next++
				if id == s.order[node.parent] {
					continue
				}
				if j := s.index[id]; j != 0 {
					node.low = min(node.low, j)
				} else if c := v.Cells[id]; c != nil && c.Isolated == 0 {
					i = visit(id, root, i)
				}
				continue
			}
			node.end = len(s.order)
			i = node.parent
			if i != 0 {
				parent := &s.nodes[i]
				parent.low = min(parent.low, node.low)
				parent.hasHeart = parent.hasHeart || node.hasHeart
			}
		}
		s.components = append(s.components, s.order[start:])
	}
	return s
}

// A bypass is one tile, or two adjoining tiles along a straight stretch.
// Always build from the supplied end. A half-finished repair must not be a
// new unsupported finger on the far side of the same cut.
type bypass struct {
	first, second uint32
	hearts        bool
	size          int
}

func (v *Invasion) bypass(gate, baseRoot uint32, start int) bypass {
	s := &v.supply
	branch := s.nodes[start]
	var base, tip [6]uint32
	var bases, tips int
	for _, id := range v.ground.Neighbours(gate) {
		if v.Cells[id] != nil || v.site(id) == Protected {
			continue
		}
		inner, outer := false, false
		for _, near := range v.ground.Neighbours(id) {
			j := s.index[near]
			switch {
			case j == 0 || near == gate:
			case start <= j && j < branch.end:
				outer = true
			case s.nodes[j].root == baseRoot && !s.unsupported.Contains(near):
				inner = true
			}
		}
		if inner && outer {
			return bypass{first: id}
		}
		if inner {
			base[bases] = id
			bases++
		} else if outer {
			tip[tips] = id
			tips++
		}
	}
	for _, x := range base[:bases] {
		for _, y := range tip[:tips] {
			if slices.Contains(v.ground.Neighbours(x), y) {
				return bypass{first: x, second: y}
			}
		}
	}
	return bypass{}
}

// Mark the whole dependent subtree, even if its far end is a large, dense
// patch. A heart beyond the cut makes it independently viable.
func (v *Invasion) cuts(s *supplyGraph) []int {
	s.unsupported = nil
	var cuts []int
	for i := 1; i < len(s.nodes); i++ {
		n := s.nodes[i]
		parent := s.order[n.parent]
		if s.unsupported.Contains(parent) {
			s.unsupported.Add(s.order[i])
			continue
		}
		if n.parent == 0 || n.low < n.parent || v.Hearts[parent] != nil {
			continue
		}
		if !n.hasHeart {
			if s.unsupported == nil {
				s.unsupported = cpcolls.NewSet[uint32]()
			}
			s.unsupported.Add(s.order[i])
		}
		cuts = append(cuts, i)
	}
	return cuts
}

// Secure the existing network before any heart spends its surplus on a
// new frontier. Component membership and bottlenecks expire every pulse.
func (v *Invasion) secure(groups []*basin) {
	s := v.survey(groups)
	cuts := v.cuts(s)
	if len(cuts) == 0 && len(s.components) < 2 {
		return
	}
	owners := make(map[uint32]*basin, len(groups))
	for _, g := range groups {
		owners[g.heart.Tile] = g
	}
	// Protect heart-to-heart links first, then the largest branch.
	for _, i := range cuts {
		n := s.nodes[i]
		parent := s.order[n.parent]
		g := owners[v.Cells[parent].Source]
		if g == nil {
			continue
		}
		previous := g.bypass
		if previous.first != 0 && (previous.hearts && !n.hasHeart ||
			previous.hearts == n.hasHeart && previous.size >= n.end-i) {
			continue
		}
		if r := v.bypass(parent, n.root, i); r.first != 0 {
			r.hearts, r.size = n.hasHeart, n.end-i
			g.bypass = r
		}
	}
	if len(s.components) > 1 {
		v.reconnect(s, owners)
	}
}

type bridgeFilter interface {
	// A nil result keeps all components in the ordinary graph search.
	BridgeCandidates(components [][]uint32, steps int) []bool
}

func (v *Invasion) reconnect(s *supplyGraph, owners map[uint32]*basin) {
	// Plan before making contact: a trap can remove a paying heart, and
	// fresh growth must not become a launch point for another rescue.
	type join struct {
		left, right *Heart
		gap         []uint32
		side        bypass
	}
	var pending []join
	// Search from the smaller pieces. The largest component can always
	// be found from the other end. Never fund two rescues from one heart.
	largest := 0
	for i, cells := range s.components {
		if len(cells) > len(s.components[largest]) {
			largest = i
		}
	}
	var possible []bool
	if b, ok := v.ground.(bridgeFilter); ok && v.motion != nil && len(v.motion.colonies) > 1 {
		// MaxBridge counts empty cells. Reaching the opposite bank takes
		// one final edge after crossing those cells.
		possible = b.BridgeCandidates(s.components, MaxBridge+1)
	}
	for i, cells := range s.components {
		if i == largest || possible != nil && !possible[i] {
			continue
		}
		path := v.bridge(cells)
		if len(path) < 3 {
			continue
		}
		left := owners[v.Cells[path[0]].Source]
		right := owners[v.Cells[path[len(path)-1]].Source]
		if left == nil || right == nil || left.guarding || right.guarding {
			continue
		}
		left.guarding, right.guarding = true, true
		j := join{left: left.heart, right: right.heart, gap: path[1 : len(path)-1]}
		if len(j.gap) == 1 {
			// A one-cell join can buy its second route in the same beat.
			j.side = v.bypass(j.gap[0], s.nodes[s.index[path[0]]].root, s.index[cells[0]])
		}
		pending = append(pending, j)
	}
	for _, j := range pending {
		v.rejoin(j.left, j.right, j.gap, j.side)
	}
}

func (v *Invasion) surplus(h *Heart) int {
	if h.Reserve == 0 || v.defendingCore(h) || v.inTransit(h) {
		return 0
	}
	return h.Reserve - h.emergency()
}

// The two living ends share three purchases. An exhausted heart can wait
// for help without spending its last energy or receiving it across a gap.
func (v *Invasion) rejoin(a, b *Heart, gap []uint32, side bypass) {
	fromLeft := v.surplus(a) >= v.surplus(b)
	for n := 0; n < 3; n++ {
		if v.surplus(a) < Armor {
			fromLeft = false
		} else if v.surplus(b) < Armor {
			fromLeft = true
		}
		payer := a
		if !fromLeft {
			payer = b
		}
		var id uint32
		switch {
		case len(gap) == 0:
			id, side.first = side.first, side.second
			side.second = 0
		case fromLeft:
			id, gap = gap[0], gap[1:]
		default:
			id, gap = gap[len(gap)-1], gap[:len(gap)-1]
		}
		if id == 0 || !v.fortify(payer, id) {
			return
		}
		fromLeft = !fromLeft
	}
}

func (v *Invasion) fortify(h *Heart, id uint32) bool {
	if v.surplus(h) < Armor || !v.canOccupy() || v.Cells[id] != nil || v.justCut(id) || v.site(id) == Protected {
		return false
	}
	h.Reserve -= Armor
	return v.enter(id, &Cell{HP: Armor, Hit: -2, Born: v.Beat, Source: h.Tile}, h)
}
