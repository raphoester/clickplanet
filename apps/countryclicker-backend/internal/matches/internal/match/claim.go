package match

import (
	"slices"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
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
	var seen []ground.Tile
	var pockets [][]ground.Tile
	for _, start := range m.ground.Neighbours(closing) {
		if slices.Contains(seen, start) || m.owners[start-1] == owner {
			continue
		}
		from := len(seen)
		if m.flood(start, owner, maxTiles, &seen) {
			pockets = append(pockets, seen[from:len(seen):len(seen)])
		}
	}
	return joined(pockets)
}

// flood adds to seen the tiles start reaches past owner's land and the tiles seen already, and is whether they are a
// pocket: no edge, and maxTiles at most. A pocket is small, so seen is looked through rather than hashed.
func (m *Match) flood(start ground.Tile, owner Owner, maxTiles int, seen *[]ground.Tile) bool {
	from := len(*seen)
	*seen = append(*seen, start)
	for index := from; index < len(*seen); index++ {
		tile := (*seen)[index]
		if m.ground.OnEdge(tile) {
			return false
		}
		for _, next := range m.ground.Neighbours(tile) {
			if slices.Contains(*seen, next) || m.owners[next-1] == owner {
				continue
			}
			if len(*seen)-from == maxTiles {
				return false
			}
			*seen = append(*seen, next)
		}
	}
	return true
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
