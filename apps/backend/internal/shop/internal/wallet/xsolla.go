package wallet

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

// XsollaGateway opens Pay Station for a card-free method, reads an order's state and checks signed notifications.
type XsollaGateway interface {
	Gateway
	Verify(raw []byte, authorization string) (XsollaNotice, error)
}

type XsollaKind string

const (
	XsollaUser          XsollaKind = "user_validation"
	XsollaPaid          XsollaKind = "order_paid"
	XsollaCanceled      XsollaKind = "order_canceled"
	XsollaRefunded      XsollaKind = "refund"
	XsollaPartialRefund XsollaKind = "partial_refund"
	XsollaIgnored       XsollaKind = "ignored"
)

// XsollaNotice is a notification whose signature, project and mode the gateway checked.
// An order notice names Shop's order and Xsolla's order; a refund notice names the transaction, and Shop's order
type XsollaNotice struct {
	Kind        XsollaKind
	LiveMode    bool
	Order       ID
	Session     checkouts.SessionID
	Quote       Quote
	PaidAt      time.Time
	Settlement  Settlement
	Transaction int64
	RefundID    string
	Refunded    Money
	Paid        Money
	Undated     bool
}

// Money is an amount as Xsolla states it, a decimal in its own currency.
type Money struct {
	Amount   string
	Currency string
}

// Settlement is what Xsolla says the buyer paid, what it keeps and what it will pay out.
type Settlement struct {
	Transaction       int64
	PaymentMethod     int
	PaymentMethodName string
	Payment           Money
	Payout            Money
	XsollaFee         Money
	MethodFee         Money
}

func (s Settlement) Recorded() bool { return s.Transaction > 0 }

var (
	ErrUnpaid    = errors.New("no recorded Xsolla payment for this transaction")
	ErrSignature = fmt.Errorf("%w: Xsolla signature", ErrInvalid)
	ErrUnsettled = errors.New("xsolla moved money that the shop refused")
)

// WithXsolla sets the card-free gateway and routes. Without a gateway every order pays by card.
func (s *Service) WithXsolla(gateway XsollaGateway, routes Routes) *Service {
	s.xsolla, s.routes = gateway, routes
	return s
}

// WithoutNewXsollaOrders keeps the gateway for earlier orders and offers cards only to new ones.
func (s *Service) WithoutNewXsollaOrders(gateway XsollaGateway) *Service {
	s.xsolla, s.routes = gateway, Routes{}
	return s
}

// ReceiveXsolla answers a signed notification. Settlement, refunds and their duplicates reuse the
// wallet's own paths, so a notice applied twice changes nothing.
func (s *Service) ReceiveXsolla(ctx context.Context, raw []byte, authorization string) (XsollaNotice, error) {
	if s.xsolla == nil {
		return XsollaNotice{}, ErrUnavailable
	}
	n, err := s.xsolla.Verify(raw, authorization)
	if err != nil {
		return n, unsettled(n, fmt.Errorf("verify Xsolla notice: %w", err))
	}
	if n.Kind != XsollaIgnored && n.LiveMode != s.live {
		return n, unsettled(n, ErrMismatch)
	}
	return n, unsettled(n, s.actOn(ctx, n))
}

func unsettled(n XsollaNotice, err error) error {
	if err == nil || errors.Is(err, ErrSignature) {
		return err
	}
	final := errors.Is(err, ErrInvalid) || errors.Is(err, ErrMismatch) || errors.Is(err, ErrUnknown)
	switch n.Kind {
	case XsollaPaid, XsollaCanceled, XsollaRefunded, XsollaPartialRefund:
		if final {
			return fmt.Errorf("%w: %w", ErrUnsettled, err)
		}
	case XsollaUser, XsollaIgnored:
	}
	return err
}

func (s *Service) actOn(ctx context.Context, n XsollaNotice) error {
	switch n.Kind {
	case XsollaUser:
		return s.payable(ctx, n)
	case XsollaPaid:
		order, err := s.xsollaOrder(ctx, n)
		if err != nil {
			return err
		}
		live := s.live
		return s.store.Apply(ctx, order, Result{ //nolint:wrapcheck // the handler maps the store's refusal.
			State: Paid, Intent: XsollaPayment(order.Session), PaidAt: n.PaidAt, VerifiedAt: s.clock.Now(), LiveMode: &live, Settlement: n.Settlement,
		})
	case XsollaCanceled:
		order, err := s.xsollaOrder(ctx, n)
		if err != nil {
			return err
		}
		return s.reverseXsolla(ctx, Reversal{Intent: XsollaPayment(order.Session), Cents: order.Quote.Cents})
	case XsollaRefunded, XsollaPartialRefund:
		return s.refundXsolla(ctx, n)
	case XsollaIgnored:
		return nil
	}
	return fmt.Errorf("%w: Xsolla notice kind %q", ErrInvalid, n.Kind)
}

func (s *Service) payable(ctx context.Context, n XsollaNotice) error {
	order, err := s.store.Order(ctx, n.Order)
	if err != nil || order.Method.Provider() != Xsolla || order.LiveMode != s.live || !order.outstanding() ||
		!s.clock.Now().Before(order.AbandonedAt()) {
		return ErrUnknown
	}
	return nil
}

func (s *Service) xsollaOrder(ctx context.Context, n XsollaNotice) (TopUp, error) {
	order, err := s.store.Order(ctx, n.Order)
	if err != nil {
		return TopUp{}, fmt.Errorf("read Xsolla order: %w", err)
	}
	if order.Method.Provider() != Xsolla || order.Session == "" || order.Session != n.Session || order.Quote != n.Quote {
		return TopUp{}, ErrMismatch
	}
	return order, nil
}

