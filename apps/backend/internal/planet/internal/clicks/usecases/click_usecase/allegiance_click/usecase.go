package allegiance_click

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
)

type Allegiances interface {
	Played(ctx context.Context, payer clicks.Payer, asked string) (string, error)
}

func New(implementation click_usecase.IUseCase, allegiances Allegiances) *UseCase {
	return &UseCase{implementation: implementation, allegiances: allegiances}
}

type UseCase struct {
	implementation click_usecase.IUseCase
	allegiances    Allegiances
}

// A flag that cannot be read refuses nothing, as a refusal that cannot be read.
// Execute plays the click for the flag the caller plays for, whatever flag the page asked, and says which.
func (u *UseCase) Execute(ctx context.Context, in click_usecase.In) (click_usecase.Out, error) {
	flag, err := u.allegiances.Played(ctx, clicks.PayerOf(ctx), in.CountryID)
	if err != nil && !errors.Is(err, allegiances.ErrUnread) {
		return click_usecase.Out{Country: flag}, err //nolint:wrapcheck // the book names why.
	}
	in.CountryID = flag

	out, err := u.implementation.Execute(ctx, in)
	out.Country = flag
	return out, err
}
