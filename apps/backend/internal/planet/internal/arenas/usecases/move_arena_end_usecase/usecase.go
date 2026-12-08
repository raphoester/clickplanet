package move_arena_end_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
)

type Arenas interface {
	Find(ctx context.Context, id arenas.ID) (arenas.Arena, error)
	MoveEnd(ctx context.Context, moving arenas.Moving) error
}

type InPlay interface {
	Move(moving arenas.Moving)
}

type Executor interface {
	// Execute answers the move it made, if any.
	Execute(ctx context.Context, id arenas.ID, endsAt time.Time) (arenas.Moving, bool, error)
}

func New(kept Arenas, inPlay InPlay) *UseCase {
	return &UseCase{kept: kept, inPlay: inPlay}
}

type UseCase struct {
	kept   Arenas
	inPlay InPlay
}

var _ Executor = (*UseCase)(nil)

// Execute keeps the arena's sooner end, then freezes its map from its freeze before that end: at once for an end within
// the freeze or past. The same end again changes nothing.
func (u *UseCase) Execute(ctx context.Context, id arenas.ID, endsAt time.Time) (arenas.Moving, bool, error) {
	arena, err := u.kept.Find(ctx, id)
	if err != nil {
		return arenas.Moving{}, false, err //nolint:wrapcheck // the store names it.
	}
	moving, moves, err := arena.MoveEnd(endsAt)
	if err != nil || !moves {
		return arenas.Moving{}, false, err //nolint:wrapcheck // the arena names it.
	}
	if err := u.kept.MoveEnd(ctx, moving); err != nil {
		return arenas.Moving{}, false, err //nolint:wrapcheck // the store names it.
	}
	u.inPlay.Move(moving)
	return moving, true, nil
}
