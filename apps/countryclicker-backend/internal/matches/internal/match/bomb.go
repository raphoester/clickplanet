package match

import (
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

// Blast is a bomb that went off: ClickPlanet's bomb, on the circle of BombRadius. Every held tile in it goes blank,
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

// blastOf is the tile hit and every tile within BombRadius of it, across water too, as ClickPlanet's bomb: the circle
// the page draws. 19 to 23 tiles inland for 2 rings. The list is the board's own: never write to it.
func (m *Match) blastOf(tile ground.Tile) []ground.Tile {
	return m.ground.Within(tile, m.BombRadius())
}

// BombRadius is the arc of a blast: the page draws its aim in it, and the blast clears the tiles within it.
func (m *Match) BombRadius() float64 {
	return m.ground.Radius(m.rules.Loot.BombRings)
}
