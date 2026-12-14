package log_receive_xsolla

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Receiver interface {
	ReceiveXsolla(context.Context, []byte, string) (wallet.XsollaNotice, error)
}

func New(inner Receiver, logger *slog.Logger) Log {
	return Log{inner: inner, logger: logger}
}

// Log says what each Xsolla notification did: a payment is rare, and the operator answers for each.
type Log struct {
	inner  Receiver
	logger *slog.Logger
}

func (l Log) ReceiveXsolla(ctx context.Context, raw []byte, authorization string) (wallet.XsollaNotice, error) {
	n, err := l.inner.ReceiveXsolla(ctx, raw, authorization)
	attributes := []any{
		slog.String("kind", string(n.Kind)), slog.Bool("live", n.LiveMode),
		slog.String("order", string(n.Order)), slog.String("session", n.Session.String()),
		slog.Int64("transaction", n.Transaction+n.Settlement.Transaction),
	}
	if n.Settlement.Recorded() {
		attributes = append(attributes, slog.Int("method", n.Settlement.PaymentMethod),
			slog.String("method_name", n.Settlement.PaymentMethodName),
			slog.String("payout", n.Settlement.Payout.Amount+" "+n.Settlement.Payout.Currency))
	}
	if n.RefundID != "" {
		attributes = append(attributes, slog.String("refund", n.RefundID),
			slog.String("refunded", n.Refunded.Amount+" "+n.Refunded.Currency))
	}
	switch {
	case errors.Is(err, wallet.ErrUnsettled) && n.Kind == wallet.XsollaPaid:
		l.logger.ErrorContext(ctx, "Xsolla took a payment the shop refused: check that Xsolla refunded the buyer, "+
			"else refund the buyer in Xsolla or credit the order by hand", append(attributes, slog.Any("error", err))...)
		return n, err //nolint:wrapcheck // a decorator adds nothing.
	case errors.Is(err, wallet.ErrUnsettled):
		l.logger.ErrorContext(ctx, "Xsolla gave money back that the shop did not take back: take the order's Shekels back by hand",
			append(attributes, slog.Any("error", err))...)
		return n, err //nolint:wrapcheck // a decorator adds nothing.
	case errors.Is(err, wallet.ErrUnpaid):
		l.logger.ErrorContext(ctx, "an Xsolla refund names no payment the shop knows: Xsolla retries for 48 hours",
			append(attributes, slog.Any("error", err))...)
		return n, err //nolint:wrapcheck // a decorator adds nothing.
	case err != nil:
		l.logger.WarnContext(ctx, "refused or failed an Xsolla notification", append(attributes, slog.Any("error", err))...)
		return n, err //nolint:wrapcheck // a decorator adds nothing.
	}
	if n.Undated {
		l.logger.WarnContext(ctx, "an Xsolla partial refund came without its date: an equal refund later counts as this one",
			attributes...)
		return n, nil
	}
	l.logger.InfoContext(ctx, "Xsolla notification heard", attributes...)
	return n, nil
}
