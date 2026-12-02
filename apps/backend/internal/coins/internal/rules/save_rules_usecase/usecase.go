package save_rules_usecase

import (
	"context"
	"errors"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func New(
	transactioner cpatomic.Transactioner, rates rates.Store, offers offers.Store, sales flagtime.SaleStore,
) *UseCase {
	return &UseCase{transactioner: transactioner, rates: rates, offers: offers, sales: sales}
}

type UseCase struct {
	transactioner cpatomic.Transactioner
	rates         rates.Store
	offers        offers.Store
	sales         flagtime.SaleStore
}

func (u *UseCase) Execute(ctx context.Context, in *coinsv1.Rules) error {
	paid, ratesErr := rates.RatesOf(in)
	sold, offersErr := offers.OffersOf(in.GetBonuses())
	sale, saleErr := flagtime.SaleOf(in.GetFlagTime())
	if err := errors.Join(ratesErr, offersErr, saleErr); err != nil {
		return err //nolint:wrapcheck // each names every value that cannot play.
	}
	return u.transactioner.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the stores say what they could not keep.
		if err := u.rates.Save(ctx, paid); err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		if err := u.offers.Save(ctx, sold); err != nil {
			return err //nolint:wrapcheck // the store named it.
		}
		return u.sales.Save(ctx, sale) //nolint:wrapcheck // the store named it.
	})
}
