package payments

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

var (
	ErrUnknownPayment = errors.New("no payment was kept under this id")
	ErrInvalidPayment = errors.New("not a payment of Stripe's")
	ErrInvalidState   = errors.New("a payment kept in no state it can be in")
)

// RenewalGrace is how long past the period Stripe billed the time of a plan that renews lasts at least (the owner,
// 2026-11-30). Stripe's period runs from the first payment, and Billing charges the next renewal's invoice about an hour
// after the period rolls over: without it, the flag would close between two payments of one plan. It is the shop's
// knowledge of Stripe's billing: the flags module only hears until when the flag stays open.
const RenewalGrace = 24 * time.Hour

// EarlyKept is how long a refund or a dispute lost heard before any payment of its intent is kept. Stripe keeps an
// event 30 days and sends none of them later, so a payment that was not told within them never comes. Most are the
// account's other sales, whose payments never come at all.
const EarlyKept = 30 * 24 * time.Hour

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

const grantPrefix = "stripe:"

// GrantID is the payment's name to the flags module, the key of each call about it: one per payment, so each renewal
// of one order is its own grant.
func (id PaymentID) GrantID() string {
	return grantPrefix + string(id)
}

// PaymentOfGrant is the payment a grant of the flags module names.
func PaymentOfGrant(grant string) (PaymentID, error) {
	id, ok := strings.CutPrefix(grant, grantPrefix)
	if !ok {
		return "", fmt.Errorf("%w: the grant %q", ErrInvalidPayment, grant)
	}
	return ParsePaymentID(id)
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
	// Refunded in full, or lost in a dispute: its money went back.
	TakenBack State = "taken_back"
	// It buys nothing, for good: the flags module refused its time. Its money goes back.
	Refused State = "refused"
)

// Payment is money Stripe took for an order, from its payment to a refusal, a refund or a dispute lost.
type Payment struct {
	id     PaymentID
	order  orders.Snapshot
	intent IntentID
	// The subscription an invoice was paid for; none for a week.
	subscription renewals.SubscriptionID
	amount       int64
	currency     string
	state        State
	paidAt       time.Time
	// When it took its state.
	decidedAt time.Time
}

// Charged is what Stripe tells of a payment: its order, its intent, and how much it took. An invoice's also names its
// subscription, and the end of the period it paid for.
type Charged struct {
	ID           PaymentID
	Order        orders.Snapshot
	Intent       IntentID
	Subscription renewals.SubscriptionID
	PeriodEndsAt time.Time
	Amount       int64
	Currency     string
	At           time.Time
}

// Pay keeps a payment, and tells it: its time lasts its plan's period, and an invoice's at least until the end of the
// period it paid for and RenewalGrace.
func Pay(charged Charged) (Payment, *shopv1.PaymentReceived, error) {
	payment, err := Snapshot{
		ID: charged.ID, Order: charged.Order, Intent: charged.Intent, Subscription: charged.Subscription,
		Amount: charged.Amount, Currency: charged.Currency, State: Paid, PaidAt: charged.At, DecidedAt: charged.At,
	}.Restore()
	if err != nil {
		return Payment{}, nil, err
	}
	received := Received{ID: charged.ID, Order: charged.Order, At: charged.At}
	if !charged.PeriodEndsAt.IsZero() {
		received.LastsUntil = charged.PeriodEndsAt.Add(RenewalGrace)
	}
	return payment, received.Fact(), nil
}

// TakenBack is the payment once it was refunded in full or lost in a dispute, refused or not, and the fact that tells
// it. One taken back already tells nothing more.
func (p Payment) TakenBack(at time.Time) (Payment, *shopv1.PaymentTakenBack, bool) {
	if p.state == TakenBack {
		return p, nil, false
	}
	p.state, p.decidedAt = TakenBack, at
	return p, &shopv1.PaymentTakenBack{PaymentId: p.id.String(), DecidedAt: timestamppb.New(at)}, true
}

// Refused is the payment once the flags module refused its time for good, and the fact that tells it, so its money
// goes back. One refused already tells nothing more, and one taken back already neither: its money went back, and
// taken back is the state it keeps.
func (p Payment) Refused(why string, at time.Time) (Payment, *shopv1.PaymentRefused, bool) {
	if p.state != Paid {
		return p, nil, false
	}
	p.state, p.decidedAt = Refused, at
	return p, &shopv1.PaymentRefused{PaymentId: p.id.String(), Why: why, RefusedAt: timestamppb.New(at)}, true
}

// Refundable is the intent to refund while the payment's money is still kept: paid, or refused until it is taken back.
func (p Payment) Refundable() (IntentID, bool) {
	return p.intent, p.state == Paid || p.state == Refused
}

// Subscription is the subscription an invoice was paid for, when it was one's.
func (p Payment) Subscription() (renewals.SubscriptionID, bool) {
	return p.subscription, p.subscription != ""
}

func (p Payment) TakeSnapshot() Snapshot {
	return Snapshot{
		ID: p.id, Order: p.order, Intent: p.intent, Subscription: p.subscription, Amount: p.amount,
		Currency: p.currency, State: p.state, PaidAt: p.paidAt, DecidedAt: p.decidedAt,
	}
}

type Snapshot struct {
	ID     PaymentID
	Order  orders.Snapshot
	Intent IntentID
	// None for a week.
	Subscription renewals.SubscriptionID
	// In the currency's smallest unit, taxes included.
	Amount    int64
	Currency  string
	State     State
	PaidAt    time.Time
	DecidedAt time.Time
}

func (s Snapshot) Restore() (Payment, error) {
	if _, err := ParsePaymentID(s.ID.String()); err != nil {
		return Payment{}, err
	}
	if _, err := ParseIntentID(s.Intent.String()); err != nil {
		return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
	}
	if s.Subscription != "" {
		if _, err := renewals.ParseSubscriptionID(s.Subscription.String()); err != nil {
			return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
		}
	}
	if _, err := plans.ParsePlan(string(s.Order.Plan)); err != nil {
		return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
	}
	if _, err := orders.ParseTarget(s.Order.Target.Submission(), s.Order.Target.Flag()); err != nil {
		return Payment{}, fmt.Errorf("the payment %s: %w", s.ID, err)
	}
	switch s.State {
	case Paid, TakenBack, Refused:
	default:
		return Payment{}, fmt.Errorf("%w: %s is %q", ErrInvalidState, s.ID, s.State)
	}
	return Payment{
		id: s.ID, order: s.Order, intent: s.Intent, subscription: s.Subscription, amount: s.Amount,
		currency: s.Currency, state: s.State, paidAt: s.PaidAt, decidedAt: s.DecidedAt,
	}, nil
}

// EarlyTakeBack is a refund in full or a dispute lost heard before any payment of its intent: the payment, if it is
// told later, is kept taken back and buys nothing. Most are the account's other sales, kept EarlyKept.
type EarlyTakeBack struct {
	Intent IntentID
	At     time.Time
}

// Refusal is the flags module's answer that a payment's time is refused for good, with why it said.
type Refusal struct {
	Why string
}

func (r Refusal) Error() string {
	return "the flags module refused the payment's time for good: " + r.Why
}
