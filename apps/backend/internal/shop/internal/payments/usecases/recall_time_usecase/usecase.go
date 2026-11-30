package recall_time_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type In struct {
	Payment payments.PaymentID
	// When it was refunded, or the dispute lost.
	At time.Time
}

// Flags takes a payment's time back, once per payment, before its grant or after.
type Flags interface {
	TakeBackTime(ctx context.Context, payment payments.PaymentID, at time.Time) error
}

func New(flags Flags) *UseCase {
	return &UseCase{flags: flags}
}

type UseCase struct {
	flags Flags
}

// Execute asks the flags module to take back the time a payment taken back bought. It refuses nothing for good: any
// error is no answer, and the payment is asked for again.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	return u.flags.TakeBackTime(ctx, in.Payment, in.At) //nolint:wrapcheck // the flags' adapter named it.
}
