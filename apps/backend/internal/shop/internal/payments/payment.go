package payments

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

var (
	ErrUnknownPayment = errors.New("no payment was kept under this id")
	ErrInvalidPayment = errors.New("not a payment of Stripe's")
	ErrInvalidState   = errors.New("a payment kept in no state it can be in")
	ErrRefused        = errors.New("the flags module refused the payment for good")
)

// PaymentID is the Stripe object that took the money: the Checkout Session of a week (cs_), the invoice of a month or
// a year, the first one and each renewal (in_).
type PaymentID string

// IntentID is the Stripe PaymentIntent of a payment (pi_): a refund and a dispute name it.
type IntentID string

var (
	paymentShape = regexp.MustCompile(`^(cs|in)_[A-Za-z0-9_]+$`)
	intentShape  = regexp.MustCompile(`^pi_[A-Za-z0-9_]+$`)
)

func ParsePaymentID(s string) (PaymentID, error) {
	if !paymentShape.MatchString(s) {
		return "", fmt.Errorf("%w: the payment %q", ErrInvalidPayment, s)
	}
	return PaymentID(s), nil
}

func (id PaymentID) String() string {
	return string(id)
}

func ParseIntentID(s string) (IntentID, error) {
	if !intentShape.MatchString(s) {
		return "", fmt.Errorf("%w: the intent %q", ErrInvalidPayment, s)
	}
	return IntentID(s), nil
}

func (id IntentID) String() string {
	return string(id)
}

type State string

const (
	Paid State = "paid"
	// The flags module refused its time: it bought nothing, and it is refunded.
	Refused State = "refused"
	// Refunded in full, or lost in a dispute: its time was taken back.
	TakenBack State = "taken_back"
)

// Payment is money Stripe took for an order, from its payment to a refund or a dispute lost.
type Payment struct {
	subscription renewals.SubscriptionID
	checkout     orders.CheckoutID
	id           PaymentID
	order        orders.Snapshot
	intent       IntentID
	amount       int64
	currency     string
	state        State
	paidAt       time.Time
	liveMode     *bool
	// When it took its state.
	decidedAt time.Time
	source    orders.Source
}

// Charged is what Stripe tells of a payment: its order, its intent, and how much it took.
type Charged struct {
	Subscription renewals.SubscriptionID
	Checkout     orders.CheckoutID
	ID           PaymentID
	Order        orders.Snapshot
	Intent       IntentID
	Amount       int64
	Currency     string
	// Signed event time anchors the existing grant contract, including for a delayed invoice event.
	At time.Time
	// When Stripe recorded the invoice payment, if available.
	InvoicePaidAt time.Time
	// Nil for a receipt without verified Stripe mode.
	LiveMode *bool
	// The source of the checkout this payment paid: a week's page, or a month's or a year's first invoice. None for a
	// renewal, which pays for no page opened, and for a page opened with none.
	Source orders.Source
}

// Taken is a payment as the shop told it was taken: the order it paid for, and when.
type Taken struct {
	ID    PaymentID
	Order orders.Snapshot
	At    time.Time
}

// Pay keeps a payment, and tells it was taken: the shop then asks the flags module for the time it bought.
func Pay(charged Charged) (Payment, *shopv1.PaymentTaken, error) {
	paidAt := charged.InvoicePaidAt
	if paidAt.IsZero() {
		paidAt = charged.At
	}
	payment, err := Snapshot{
		ID: charged.ID, Order: charged.Order, Intent: charged.Intent, Amount: charged.Amount, Currency: charged.Currency,
		State: Paid, PaidAt: paidAt, LiveMode: charged.LiveMode, DecidedAt: charged.At, Source: charged.Source, Checkout: charged.Checkout,
		Subscription: charged.Subscription,
	}.Restore()
	if err != nil {
		return Payment{}, nil, err
	}
	target := &flagsv1.TimeTarget{}
	if submission := charged.Order.Target.Submission(); submission != "" {
		target.Target = &flagsv1.TimeTarget_SubmissionId{SubmissionId: submission}
	} else {
		target.Target = &flagsv1.TimeTarget_Flag{Flag: charged.Order.Target.Flag()}
	}
	return payment, &shopv1.PaymentTaken{
		PaymentId: charged.ID.String(), AccountId: charged.Order.Buyer.String(), Target: target,
		Plan: planOf(charged.Order.Plan), OrderedAt: timestamppb.New(charged.Order.AgreedAt),
		PaidAt: timestamppb.New(charged.At),
	}, nil
}

