package finish_arena_usecase

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Arenas interface {
	Playing(ctx context.Context) (arenas.Arena, error)
	Finish(ctx context.Context, finishing arenas.Finishing) error
}

// Map is the map in play: the flags it still holds in the game.
type Map interface {
	Standing() clicks.Standing
}

type InPlay interface {
	Finish(id arenas.ID)
}

// Streams tells every page's stream that the arena finished.
type Streams interface {
	Finished(finishing arenas.Finishing)
}

type Executor interface {
	// Execute answers the arena it finished, if any.
	Execute(ctx context.Context) (arenas.Finishing, bool, error)
}

func New(
	transactioner cpatomic.Transactioner, kept Arenas, outbox cpatomic.Outbox, played Map, rules func() arenas.Rules,
	inPlay InPlay, streams Streams, clock cptime.Clock,
) *UseCase {
	return &UseCase{
		transactioner: transactioner, kept: kept, outbox: outbox, played: played, rules: rules, inPlay: inPlay,
		streams: streams, clock: clock,
	}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	kept          Arenas
	outbox        cpatomic.Outbox
	played        Map
	rules         func() arenas.Rules
	inPlay        InPlay
	streams       Streams
	clock         cptime.Clock
}

var _ Executor = (*UseCase)(nil)

// Execute finishes the arena that plays once its game is over under the rules in force: it keeps it finished with the
// ArenaFinished it tells, in one transaction, then freezes its map and tells every stream. An arena finishes once.
func (u *UseCase) Execute(ctx context.Context) (arenas.Finishing, bool, error) {
	if !u.rules().Over(u.played.Standing()) {
		return arenas.Finishing{}, false, nil
	}
	arena, err := u.kept.Playing(ctx)
	if err != nil {
		return arenas.Finishing{}, false, err //nolint:wrapcheck // the store names it.
	}
	finishing, finishes := arena.Finish(u.clock.Now())
	if !finishes {
		return arenas.Finishing{}, false, nil
	}

	if err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		if err := u.kept.Finish(ctx, finishing); err != nil {
			return err //nolint:wrapcheck // the store names it.
		}
		return u.outbox.Record(ctx, &planetv1.ArenaFinished{ //nolint:wrapcheck // the outbox names it.
			ArenaId: string(finishing.ID), FinishedAt: timestamppb.New(finishing.FinishedAt),
		})
	}); err != nil {
		return arenas.Finishing{}, false, fmt.Errorf("failed to finish arena %s: %w", finishing.ID, err)
	}

	u.inPlay.Finish(finishing.ID)
	u.streams.Finished(finishing)
	return finishing, true, nil
}
