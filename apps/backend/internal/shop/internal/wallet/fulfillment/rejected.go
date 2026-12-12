package fulfillment

import (
	"context"
	"fmt"
	"time"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Wallet interface {
	Reject(ctx context.Context, submission string, rejectedAt time.Time) error
}

// Rejected subscribes separately from cash refunds so neither depends on the other's availability.
func Rejected(spends Wallet) Subscriber {
	return Subscriber{spends: spends}
}

type Subscriber struct {
	spends Wallet
}

var _ cpredis.Handler[*flagsv1.SubmissionRejected] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *flagsv1.SubmissionRejected) error {
	if _, err := orders.ParseTarget(event.GetSubmissionId(), ""); err != nil {
		return fmt.Errorf("rejected submission: %w", err)
	}
	if err := event.GetRejectedAt().CheckValid(); err != nil {
		return fmt.Errorf("time of rejection: %w", err)
	}
	if err := s.spends.Reject(ctx, event.GetSubmissionId(), event.GetRejectedAt().AsTime()); err != nil {
		return fmt.Errorf("restore spends for the rejected submission: %w", err)
	}
	return nil
}