func planOf(plan plans.Plan) shopv1.Plan {
	switch plan {
	case plans.Week:
		return shopv1.Plan_PLAN_WEEK
	case plans.Month:
		return shopv1.Plan_PLAN_MONTH
	case plans.Year:
		return shopv1.Plan_PLAN_YEAR
	}
	return shopv1.Plan_PLAN_UNSPECIFIED
}

// Refused is the payment once the flags module refused its time for good: it is refunded. Only a payment paid changes.
func (p Payment) Refused(at time.Time) (Payment, *shopv1.PaymentRefused, bool) {
	if p.state != Paid {
		return p, nil, false
	}
	p.state, p.decidedAt = Refused, at
	return p, &shopv1.PaymentRefused{PaymentId: p.id.String(), RefusedAt: timestamppb.New(at)}, true
}

// TakenBack is the payment once it was refunded in full or lost in a dispute, and the flags module asked to take its
// time back. A payment taken back already asks nothing more.
func (p Payment) TakenBack(at time.Time) (Payment, *shopv1.PaymentTakenBack, bool) {
	if p.state == TakenBack {
		return p, nil, false
	}
	p.state, p.decidedAt = TakenBack, at
	return p, &shopv1.PaymentTakenBack{PaymentId: p.id.String(), TakenBackAt: timestamppb.New(at)}, true
}

// Refundable is the intent to refund while the payment's money is still kept: paid, or refused and not refunded yet.
func (p Payment) Refundable() (IntentID, bool) {
	return p.intent, p.state == Paid || p.state == Refused
}

func (p Payment) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: p.id, Order: p.order, Intent: p.intent, Amount: p.amount, Currency: p.currency, State: p.state,
		PaidAt: p.paidAt, DecidedAt: p.decidedAt, Source: p.source, Checkout: p.checkout,
		Subscription: p.subscription, LiveMode: p.liveMode,
	}
}

type Snapshot struct {
	Subscription renewals.SubscriptionID
	Checkout     orders.CheckoutID
	ID           PaymentID
	Order        orders.Snapshot
	Intent       IntentID
	// In the currency's smallest unit, taxes included.
	Amount    int64
	Currency  string
	State     State
	PaidAt    time.Time
	DecidedAt time.Time
	LiveMode  *bool
	// The source of the checkout it paid: none for a renewal.
	Source orders.Source
}

func (s Snapshot) Restore() (Payment, error) {
	if _, err := ParsePaymentID(s.ID.String()); err != nil {
		return Payment{}, err
	}
	if _, err := ParseIntentID(s.Intent.String()); err != nil {
		return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
	}
	if _, err := plans.ParsePlan(string(s.Order.Plan)); err != nil {
		return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
	}
	if _, err := orders.ParseTarget(s.Order.Target.Submission(), s.Order.Target.Flag()); err != nil {
		return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
	}
	if _, err := orders.ParseSource(s.Source.String()); err != nil {
		return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
	}
	switch s.State {
	case Paid, Refused, TakenBack:
	default:
		return Payment{}, fmt.Errorf("%w: %s is %q", ErrInvalidState, s.ID, s.State)
	}
	return Payment{
		id: s.ID, order: s.Order, intent: s.Intent, amount: s.Amount, currency: s.Currency, state: s.State,
		paidAt: s.PaidAt, decidedAt: s.DecidedAt, source: s.Source, checkout: s.Checkout,
		subscription: s.Subscription, liveMode: s.LiveMode,
	}, nil
}
