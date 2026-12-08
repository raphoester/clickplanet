package match

import (
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

// Blast is a bomb that went off: ClickPlanet's bomb, on a disc of BombRings rings. Every held tile in it goes blank,
// whoever's it was, but a shielded one, which loses one shield and keeps its flag. Nobody takes a tile: the blank is
// neutral ground.
type Blast struct {
	// The tile it hit.
	Tile    ground.Tile
	Seat    int
	Version uint64
	// The tiles it cleared, now neutral.
	Cleared []ground.Tile
	// The shielded tiles it struck, each with the shields it kept.
	Struck []Strike
	// What the seat holds after it.
	Charges Charges
	Fall
}

type Strike struct {
	Tile    ground.Tile
	Shields int
}

// Drop is the guest's bomb on tile: any tile within BombRange steps of its nation's land, held or not.
func (m *Match) Drop(guest string, tile ground.Tile) (Blast, error) {
	seat := m.SeatOf(guest)
	if seat < 0 {
		return Blast{}, ErrNotSeated
	}
	if m.phase != Playing {
		return Blast{}, ErrNotPlaying
	}
	if m.out[m.seats[seat].Nation] {
		return Blast{}, ErrOut
	}
	if !m.ground.Valid(tile) {
		return Blast{}, ErrOffBoard
	}
	if m.seats[seat].charges.Bombs == 0 {
		return Blast{}, ErrNoBomb
	}
	if !m.inRange(m.seats[seat].Nation, tile) {
		return Blast{}, ErrFar
	}
	return m.blast(seat, tile), nil
}

// inRange is whether tile is within BombRange steps of the nation's land, as a take walks.
func (m *Match) inRange(nation int, tile ground.Tile) bool {
	owner := m.nations[nation].Owner()
	return m.ground.Near(tile, m.rules.Loot.BombRange, func(near ground.Tile) bool { return m.owners[near-1] == owner })
}

func (m *Match) blast(seat int, tile ground.Tile) Blast {
	m.seats[seat].charges.Bombs--
	m.version++
	blast := Blast{Tile: tile, Seat: seat, Version: m.version}
	for _, hit := range m.blastOf(tile) {
		switch {
		case m.owners[hit-1] == 0:
		case m.shields[hit-1] > 0:
			m.shields[hit-1]--
			blast.Struck = append(blast.Struck, Strike{Tile: hit, Shields: int(m.shields[hit-1])})
		default:
			m.set(hit, 0, 0)
			blast.Cleared = append(blast.Cleared, hit)
		}
	}
	blast.Charges = m.seats[seat].charges
	blast.Fall = m.fall()
	return blast
}

// blastOf is the tile hit and every tile BombRings steps around it: 19 tiles inland for 2 rings, on any board.
func (m *Match) blastOf(tile ground.Tile) []ground.Tile {
	return append([]ground.Tile{tile}, m.ground.Disc(tile, m.rules.Loot.BombRings)...)
}

// BombRadius is the arc the page draws a blast's aim in.
func (m *Match) BombRadius() float64 {
	return m.ground.Radius(m.rules.Loot.BombRings)
}
