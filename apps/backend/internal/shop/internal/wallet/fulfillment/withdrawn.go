package fulfillment

import (
	"context"
	"fmt"
	"strings"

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
	w := wallet.Withdrawal{Submission: submission, Flag: flag, At: event.GetWithdrawnAt().AsTime()}
	for _, grant := range event.GetGrantIds() {
		source, id, _ := strings.Cut(grant, ":")
		switch source {
		case "shekels":
			w.Spends = append(w.Spends, wallet.ID(id))
		case "stripe":
			payment, err := payments.ParsePaymentID(id)
			if err != nil {
				return fmt.Errorf("direct grant: %w", err)
			}
			w.Direct = append(w.Direct, payment)
		}
	}
	if err := s.Returns.Execute(ctx, w); err != nil {
		return fmt.Errorf("return withdrawn flag purchases: %w", err)
	}
	return nil
}
