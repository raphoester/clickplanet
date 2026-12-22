package world

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Geographic neighbours exclude sea bridges. Country landmass IDs split
// continents at every national border and cannot tell us whether two sites
// are on separate land. Compute this lazily once per physical world.
func continents(g *clicks.Ground) []uint32 {
	geo := g.Geography()
	land := make([]uint32, g.Tiles()+1)
	var queue []uint32
	for root := uint32(1); root <= g.Tiles(); root++ {
		if land[root] != 0 {
			continue
		}
		queue = append(queue[:0], root)
		land[root] = root
		for i := 0; i < len(queue); i++ {
			for _, id := range geo.Neighbours(queue[i]) {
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
	return land
}

func (f *Front) across(from, to uint32) bool {
	last := f.board.Ground.Tiles()
	if from == 0 || to == 0 || from > last || to > last {
		return false
	}
	land := f.continents()
	if land[to] == 0 || land[to] == land[from] {
		return false
	}
	geo := f.board.Ground.Geography()
	a, _ := geo.Position(from)
	b, _ := geo.Position(to)
	// Leave a visible flight between coasts and avoid ambiguous antipodes.
	dot := a.X*b.X + a.Y*b.Y + a.Z*b.Z
	return dot < .8 && dot > -.8
}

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
	land := f.continents()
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
