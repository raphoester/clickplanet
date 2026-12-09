package match

import (
	"errors"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

var (
	ErrNoShield    = errors.New("the seat holds no shield")
	ErrNotYourTile = errors.New("a shield goes on a tile of your nation")
	ErrTileFull    = errors.New("the tile holds all the shields it can")
)

// Placement is ClickPlanet's PlaceShield: one shield the seat put on a tile of its nation. A click strikes it as it
// strikes a capital's, a bomb takes one off, and any change of owner takes them all.
type Placement struct {
	Tile    ground.Tile
	Seat    int
	Version uint64
	// The tile's shields after it.
	Shields int
	// What the seat holds after it.
	Charges Charges
}

// PlaceShield is the guest's shield on tile: a tile its nation holds, with fewer than ShieldPerTile on it.
func (m *Match) PlaceShield(guest string, tile ground.Tile) (Placement, error) {
	seat := m.SeatOf(guest)
	if seat < 0 {
		return Placement{}, ErrNotSeated
	}
	if m.phase != Playing {
		return Placement{}, ErrNotPlaying
	}
	if m.out[m.seats[seat].Nation] {
		return Placement{}, ErrOut
	}
	if err := m.shieldable(seat, tile); err != nil {
		return Placement{}, err
	}
	return m.shield(seat, tile), nil
}

// shieldable is whether the seat may put a shield on tile, in ClickPlanet's order: the tile, then the stack.
func (m *Match) shieldable(seat int, tile ground.Tile) error {
	if !m.ground.Valid(tile) {
		return ErrOffBoard
	}
	if m.owners[tile-1] != m.nations[m.seats[seat].Nation].Owner() {
		return ErrNotYourTile
	}
	if int(m.shields[tile-1]) >= m.rules.Loot.ShieldPerTile {
		return ErrTileFull
	}
	if m.seats[seat].charges.Shields == 0 {
		return ErrNoShield
	}
	return nil
}

// shield puts one of the seat's shields on tile, once shieldable said it may: a guest's placement, or a bot's.
func (m *Match) shield(seat int, tile ground.Tile) Placement {
	m.seats[seat].charges.Shields--
	m.shields[tile-1]++
	m.version++
	return Placement{
		Tile: tile, Seat: seat, Version: m.version, Shields: int(m.shields[tile-1]), Charges: m.seats[seat].charges,
	}
}
