package payments

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type Store interface {
	// ErrUnknownPayment for one never kept. Locked to the end of the transaction a change reads it in.
	Payment(ctx context.Context, id PaymentID) (Payment, error)
	// The payment of the intent a refund or a dispute names; ErrUnknownPayment for one the shop never took. The intent
	// is locked to the end of the transaction, kept or not, as EarlyTakeBack locks it: a payment and its refund, told
	// at once, wait on each other.
	OfIntent(ctx context.Context, intent IntentID) (Payment, error)
	// Every payment for the target, the ones taken back too, the first paid first.
	OfTarget(ctx context.Context, target orders.Target) ([]Payment, error)
	Save(ctx context.Context, payment Payment) error
	// The refund or the dispute lost of the intent heard before any payment of it, and whether one was. The intent is
	// locked to the end of the transaction, as OfIntent locks it.
	EarlyTakeBack(ctx context.Context, intent IntentID) (EarlyTakeBack, bool, error)
	// Keeps a refund or a dispute lost of an intent no payment was kept for. One kept already stays as it was.
	KeepEarlyTakeBack(ctx context.Context, early EarlyTakeBack) error
	// Forgets the early take-backs heard before then.
	ForgetEarlyTakeBacks(ctx context.Context, before time.Time) error
}
