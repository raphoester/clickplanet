package cosmetics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// An expired browser redirect cannot decide the outcome of a delayed payment.
// Check outstanding sessions even when the offer or sales switch is gone.
func (s *Sales) Recover(ctx context.Context) error {
	ids, err := s.store.Due(ctx, s.clock.Now())
	if err != nil {
		return fmt.Errorf("read overdue cosmetic orders: %w", err)
	}
	var failures []error
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		if err := s.recoverOrder(ctx, id); err != nil {
			failures = append(failures, fmt.Errorf("recover cosmetic order %s: %w", id, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Sales) recoverOrder(ctx context.Context, id OrderID) error {
	order, err := s.store.Order(ctx, id)
	if err != nil {
		return fmt.Errorf("read cosmetic order: %w", err)
	}
	if order.State != Pending && order.State != Processing {
		return nil
	}
	if order.Session != "" {
		_, err = s.check(ctx, order)
		return err
	}
	if !s.clock.Now().Before(order.ExpiresAt()) {
		if err := s.store.Apply(ctx, order, Result{State: Expired}, s.clock.Now()); err != nil {
			return fmt.Errorf("release unopened reservation: %w", err)
		}
	}
	return nil
}

type Recovery struct {
	Sales  *Sales
	Logger *slog.Logger
}

func (Recovery) Name() string { return "shop-cosmetic-recovery" }

func (r Recovery) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.Sales.Recover(ctx); err != nil {
				r.Logger.ErrorContext(ctx, "cosmetic recovery failed", slog.Any("error", err))
			}
		}
	}
}
