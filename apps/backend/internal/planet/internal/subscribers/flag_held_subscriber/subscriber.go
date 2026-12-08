package flag_held_subscriber

import (
	"context"
	"errors"
	"fmt"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves/usecases/offer_move_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

var (
	ErrNoFlag = errors.New("the fact names no flag")
	errNoTime = errors.New("the fact has no time")
)

type UseCase interface {
	Execute(ctx context.Context, in offer_move_usecase.In) error
}

func New(useCase UseCase) Subscriber {
	return Subscriber{useCase: useCase}
}

type Subscriber struct {
	useCase UseCase
}

var _ cpredis.Handler[*flagsv1.FlagHeld] = Subscriber{}

// Handle offers the holder a move of its tiles to the flag: told twice, offered once.
func (s Subscriber) Handle(ctx context.Context, event *flagsv1.FlagHeld) error {
	if event.GetFlag() == "" {
		return fmt.Errorf("%w: %v", ErrNoFlag, event)
	}
	account, err := moves.AccountIDOf(event.GetAccountId())
	if err != nil {
		return err //nolint:wrapcheck // the parse names it.
	}
	if err := event.GetHeldAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", errNoTime, err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	return s.useCase.Execute(ctx, offer_move_usecase.In{ //nolint:wrapcheck // the use case names it.
		Account: account, Flag: event.GetFlag(), At: event.GetHeldAt().AsTime(),
	})
}
