package removed_subscriber

import (
	"context"
	"errors"
	"fmt"
	"time"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts/usecases/stop_sales_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Subscriber struct {
	Removals checkouts.Removals
	Stop     stop_sales_usecase.UseCase
}

func (s Subscriber) Handle(ctx context.Context, event *flagsv1.FlagRemoved) error {
	if err := event.GetRemovedAt().CheckValid(); err != nil {
		return fmt.Errorf("removal time: %w", err)
	}
	at := event.GetRemovedAt().AsTime()
	flag, err := orders.ParseTarget("", event.GetFlag())
	if err != nil {
		return fmt.Errorf("removed flag: %w", err)
	}
	targets := []orders.Target{flag}
	for _, id := range event.GetSubmissionIds() {
		submission, err := orders.ParseTarget(id, "")
		if err != nil {
			return fmt.Errorf("removed submission: %w", err)
		}
		targets = append(targets, submission)
	}
	return s.StopTargets(ctx, targets, at)
}

func (s Subscriber) StopTargets(ctx context.Context, targets []orders.Target, at time.Time) error {
	for _, target := range targets {
		if err := s.Removals.Remove(ctx, target, at); err != nil {
			return fmt.Errorf("remember removal: %w", err)
		}
	}
	var failures []error
	for _, target := range targets {
		if err := s.Stop.Execute(ctx, target, at); err != nil {
			failures = append(failures, fmt.Errorf("stop selling removed flag: %w", err))
		}
	}
	return errors.Join(failures...)
}
