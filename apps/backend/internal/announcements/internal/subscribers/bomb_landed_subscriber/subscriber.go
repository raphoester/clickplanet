package bomb_landed_subscriber

import (
	"context"
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_bomb_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in announce_bomb_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*planetv1.BombLanded] = Subscriber{}

var (
	errNoAccount = errors.New("the bomb names no account")
	errNoTime    = errors.New("the bomb has no time")
)

func (s Subscriber) Handle(ctx context.Context, event *planetv1.BombLanded) error {
	account := lines.AccountIDOf(event.GetAccountId())
	if account == lines.NoAccount {
		return fmt.Errorf("%w: %q", errNoAccount, event.GetAccountId())
	}
	if err := event.GetLandedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	grounds := make([]string, len(event.GetGrounds()))
	for i, hit := range event.GetGrounds() {
		grounds[i] = hit.GetGround()
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, announce_bomb_usecase.In{ //nolint:wrapcheck // the use case named it.
		Position: event.GetPosition(),
		Account:  account,
		Country:  event.GetCountry(),
		Ground:   event.GetGround(),
		Landmass: event.GetLandmassId(),
		Tile:     event.GetTileId(),
		Cleared:  event.GetCleared(),
		Grounds:  grounds,
		Fish:     event.GetFish(),
		At:       event.GetLandedAt().AsTime(),
	})
}
