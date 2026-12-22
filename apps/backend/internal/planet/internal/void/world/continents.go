package world

import (
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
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

// Deterministic bounded sampling. Compare whole footprints, including
// unshielded claims away from the centre. Preserve the exact preview pair
// when the operator confirms it, even if a different site has since opened.
func (f *Front) chooseSite(from uint32) (uint32, int) {
	last := f.board.Ground.Tiles()
	if last < organism.OpeningSize || from > last {
		return 0, 0
	}
	land := f.continents()
	var choice uint32
	fewest, examined := organism.ColonySize+1, 0
	for i := uint32(0); i < 128 && examined < 12; i++ {
		id := 1 + (i*2654435761+f.board.Epoch+from*2246822519)%last
		if land[id] == 0 || from != 0 && !f.across(from, id) || f.board.Site(id) == organism.Protected {
			continue
		}
		examined++
		held, err := organism.ColonyClaims(f.board, id)
		if err != nil || held >= fewest {
			continue
		}
		choice, fewest = id, held
		if held == 0 {
			break
		}
	}
	return choice, fewest
}
