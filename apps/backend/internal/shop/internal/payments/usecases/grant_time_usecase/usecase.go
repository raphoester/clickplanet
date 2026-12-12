package grant_time_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type PaidTime interface {
	Grant(ctx context.Context, taken payments.Taken) error
}

func New(
	db cpatomic.Transactioner, paidTime PaidTime, store payments.Store, outbox cpatomic.Outbox, clock cptime.Clock,
) *UseCase {
	return &UseCase{db: db, paidTime: paidTime, store: store, outbox: outbox, clock: clock}
}

type UseCase struct {
	db       cpatomic.Transactioner
	paidTime PaidTime
	store    payments.Store
	outbox   cpatomic.Outbox
	clock    cptime.Clock
}

// Execute asks for a payment's time: a refusal for good keeps it refused, told once, and answers ErrRefused.
func (u *UseCase) Execute(ctx context.Context, taken payments.Taken) error {
	refusal := u.paidTime.Grant(ctx, taken)
	if refusal == nil {
		return u.store.MarkGranted(ctx, taken.ID, u.clock.Now()) //nolint:wrapcheck // the store names it.
	}
	if !errors.Is(refusal, payments.ErrRefused) {
		return refusal //nolint:wrapcheck // the adapter named it.
	}
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		payment, err := u.store.Payment(ctx, taken.ID)
		if err != nil {
			return fmt.Errorf("failed to read the payment: %w", err)
		}
		refused, told, changed := payment.Refused(u.clock.Now())
		if !changed {
			return nil
		}
		if err := u.store.Save(ctx, refused); err != nil {
			return fmt.Errorf("failed to keep the payment refused: %w", err)
		}
		if err := u.outbox.Record(ctx, told); err != nil {
			return fmt.Errorf("failed to tell the payment was refused: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to keep that the flags module refused %s: %w", taken.ID, err)
	}
	return refusal //nolint:wrapcheck // the adapter named it.
}
