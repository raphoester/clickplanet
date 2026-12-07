package arena_finished_subscriber_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/arena_finished_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/end_finished_battle_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
)

type battles struct {
	arena      moments.RoundID
	finishedAt time.Time
}

func (b *battles) Execute(_ context.Context, arena moments.RoundID, finishedAt time.Time) (end_finished_battle_usecase.Ended, error) {
	b.arena, b.finishedAt = arena, finishedAt
	return end_finished_battle_usecase.Ended{}, nil
}

func TestAFinishEndsTheBattleOfItsArena(t *testing.T) {
	heard := &battles{}
	at := time.Date(2026, 10, 30, 20, 30, 0, 0, time.UTC)

	require.NoError(t, arena_finished_subscriber.New(heard).Handle(t.Context(), &planetv1.ArenaFinished{
		ArenaId: "battle-1", FinishedAt: timestamppb.New(at),
	}))

	assert.Equal(t, &battles{arena: "battle-1", finishedAt: at}, heard)
}

func TestAFinishWithNoArenaOrNoTimeIsRefused(t *testing.T) {
	subscriber := arena_finished_subscriber.New(&battles{})

	require.ErrorIs(t, subscriber.Handle(t.Context(), &planetv1.ArenaFinished{FinishedAt: timestamppb.Now()}),
		arena_finished_subscriber.ErrNoArena)
	require.ErrorIs(t, subscriber.Handle(t.Context(), &planetv1.ArenaFinished{ArenaId: "battle-1"}),
		arena_finished_subscriber.ErrNoTime)
}
