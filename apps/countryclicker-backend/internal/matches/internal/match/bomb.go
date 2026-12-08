package match

import (
	"math/rand/v2"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

// Blast is a bomb that went off: ClickPlanet's bomb, copied. Every held tile in its circle goes blank, whoever's it was,
// but a shielded one, which loses one shield and keeps its flag. Nobody takes a tile: the blank is neutral ground.
type Blast struct {
	// The tile it hit.
	Tile    ground.Tile
	Seat    int
	Version uint64
	// The tiles it cleared, now neutral.
	Cleared []ground.Tile
	// The shielded tiles it struck, each with the shields it kept.
	Struck []Strike
	// The bombs the seat holds after it.
	Bombs int
	Fall
}

type Strike struct {
	Tile    ground.Tile
	Shields int
}

// Drop is the guest's bomb on tile: anywhere on the board, held or not, as ClickPlanet's.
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
	if m.seats[seat].bombs == 0 {
		return Blast{}, ErrNoBomb
	}
	return m.drop(seat, tile), nil
}

func (m *Match) drop(seat int, tile ground.Tile) Blast {
	m.seats[seat].bombs--
	m.version++
	blast := Blast{Tile: tile, Seat: seat, Version: m.version, Bombs: m.seats[seat].bombs}
	for _, hit := range m.ground.Blast(tile, m.bombRadius) {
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
	blast.Fall = m.fall()
	return blast
}

// BombRadius is the arc a bomb clears around the tile it hits, for the page's aiming ring.
func (m *Match) BombRadius() float64 {
	return m.bombRadius
}

// botBomb is where a bot holding a bomb drops it: of BombAim enemy tiles drawn at random, the one whose blast takes the
// most from its enemies, its own losses counted twice. None when no blast would hurt its enemies more than itself.
func (m *Match) botBomb(nation int, random *rand.Rand) (ground.Tile, bool) {
	own := m.nations[nation].Owner()
	var enemy []ground.Tile
	for i, owner := range m.owners {
		if owner != 0 && owner != own {
			enemy = append(enemy, ground.Tile(i+1))
		}
	}
	if len(enemy) == 0 {
		return 0, false
	}
	best, bestScore := ground.Tile(0), 0
	for range m.botPlay.BombAim {
		candidate := enemy[random.IntN(len(enemy))]
		score := 0
		for _, hit := range m.ground.Blast(candidate, m.bombRadius) {
			switch m.owners[hit-1] {
			case 0:
			case own:
				score -= 2
			default:
				score++
			}
		}
		if score > bestScore {
			best, bestScore = candidate, score
		}
	}
	return best, bestScore > 0
}

// Bombs is what the seat holds.
func (m *Match) Bombs(seat int) int {
	return m.seats[seat].bombs
}

// Grant is the bombs every seat holds after a grant, by seat, and when the next one comes: zero for none.
type Grant struct {
	Bombs []int
	Next  time.Time
}

func (m *Match) Granted() Grant {
	grant := Grant{Bombs: make([]int, len(m.seats))}
	for i, seat := range m.seats {
		grant.Bombs[i] = seat.bombs
	}
	grant.Next, _ = m.NextBomb()
	return grant
}
