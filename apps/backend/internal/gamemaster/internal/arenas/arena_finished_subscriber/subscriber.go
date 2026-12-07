package arena_finished_subscriber

import (
	"context"
	"errors"
	"fmt"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/arenas/usecases/end_finished_battle_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const timeout = 10 * time.Second

var (
	ErrNoArena = errors.New("the finish names no arena")
	ErrNoTime  = errors.New("the finish has no time")
)

func New(battles end_finished_battle_usecase.Executor) Subscriber {
	return Subscriber{battles: battles}
}

type Subscriber struct {
	battles end_finished_battle_usecase.Executor
}

var _ cpredis.Handler[*planetv1.ArenaFinished] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *planetv1.ArenaFinished) error {
	if event.GetArenaId() == "" {
		return fmt.Errorf("%w: %v", ErrNoArena, event)
	}
	if err := event.GetFinishedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", ErrNoTime, err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	_, err := s.battles.Execute(ctx, moments.RoundID(event.GetArenaId()), event.GetFinishedAt().AsTime())
	return err //nolint:wrapcheck // the use case named it.
}
