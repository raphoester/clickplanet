package stakemessage

import (
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type Grounds interface {
	GroundOf(id clicks.BoardID) (*clicks.Ground, error)
}

func BoardName(grounds Grounds, board clicks.BoardID) (string, error) {
	ground, err := grounds.GroundOf(board)
	if err != nil {
		return "", fmt.Errorf("failed to name board %d: %w", board, err)
	}
	return string(ground.Name()), nil
}
