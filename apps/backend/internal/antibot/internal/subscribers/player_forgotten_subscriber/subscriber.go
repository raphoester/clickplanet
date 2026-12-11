package player_forgotten_subscriber

import (
	"context"
	"time"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const timeout = 10 * time.Second

type UseCase interface {
	Execute(ctx context.Context, account cheating_cases.AccountID) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*playerv1.PlayerForgotten] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *playerv1.PlayerForgotten) error {
	account, err := cheating_cases.AccountIDOf(event.GetAccountId())
	if err != nil {
		return err //nolint:wrapcheck // the id is the whole event: the sentinel already says what is wrong.
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return s.useCase.Execute(ctx, account) //nolint:wrapcheck // the use case named it.
}
