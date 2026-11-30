package refuse_payment_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type In struct {
	Payment payments.PaymentID
	// As the flags module said it.
	Why string
	At  time.Time
}

func New(db cpatomic.Transactioner, store payments.Store, outbox cpatomic.Outbox) *UseCase {
	return &UseCase{db: db, store: store, outbox: outbox}
}

type UseCase struct {
	db     cpatomic.Transactioner
	store  payments.Store
	outbox cpatomic.Outbox
}

// Execute keeps a payment the flags module refused for good, and tells it in the same transaction: the shop's own
// subscriber refunds it and cancels what may still charge. Heard again, by a call answered again or by the flags'
// TimeRefused, it finds the payment refused already and tells nothing more; one taken back already stays so.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		payment, err := u.store.Payment(ctx, in.Payment)
		if err != nil {
			return fmt.Errorf("failed to read the payment: %w", err)
		}
		refused, told, changed := payment.Refused(in.Why, in.At)
		if !changed {
			return nil
		}
		if err := u.store.Save(ctx, refused); err != nil {
			return fmt.Errorf("failed to keep the payment refused: %w", err)
		}
		if err := u.outbox.Record(ctx, told); err != nil {
			return fmt.Errorf("failed to tell the payment refused: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to refuse the payment %s: %w", in.Payment, err)
	}
	return nil
}
