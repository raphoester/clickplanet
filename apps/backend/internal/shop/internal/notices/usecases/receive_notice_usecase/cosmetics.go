package receive_notice_usecase

import (
	"context"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
)

type WithCosmetics struct {
	Plans *UseCase
	Sales *cosmetics.Sales
}

func (u WithCosmetics) Execute(ctx context.Context, n notices.Notice) error {
	if (n.Kind == notices.Cosmetic || n.Kind == notices.TakenBack) && !u.Sales.AcceptsMode(n.LiveMode) {
		return fmt.Errorf("%w: wrong Stripe mode", notices.ErrInvalidNote)
	}
	if n.Kind == notices.Cosmetic {
		if err := u.Sales.Confirm(ctx, n.Cosmetic); err != nil {
			return fmt.Errorf("confirm cosmetic order %s: %w", n.Cosmetic.Order, err)
		}
		return nil
	}
	if err := u.Plans.Execute(ctx, n); err != nil {
		return err
	}
	if n.Kind == notices.TakenBack {
		if err := u.Sales.Reverse(ctx, n.Intent, n.At); err != nil {
			return fmt.Errorf("reverse cosmetic purchase: %w", err)
		}
	}
	return nil
}
