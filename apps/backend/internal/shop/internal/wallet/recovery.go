package wallet

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Work struct {
	ID    ID
	Buyer orders.AccountID
	// Empty for top-ups.
	SpendRequest string
}

func (s *Service) Recover(ctx context.Context) error {
	due, err := s.store.Due(ctx, s.clock.Now())
	if err != nil {
		return fmt.Errorf("claim overdue wallet orders: %w", err)
	}
	var failures []error
	for _, w := range due {
		if ctx.Err() != nil {
			break
		}
		if err := s.retry(ctx, w); err != nil {
			failures = append(failures, fmt.Errorf("recover wallet order %s: %w", w.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Service) retry(ctx context.Context, w Work) error {
	if w.SpendRequest != "" {
		r, err := s.Receipt(ctx, w.Buyer, w.SpendRequest)
		if err != nil || r.State != Processing {
			return err
		}
		if r.Revoking {
			return s.revoke(ctx, r.Delivery())
		}
		return s.deliver(ctx, r.Delivery())
	}
	order, err := s.store.Order(ctx, w.ID)
	if err != nil {
		return fmt.Errorf("recover checkout: %w", err)
	}
	if !order.outstanding() && order.State != Paid {
		return nil
	}
	if order.Session != "" {
		_, err = s.check(ctx, order)
		return err
	}
	if !s.clock.Now().Before(order.ExpiresAt()) {
		if err := s.store.Apply(ctx, order, Result{State: Expired}); err != nil {
			return fmt.Errorf("expire unpublished checkout: %w", err)
		}
	}
	return nil
}

type Recovery struct {
	Service *Service
	Logger  *slog.Logger
}

func (Recovery) Name() string { return "shop-wallet-recovery" }

func (r Recovery) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.Service.Recover(ctx); err != nil {
				r.Logger.ErrorContext(ctx, "wallet recovery failed", slog.Any("error", err))
			}
		}
	}
}
