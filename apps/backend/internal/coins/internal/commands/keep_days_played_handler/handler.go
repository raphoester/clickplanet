package keep_days_played_handler

import (
	"context"
	"fmt"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played/usecases/keep_days_played_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type UseCase interface {
	Execute(ctx context.Context, in keep_days_played_usecase.In) error
}

func New(useCase UseCase) Handler {
	return Handler{useCase: useCase}
}

// The command's edge: the days an account played, as progression counts them.
type Handler struct {
	useCase UseCase
}

var _ cpredis.Handler[*coinsv1.KeepDaysPlayed] = Handler{}

func (h Handler) Handle(ctx context.Context, command *coinsv1.KeepDaysPlayed) error {
	account, err := wallets.AccountIDOf(command.GetAccountId())
	if err != nil {
		return fmt.Errorf("days played: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return h.useCase.Execute(ctx, keep_days_played_usecase.In{ //nolint:wrapcheck // the use case named it.
		Account: account, Days: command.GetDaysPlayed(), DecidedAt: command.GetDecidedAt().AsTime(),
	})
}
