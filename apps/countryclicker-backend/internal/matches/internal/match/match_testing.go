//go:build testing

package match

import "github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"

// Give hands the seat charges, as if it looted them.
func (m *Match) Give(seat int, charges Charges) {
	m.seats[seat].charges = charges
}

// PutBox lays a box on tile.
func (m *Match) PutBox(tile ground.Tile) {
	m.boxes[tile-1] = true
}

// Hold gives the tiles to the seat's nation, as takes would, with no reach and no cut.
func (m *Match) Hold(seat int, tiles ...ground.Tile) {
	owner := m.nations[m.seats[seat].Nation].Owner()
	for _, tile := range tiles {
		m.set(tile, owner, seat+1)
	}
	m.lost = nil
}
