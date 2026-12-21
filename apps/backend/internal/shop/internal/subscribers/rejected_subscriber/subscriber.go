package rejected_subscriber

import (
	"context"
	"errors"
	"fmt"
	"time"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/subscribers/removed_subscriber"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet/fulfillment"
)

type UseCase interface {
	Execute(ctx context.Context, submission string, at time.Time) error
}

type Subscriber struct {
	Refund  UseCase
	Sales   removed_subscriber.Subscriber
	Returns fulfillment.Withdrawn
}

func (s Subscriber) Handle(ctx context.Context, event *flagsv1.SubmissionRejected) error {
	if err := event.GetRejectedAt().CheckValid(); err != nil {
		return fmt.Errorf("time of rejection: %w", err)
	}
	at := event.GetRejectedAt().AsTime()
	if !event.GetApprovalWithdrawn() {
		if err := s.Refund.Execute(ctx, event.GetSubmissionId(), at); err != nil {
			return fmt.Errorf("refund rejected submission: %w", err)
		}
		return nil
	}
	submission, err := orders.ParseTarget(event.GetSubmissionId(), "")
	if err != nil {
		return fmt.Errorf("withdrawn submission: %w", err)
	}
	return errors.Join(s.Sales.StopTargets(ctx, []orders.Target{submission}, at),
		s.Returns.Return(ctx, submission, orders.Target{}, at, event.GetHeldGrantIds()))
}
