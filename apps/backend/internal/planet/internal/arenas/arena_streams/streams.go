package arena_streams

import (
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/notices"
)

type Board interface {
	PublishArenaFinished(finished notices.ArenaFinished)
}

func New(board Board) Streams {
	return Streams{board: board}
}

// Streams tells every stream open that the arena finished.
type Streams struct {
	board Board
}

func (s Streams) Finished(finishing arenas.Finishing) {
	s.board.PublishArenaFinished(notices.ArenaFinished{Arena: string(finishing.ID), At: finishing.FinishedAt})
}
