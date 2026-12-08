package match

import (
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
)

// Claim is what a charge took at one version: a spread's disc, an enclosure's pockets, or a virus's use or tick. Each
// tile met its shields as a click on it would: a shielded one lost one and kept its flag.
type Claim struct {
	Kind Kind
	Seat int
	// The tile clicked, or the tile the virus was used on.
	Tile    ground.Tile
	Version uint64
	Takes   []Take
	// A virus's: every tile it infects now, and whether it ended, its tiles cured.
	Infected []ground.Tile
	Ended    bool
	// What the seat holds after it.
	Charges Charges
	Fall
}

// spread is ClickPlanet's spread click, once the click was accepted: it spends one, and takes every tile SpreadRings
// steps around the tile clicked; only the ones the nation reaches when a shield kept the tile clicked.
func (m *Match) spread(seat int, take Take) *Claim {
	m.seats[seat].charges.Spreads--
	owner := m.nations[m.seats[seat].Nation].Owner()
	m.version++
	claim := &Claim{Kind: Spread, Seat: seat, Tile: take.Tile, Version: m.version}
	for _, tile := range m.ground.Disc(take.Tile, m.rules.Loot.SpreadRings) {
		if m.owners[tile-1] == owner || (take.Struck && !m.reaches(owner, tile)) {
			continue
		}
		claim.Takes = append(claim.Takes, m.hit(seat, tile))
	}
	return m.claimed(claim)
}

// enclose is ClickPlanet's enclose, after a click that took its tile: it fills every pocket the take closed, each of
// EncloseMaxTiles at most, and spends one when it closed any.
func (m *Match) enclose(seat int, closing ground.Tile) *Claim {
	owner := m.nations[m.seats[seat].Nation].Owner()
	inside := m.pocketsClosedBy(closing, owner, m.rules.Loot.EncloseMaxTiles)
	if len(inside) == 0 {
		return nil
	}
	m.seats[seat].charges.Enclosures--
	m.version++
	claim := &Claim{Kind: Enclose, Seat: seat, Tile: closing, Version: m.version}
	for _, tile := range inside {
		claim.Takes = append(claim.Takes, m.hit(seat, tile))
	}
	return m.claimed(claim)
}

func (m *Match) claimed(claim *Claim) *Claim {
	claim.Charges = m.seats[claim.Seat].charges
	claim.Fall = m.fall()
	return claim
}

// pocketsClosedBy is ClickPlanet's pocket search: it floods out from each neighbour of the closing tile that is not
// the owner's, over tiles that are not the owner's. A flood that runs out within maxTiles found a pocket; one that
// passes it, or reaches the edge of the land (a coast, a lake), is open and takes nothing. The pockets come joined,
// nearest the closing tile first.
func (m *Match) pocketsClosedBy(closing ground.Tile, owner Owner, maxTiles int) []ground.Tile {
	seen := cpcolls.NewSet[ground.Tile]()
	var pockets [][]ground.Tile
	for _, start := range m.ground.Neighbours(closing) {
		if seen.Contains(start) || m.owners[start-1] == owner {
			continue
		}
		if pocket, closed := m.flood(start, owner, maxTiles, seen); closed {
			pockets = append(pockets, pocket)
		}
	}
	return joined(pockets)
}

func (m *Match) flood(start ground.Tile, owner Owner, maxTiles int, seen *cpcolls.Set[ground.Tile]) ([]ground.Tile, bool) {
	inside := []ground.Tile{start}
	seen.Add(start)
	for index := 0; index < len(inside); index++ {
		tile := inside[index]
		if m.ground.OnEdge(tile) {
			return nil, false
		}
		for _, next := range m.ground.Neighbours(tile) {
			if seen.Contains(next) || m.owners[next-1] == owner {
				continue
			}
			if len(inside) == maxTiles {
				return nil, false
			}
			seen.Add(next)
			inside = append(inside, next)
		}
	}
	return inside, true
}

// joined is the pockets' insides side by side, so every pocket fills from the closing tile at once.
func joined(pockets [][]ground.Tile) []ground.Tile {
	var all []ground.Tile
	for index := 0; ; index++ {
		more := false
		for _, pocket := range pockets {
			if index < len(pocket) {
				all = append(all, pocket[index])
				more = true
			}
		}
		if !more {
			return all
		}
	}
}
