package lobby_created_subscriber

import (
	"context"
	"errors"
	"fmt"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_lobby_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in announce_lobby_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*lobbiesv1.LobbyCreated] = Subscriber{}

var (
	errNoLobby   = errors.New("the lobby has no id")
	errNoAccount = errors.New("the lobby names no organiser")
	errNoTime    = errors.New("the lobby has no time")
)

func (s Subscriber) Handle(ctx context.Context, event *lobbiesv1.LobbyCreated) error {
	if event.GetLobbyId() == "" {
		return errNoLobby
	}
	organiser := lines.AccountIDOf(event.GetOrganiserAccountId())
	if organiser == lines.NoAccount {
		return fmt.Errorf("%w: %q", errNoAccount, event.GetOrganiserAccountId())
	}
	if err := event.GetCreatedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, announce_lobby_usecase.In{ //nolint:wrapcheck // the use case named it.
		Lobby: event.GetLobbyId(), Organiser: organiser, Country: event.GetCountryId(), Board: event.GetBoard(),
		Province: event.GetProvinceId(), Count: event.GetCount(), At: event.GetCreatedAt().AsTime(),
	})
}
