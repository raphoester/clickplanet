package match

import (
	"math/rand/v2"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

// Kind is a charge a box holds: ClickPlanet's spread, enclose, virus, bomb, shield and refill.
type Kind int

const (
	Spread Kind = iota + 1
	Enclose
	Virus
	Bomb
	Shield
	Refill
)

// Charges is what a seat holds of each kind: ClickPlanet's charges.Held, a count each. Nothing lapses, nothing is used on
// its own.
type Charges struct {
	Spreads, Enclosures, Viruses, Bombs, Shields, Refills int
}

func (c Charges) Count(kind Kind) int {
	switch kind {
	case Spread:
		return c.Spreads
	case Enclose:
		return c.Enclosures
	case Virus:
		return c.Viruses
	case Bomb:
		return c.Bombs
	case Shield:
		return c.Shields
	case Refill:
		return c.Refills
	}
	return 0
}

func (c *Charges) add(kind Kind, n int) {
	switch kind {
	case Spread:
		c.Spreads += n
	case Enclose:
		c.Enclosures += n
	case Virus:
		c.Viruses += n
	case Bomb:
		c.Bombs += n
	case Shield:
		c.Shields += n
	case Refill:
		c.Refills += n
	}
}

// within is whether every count is 0 to its size.
func (c Charges) within(loot rules.Loot) bool {
	for _, kind := range []Kind{Spread, Enclose, Virus, Bomb, Shield, Refill} {
		if c.Count(kind) < 0 || c.Count(kind) > sizeOf(loot, kind) {
			return false
		}
	}
	return true
}

// sizeOf is how many of a kind a seat holds at most: a grant past it keeps none.
func sizeOf(loot rules.Loot, kind Kind) int {
	switch kind {
	case Spread:
		return loot.SpreadHeld
	case Enclose:
		return loot.EncloseHeld
	case Virus:
		return loot.VirusHeld
	case Bomb:
		return loot.BombsHeld
	case Shield:
		return loot.ShieldHeld
	case Refill:
		return loot.RefillHeld
	}
	return 0
}

// Loot is a box a take opened: its kind, drawn as it opened, and what the seat kept of it. A kind paid into a full stack
// keeps 0, and is told all the same, as ClickPlanet's.
type Loot struct {
	Seat    int
	Tile    ground.Tile
	Kind    Kind
	Gained  int
	Charges Charges
}

// looted opens the box on each tile the seat took: a strike opens none.
func (m *Match) looted(seat int, takes []Take, random *rand.Rand) []Change {
	var changes []Change
	for _, take := range takes {
		if take.Struck || !m.boxes.at(take.Tile) {
			continue
		}
		changes = append(changes, m.open(seat, take.Tile, random))
	}
	return changes
}

func (m *Match) open(seat int, tile ground.Tile, random *rand.Rand) Change {
	m.boxes.set(tile, false)
	kind, amount := m.content(random)
	held := &m.seats[seat].charges
	gained := min(amount, max(0, sizeOf(m.rules.Loot, kind)-held.Count(kind)))
	held.add(kind, gained)
	return Change{Loot: &Loot{Seat: seat, Tile: tile, Kind: kind, Gained: gained, Charges: *held}}
}

// boxAtHome is whether a box lies on tile and the seat's nation holds it: a click there opens the box and takes nothing.
func (m *Match) boxAtHome(seat int, tile ground.Tile) bool {
	return m.ground.Valid(tile) && m.boxes.at(tile) && m.owners[tile-1] == m.nations[m.seats[seat].Nation].Owner()
}

// content is a box's kind, drawn by the rules' weights, and how many: 1 to the most a box holds of it.
func (m *Match) content(random *rand.Rand) (Kind, int) {
	loot := m.rules.Loot
	w := loot.Weights
	pick := random.IntN(max(1, w.Sum()))
	for _, kind := range []struct {
		kind   Kind
		weight int
		most   int
	}{
		{Spread, w.Spread, loot.SpreadPerBox},
		{Enclose, w.Enclose, loot.EnclosePerBox},
		{Virus, w.Virus, 1},
		{Shield, w.Shield, loot.ShieldPerBox},
		{Refill, w.Refill, 1},
	} {
		if pick < kind.weight {
			return kind.kind, 1 + random.IntN(kind.most)
		}
		pick -= kind.weight
	}
	return Bomb, 1
}

// Charges is what the seat holds.
func (m *Match) Charges(seat int) Charges {
	return m.seats[seat].charges
}

// GuestOf is the guest the seat holds: none for a bot.
func (m *Match) GuestOf(seat int) string {
	return m.seats[seat].Guest
}
