package fulfillment

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Withdrawn struct {
	Returns wallet.FlagReturns
}

func (s Withdrawn) Handle(ctx context.Context, event *flagsv1.FlagApprovalWithdrawn) error {
	submission, err := orders.ParseTarget(event.GetSubmissionId(), "")
	if err != nil {
		return fmt.Errorf("withdrawn submission: %w", err)
	}
	flag, err := orders.ParseTarget("", event.GetFlag())
	if err != nil {
		return fmt.Errorf("withdrawn flag: %w", err)
	}
	if err := event.GetWithdrawnAt().CheckValid(); err != nil {
		return fmt.Errorf("withdrawal time: %w", err)
	}
	return s.Return(ctx, submission, flag, event.GetWithdrawnAt().AsTime(), event.GetGrantIds())
}

func (s Withdrawn) Return(ctx context.Context, submission, flag orders.Target, at time.Time, grants []string) error {
	w := wallet.Withdrawal{Submission: submission, Flag: flag, At: at}
	var failures []error
	for _, grant := range grants {
		source, id, _ := strings.Cut(grant, ":")
		switch source {
		case "shekels":
			w.Spends = append(w.Spends, wallet.ID(id))
		case "stripe":
			payment, err := payments.ParsePaymentID(id)
			if err != nil {
				failures = append(failures, fmt.Errorf("direct grant: %w", err))
				continue
			}
			w.Direct = append(w.Direct, payment)
		default:
			failures = append(failures, fmt.Errorf("%w: unknown grant %q", wallet.ErrUnknown, grant))
		}
	}
	if err := s.Returns.Execute(ctx, w); err != nil {
		failures = append(failures, fmt.Errorf("return withdrawn flag purchases: %w", err))
	}
	return errors.Join(failures...)
}
