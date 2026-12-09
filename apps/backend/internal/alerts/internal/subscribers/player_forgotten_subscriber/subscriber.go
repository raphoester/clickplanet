package player_forgotten_subscriber

import (
	"context"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/links"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, account links.AccountID) error
}

// forget_link_usecase and forget_browsers_usecase: the Discord link, then the browsers.
func New(useCases ...UseCase) Subscriber {
	return Subscriber{useCases: useCases}
}

type Subscriber struct {
	useCases []UseCase
}

var _ cpredis.Handler[*playerv1.PlayerForgotten] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *playerv1.PlayerForgotten) error {
	account, err := links.AccountIDOf(event.GetAccountId())
	if err != nil {
		return err //nolint:wrapcheck // the rule named it.
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	for _, useCase := range s.useCases {
		if err := useCase.Execute(ctx, account); err != nil {
			return err //nolint:wrapcheck // the use case named it.
		}
	}
	return nil
}
