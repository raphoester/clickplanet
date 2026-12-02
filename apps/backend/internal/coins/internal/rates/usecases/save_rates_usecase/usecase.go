package save_rates_usecase

import (
	"context"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
)

func New(store rates.Store) *UseCase {
	return &UseCase{store: store}
}

type UseCase struct {
	store rates.Store
}

func (u *UseCase) Execute(ctx context.Context, in *coinsv1.Rules) error {
	kept, err := rates.RatesOf(in)
	if err != nil {
		return err //nolint:wrapcheck // it names every rate that cannot play.
	}
	return u.store.Save(ctx, kept) //nolint:wrapcheck // the store says what it could not keep.
}
