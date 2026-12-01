package tiles_moved_subscriber

import (
	"context"
	"errors"
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/announcements/usecases/announce_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in announce_move_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*planetv1.TilesMoved] = Subscriber{}

var (
	errNoAccount = errors.New("the move names no account")
	errNoTime    = errors.New("the move has no time")
)

func (s Subscriber) Handle(ctx context.Context, event *planetv1.TilesMoved) error {
	account := messages.AccountIDOf(event.GetAccountId())
	if account == messages.NoAccount {
		return fmt.Errorf("%w: %q", errNoAccount, event.GetAccountId())
	}
	if err := event.GetMovedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, announce_move_usecase.In{ //nolint:wrapcheck // the use case named it.
		Position: event.GetPosition(), Account: account, Country: event.GetCountry(), Tiles: event.GetTiles(),
		At: event.GetMovedAt().AsTime(),
	})
}
