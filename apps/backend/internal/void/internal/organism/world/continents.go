package world

import (
	"math"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

type landIndex struct {
	roots   []uint32
	maxStep float64
}

// Geographic neighbours exclude sea bridges. Country landmass IDs split
// continents at every national border and cannot tell us whether two sites
// are on separate land. Compute this lazily once per physical world.
func continents(g *cpterrain.Ground) landIndex {
	geo := g.Geography()
	land := make([]uint32, g.Tiles()+1)
	var maxStep float64
	var queue []uint32
	for root := uint32(1); root <= g.Tiles(); root++ {
		if land[root] != 0 {
			continue
		}
		queue = append(queue[:0], root)
		land[root] = root
		for i := 0; i < len(queue); i++ {
			p, _ := geo.Position(queue[i])
			for _, id := range geo.Neighbours(queue[i]) {
				if id > queue[i] {
					q, _ := geo.Position(id)
					maxStep = max(maxStep, math.Abs(p.X-q.X), math.Abs(p.Y-q.Y), math.Abs(p.Z-q.Z))
				}
				if land[id] == 0 {
					land[id] = root
					queue = append(queue, id)
				}
			}
		}
		// Restrict automatic initial sites to continental bodies. A deliberately
		// chosen island may still be the origin if it fits a full colony.
		if len(queue) < 10000 {
			for _, id := range queue {
				land[id] = ^uint32(0)
			}
		}
	}
	for id, root := range land {
		if root == ^uint32(0) {
			land[id] = 0
		}
	}
	return landIndex{roots: land, maxStep: maxStep}
}

func (f *Front) across(from, to uint32) bool {
	last := f.board.Ground.Tiles()
	if from == 0 || to == 0 || from > last || to > last {
		return false
	}
	land := f.board.land().roots
	if land[to] == 0 || land[to] == land[from] {
		return false
	}
	// Leave a visible flight between coasts and avoid ambiguous antipodes.
	dot := f.board.Proximity(from, to)
	return dot < .8 && dot > -.8
}

func (b Board) Proximity(from, to uint32) float64 {
	geo := b.Ground.Geography()
	a, _ := geo.Position(from)
	c, _ := geo.Position(to)
	return a.X*c.X + a.Y*c.Y + a.Z*c.Z
}

// BridgeCandidates rules out a land rescue only if even the longest
// possible walk cannot reach another component. The bounds include
// every tile, including any reached through an existing sea link. Using
// the globe's XYZ coordinates keeps the test valid at the date line.
func (b Board) BridgeCandidates(components [][]uint32, steps int) []bool {
	if b.land == nil || len(components) > 256 {
		// Avoid a quadratic precheck on exceptionally fragmented boards.
		return nil
	}
	type bounds struct{ lo, hi cpterrain.Vec3 }
	geo := b.Ground.Geography()
	reach := float64(steps) * b.land().maxStep
	boxes := make([]bounds, len(components))
	possible := make([]bool, len(components))
	for i, cells := range components {
		p, _ := geo.Position(cells[0])
		lo, hi := p, p
		for _, id := range cells[1:] {
			q, _ := geo.Position(id)
			lo.X, lo.Y, lo.Z = min(lo.X, q.X), min(lo.Y, q.Y), min(lo.Z, q.Z)
			hi.X, hi.Y, hi.Z = max(hi.X, q.X), max(hi.Y, q.Y), max(hi.Z, q.Z)
		}
		boxes[i] = bounds{lo, hi}
		for j, other := range boxes[:i] {
			if lo.X-other.hi.X <= reach && other.lo.X-hi.X <= reach &&
				lo.Y-other.hi.Y <= reach && other.lo.Y-hi.Y <= reach &&
				lo.Z-other.hi.Z <= reach && other.lo.Z-hi.Z <= reach {
				possible[i], possible[j] = true, true
			}
		}
	}
	return possible
}

// Sample the immutable land index, never a million live claims per flight.
// The seed depends on the event, not the process or its current world epoch.
func (b Board) LandingSites(from, seed uint32) []uint32 {
	if b.land == nil {
		return nil
	}
	land := b.land().roots
	const samples = 32
	sites := make([]uint32, 0, samples)
	for i := uint32(0); i < 256 && len(sites) < samples; i++ {
		id := 1 + (seed+i*2654435761)%b.Ground.Tiles()
		if land[id] == 0 || land[id] == land[from] || b.Site(id) == organism.Protected {
			continue
		}
		if dot := b.Proximity(from, id); dot < .8 && dot > -.8 {
			sites = append(sites, id)
		}
	}
	return sites
}

// An opening can cover existing shields. A migrating heart must find room
// for all its tissue without spending, hiding or bypassing any defence.
func (b Board) LandingSite(id uint32) organism.Site { return b.Site(id) }

// Share a comparison budget across automatic sites. Only spend the
// remaining full plans when a front has no viable candidate yet.
const (
	comparisonPlans   = 24
	maxAutomaticPlans = 60
)

type siteSearch struct {
	plans    int
	occupied *cpcolls.Set[uint32]
}

func (s *siteSearch) choose(f *Front, from uint32, sites []uint32, index int) choice {
	last := f.board.Ground.Tiles()
	if last < organism.ColonySize || from > last {
		return choice{}
	}
	land := f.board.land().roots
	geo := f.board.Ground.Geography()
	var best choice
	// Give each extra site a fresh sample, even if the epoch is unchanged.
	seed := f.board.Epoch + from*2246822519 + uint32(max(0, index-1))*3266489917
	stop := s.plans + comparisonPlans/max(2, len(sites))
	for i := uint32(0); i < 512 && s.plans < maxAutomaticPlans && (best.tile == 0 || s.plans < stop); i++ {
		id := 1 + (i*2654435761+seed)%last
		if land[id] == 0 || from != 0 && !f.across(from, id) {
			continue
		}
		// Prefer a spread of about 2,870 km between automatic choices.
		// Manually chosen sites only need disjoint footprints after the first pair.
		point, _ := geo.Position(id)
		near := slices.ContainsFunc(sites, func(other uint32) bool {
			if other == 0 {
				return false
			}
			p, _ := geo.Position(other)
			return point.X*p.X+point.Y*p.Y+point.Z*p.Z > .9
		})
		// Look for an unshielded core first. On a fully fortified map,
		// use the same opening rules as a pin for the remaining sample.
		var centre organism.Ground = f.board
		if i >= 256 && best.tile == 0 {
			centre = openingBoard{f.board}
		}
		if near || !organism.CanRoot(centre, id) {
			continue
		}
		s.plans++
		plan, err := organism.PlanColony(openingBoard{f.board}, id)
		if err != nil || best.tile != 0 && plan.Held >= best.Held || slices.ContainsFunc(plan.Tiles, s.occupied.Contains) {
			continue
		}
		best = choice{id, plan}
		if plan.Held == 0 {
			break
		}
	}
	return best
}
