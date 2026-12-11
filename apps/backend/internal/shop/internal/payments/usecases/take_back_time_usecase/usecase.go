package take_back_time_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type PaidTime interface {
	TakeBack(ctx context.Context, id payments.PaymentID) error
}

func New(paidTime PaidTime) UseCase {
	return UseCase{paidTime: paidTime}
}

type UseCase struct {
	paidTime PaidTime
}

// Execute asks the flags module to take back a payment's time. ErrRefused for good: the shop keeps nothing of it.
func (u UseCase) Execute(ctx context.Context, id payments.PaymentID) error {
	return u.paidTime.TakeBack(ctx, id) //nolint:wrapcheck // the adapter named it.
}
