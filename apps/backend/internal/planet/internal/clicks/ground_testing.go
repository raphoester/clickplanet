//go:build testing

package clicks

import "fmt"

// OneGround is the same ground on every board.
type OneGround struct {
	Ground *Ground
}

func (o OneGround) GroundOf(BoardID) (*Ground, error) {
	return o.Ground, nil
}

// GroundsOf is a ground for each board, by its row: another board is refused.
type GroundsOf map[BoardID]*Ground

func (g GroundsOf) GroundOf(board BoardID) (*Ground, error) {
	ground, found := g[board]
	if !found {
		return nil, fmt.Errorf("board %d is not carried", board)
	}
	return ground, nil
}

// PlayedOn is a ground in play.
func PlayedOn(ground *Ground) *Played {
	played := NewPlayed()
	played.Play(ground)
	return played
}

// PlayedOf is a board of that many tiles in play: what a test that checks tile ids against the board needs.
func PlayedOf(tiles uint32) *Played {
	return PlayedOn(GroundOf(BordersOf(tiles)))
}