func (s *Service) refundXsolla(ctx context.Context, n XsollaNotice) error {
	order, paid, err := s.store.XsollaPayment(ctx, n.Transaction)
	if errors.Is(err, ErrUnpaid) && n.Order != "" {
		order, err = s.healedOrder(ctx, n.Order)
	}
	if err != nil {
		return fmt.Errorf("read Xsolla payment: %w", err)
	}
	r := Reversal{Intent: XsollaPayment(order.Session), Cents: order.Quote.Cents}
	if n.Kind == XsollaPartialRefund {
		cents, err := Share(n.Refunded, wholePayment(order, paid, n), order.Quote.Cents)
		if err != nil {
			return err
		}
		r = Reversal{Intent: r.Intent, Refunds: []Refund{{ID: n.RefundID, Cents: cents}}}
	}
	return s.reverseXsolla(ctx, r)
}

func wholePayment(order TopUp, paid Settlement, n XsollaNotice) Money {
	switch {
	case n.Refunded.Currency == "EUR":
		return Money{Amount: fmt.Sprintf("%d.%02d", order.Quote.Cents/100, order.Quote.Cents%100), Currency: "EUR"}
	case paid.Recorded():
		return paid.Payment
	case atLeast(n.Paid, n.Refunded):
		return n.Paid
	default:
		return Money{}
	}
}

func atLeast(a, b Money) bool {
	x, okA := minorUnits(a.Amount)
	y, okB := minorUnits(b.Amount)
	return okA && okB && a.Currency == b.Currency && x >= y
}

// healedOrder is a paid order whose payment notice never came: recovery credited it from Xsolla's order search,
// which states no transaction. The signed refund names the order, so its refund still finds it.
func (s *Service) healedOrder(ctx context.Context, id ID) (TopUp, error) {
	order, err := s.store.Order(ctx, id)
	if err != nil {
		return TopUp{}, fmt.Errorf("read Xsolla order: %w", err)
	}
	if order.Method.Provider() != Xsolla || order.LiveMode != s.live || order.Session == "" ||
		(order.State != Paid && order.State != Reversed) {
		return TopUp{}, ErrUnpaid
	}
	return order, nil
}

func (s *Service) reverseXsolla(ctx context.Context, r Reversal) error {
	r.Provider, r.At = Xsolla, s.clock.Now()
	if _, err := s.store.Reverse(ctx, r); err != nil {
		return fmt.Errorf("reverse Xsolla payment: %w", err)
	}
	return nil
}

// Share converts a partial refund to the same share of the euro price, rounded to the nearest cent.
// Xsolla states a refund in the catalog's euros or in what the buyer paid, which can include a sales tax.
func Share(part, whole Money, cents uint32) (uint32, error) {
	p, okPart := minorUnits(part.Amount)
	w, okWhole := minorUnits(whole.Amount)
	if !okPart || !okWhole || part.Currency != whole.Currency || p <= 0 || w <= 0 || p > w {
		return 0, ErrMismatch
	}
	return uint32((p*int64(cents) + w - 1) / w), nil
}

// minorUnits reads a decimal amount in ten-thousandths, enough for every currency Xsolla pays in.
func minorUnits(amount string) (int64, bool) {
	whole, fraction, _ := strings.Cut(amount, ".")
	if whole == "" || len(fraction) > 4 || strings.HasPrefix(whole, "-") {
		return 0, false
	}
	fraction += strings.Repeat("0", 4-len(fraction))
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w > 1<<40 {
		return 0, false
	}
	f, err := strconv.ParseInt(fraction, 10, 64)
	if err != nil {
		return 0, false
	}
	return w*10_000 + f, true
}

const (
	xsollaOrder       = "xs_order_"
	xsollaPayment     = "xs_payment_"
	xsollaTestOrder   = "xs_test_order_"
	xsollaTestPayment = "xs_test_payment_"
)

func XsollaSession(live bool, order int64) checkouts.SessionID {
	prefix := xsollaTestOrder
	if live {
		prefix = xsollaOrder
	}
	return checkouts.SessionID(prefix + strconv.FormatInt(order, 10))
}

func XsollaOrderNumber(session checkouts.SessionID, live bool) (int64, bool) {
	prefix := xsollaTestOrder
	if live {
		prefix = xsollaOrder
	}
	if !isXsollaID(session.String(), prefix) {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimPrefix(session.String(), prefix), 10, 64)
	return n, err == nil
}

func XsollaPayment(session checkouts.SessionID) payments.IntentID {
	if number, ok := strings.CutPrefix(session.String(), xsollaTestOrder); ok {
		return payments.IntentID(xsollaTestPayment + number)
	}
	return payments.IntentID(xsollaPayment + strings.TrimPrefix(session.String(), xsollaOrder))
}

func IsXsollaOrderID(value string) bool {
	return isXsollaID(value, xsollaOrder) || isXsollaID(value, xsollaTestOrder)
}

func IsXsollaPaymentID(value string) bool {
	return isXsollaID(value, xsollaPayment) || isXsollaID(value, xsollaTestPayment)
}

func isXsollaID(value, prefix string) bool {
	number := strings.TrimPrefix(value, prefix)
	if number == value || number == "" {
		return false
	}
	parsed, err := strconv.ParseUint(number, 10, 63)
	return err == nil && parsed > 0 && strconv.FormatUint(parsed, 10) == number
}
