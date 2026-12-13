package stripe_gateway

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

var ErrNoIntent = errors.New("no paid intent of the invoice at Stripe")

// What the page reads in the address it comes back to.
const (
	paidQuery      = "paid"
	cancelledQuery = "cancelled"
)

// New talks to Stripe with the shop's key, and sends the buyer back to the game's page after Stripe's.
func New(client *stripe.Client, returnURL *url.URL) Gateway {
	return Gateway{client: client, returnURL: returnURL}
}

// Gateway is Stripe's API, in the shop's words. It decides nothing.
type Gateway struct {
	cosmeticLive bool
	topUpLive    *bool
	client       *stripe.Client
	returnURL    *url.URL
}

// Checkout makes a Stripe Checkout Session under Managed Payments, Stripe being the seller, and answers its page. The
// offer's coupons are taken off its first payment.
func (g Gateway) Checkout(ctx context.Context, order orders.Order, offer plans.Offer) (checkouts.Page, error) {
	kept := order.TakeSnapshot()
	metadata := order.Metadata()
	params := &stripe.CheckoutSessionCreateParams{
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{Price: stripe.String(offer.Price.ID.String()), Quantity: stripe.Int64(1)},
		},
		ManagedPayments:   &stripe.CheckoutSessionCreateManagedPaymentsParams{Enabled: stripe.Bool(true)},
		ClientReferenceID: stripe.String(kept.Buyer.String()),
		Metadata:          metadata,
		SuccessURL:        stripe.String(g.back(paidQuery, order.Checkout())),
		CancelURL:         stripe.String(g.back(cancelledQuery, order.Checkout())),
	}
	params.SetIdempotencyKey("flag-" + string(order.Checkout()))
	for _, coupon := range offer.Coupons {
		params.Discounts = append(params.Discounts, &stripe.CheckoutSessionCreateDiscountParams{
			Coupon: stripe.String(coupon.String()),
		})
	}
	if kept.Plan.Renews() {
		params.Mode = stripe.String(string(stripe.CheckoutSessionModeSubscription))
		params.SubscriptionData = &stripe.CheckoutSessionCreateSubscriptionDataParams{Metadata: metadata}
	} else {
		params.Mode = stripe.String(string(stripe.CheckoutSessionModePayment))
		params.PaymentIntentData = &stripe.CheckoutSessionCreatePaymentIntentDataParams{Metadata: metadata}
	}
	session, err := g.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return checkouts.Page{}, fmt.Errorf("failed to make a Stripe Checkout Session: %w", err)
	}
	id, err := checkouts.ParseSessionID(session.ID)
	if err != nil {
		return checkouts.Page{}, err //nolint:wrapcheck // the parse names it.
	}
	return checkouts.Page{Session: id, URL: session.URL}, nil
}

// Expire closes a Checkout Session's page before it is paid. Stripe refuses one no longer open, paid or expired
// already: nothing is left to close.
func (g Gateway) Expire(ctx context.Context, id checkouts.SessionID) error {
	_, err := g.client.V1CheckoutSessions.Expire(ctx, id.String(), &stripe.CheckoutSessionExpireParams{})
	var refused *stripe.Error
	if errors.As(err, &refused) && refused.Type == stripe.ErrorTypeInvalidRequest {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to expire the Checkout Session %s: %w", id, err)
	}
	return nil
}

func (g Gateway) back(outcome string, id orders.CheckoutID) string {
	back := *g.returnURL
	query := back.Query()
	query.Set("shop", outcome)
	query.Set("checkout", string(id))
	back.RawQuery = query.Encode()
	return back.String()
}

// StopAtPeriodEnd stops a subscription at the end of the period paid: the buyer keeps what it paid for.
func (g Gateway) StopAtPeriodEnd(ctx context.Context, id renewals.SubscriptionID) error {
	if _, err := g.client.V1Subscriptions.Update(ctx, id.String(), &stripe.SubscriptionUpdateParams{
		CancelAtPeriodEnd: stripe.Bool(true),
	}); err != nil {
		return fmt.Errorf("failed to stop the subscription %s at its period's end: %w", id, err)
	}
	return nil
}

// Refund gives a payment's money back in full, once: told again, Stripe answers the first refund.
func (g Gateway) Refund(ctx context.Context, intent payments.IntentID) error {
	params := &stripe.RefundCreateParams{PaymentIntent: stripe.String(intent.String())}
	params.SetIdempotencyKey("refund-" + intent.String())
	_, err := g.client.V1Refunds.Create(ctx, params)
	var refused *stripe.Error
	if errors.As(err, &refused) && refused.Code == stripe.ErrorCodeChargeAlreadyRefunded {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to refund %s: %w", intent, err)
	}
	return nil
}

// Cancel ends a subscription now: it charges no more. Stripe answers one cancelled already as missing.
func (g Gateway) Cancel(ctx context.Context, id renewals.SubscriptionID) error {
	_, err := g.client.V1Subscriptions.Cancel(ctx, id.String(), &stripe.SubscriptionCancelParams{})
	var refused *stripe.Error
	if errors.As(err, &refused) && refused.Code == stripe.ErrorCodeResourceMissing {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to cancel the subscription %s: %w", id, err)
	}
	return nil
}

// IntentOf is the PaymentIntent that paid an invoice: since API version 2025-03-31, an invoice no longer names it, and
// a refund names only the intent.
func (g Gateway) IntentOf(ctx context.Context, invoice payments.PaymentID) (payments.IntentID, error) {
	list := g.client.V1InvoicePayments.List(ctx, &stripe.InvoicePaymentListParams{
		Invoice: stripe.String(invoice.String()), Status: stripe.String("paid"),
	})
	for paid, err := range list.All(ctx) {
		if err != nil {
			return "", fmt.Errorf("failed to list the payments of the invoice %s: %w", invoice, err)
		}
		if paid.Payment != nil && paid.Payment.PaymentIntent != nil {
			return payments.ParseIntentID(paid.Payment.PaymentIntent.ID) //nolint:wrapcheck // the parse names it.
		}
	}
	return "", fmt.Errorf("%w: %s", ErrNoIntent, invoice)
}

// Inspect only reads the bound session. An unpaid page can still have a bank payment in flight.
func (g Gateway) Inspect(ctx context.Context, a checkouts.Attempt) (checkouts.Live, error) {
	params := &stripe.CheckoutSessionRetrieveParams{}
	params.AddExpand("payment_intent")
	session, err := g.client.V1CheckoutSessions.Retrieve(ctx, a.Session.String(), params)
	if err != nil {
		return checkouts.Live{}, fmt.Errorf("read the existing checkout: %w", err)
	}
	return livePage(a, session)
}

func livePage(a checkouts.Attempt, session *stripe.CheckoutSession) (checkouts.Live, error) {
	ordered := a.Order.TakeSnapshot()
	told, err := orders.FromMetadata(session.Metadata)
	if err != nil || session.ID != a.Session.String() || orders.CheckoutOf(session.Metadata) != a.Order.Checkout() ||
		(session.ClientReferenceID != "" && session.ClientReferenceID != ordered.Buyer.String()) ||
		told.Buyer != ordered.Buyer || told.Plan != ordered.Plan || told.Target != ordered.Target {
		return checkouts.Live{}, errors.New("the checkout session does not match the order")
	}
	if !unpaid(session) || !noPaymentInFlight(session.PaymentIntent) {
		return checkouts.Live{}, nil
	}
	switch session.Status {
	case stripe.CheckoutSessionStatusOpen:
		return checkouts.Live{URL: session.URL}, nil
	case stripe.CheckoutSessionStatusExpired:
		return checkouts.Live{Expired: true}, nil
	case stripe.CheckoutSessionStatusComplete:
	}
	return checkouts.Live{}, nil
}

// An expired page cannot have started a subscription. For a signed delayed failure, an expanded
// subscription or invoice must not contradict the session's unpaid balance.
func unpaid(s *stripe.CheckoutSession) bool {
	if s.PaymentStatus != stripe.CheckoutSessionPaymentStatusUnpaid {
		return false
	}
	if invoice := s.Invoice; invoice != nil && (invoice.AmountPaid != 0 || invoice.Status == stripe.InvoiceStatusPaid) {
		return false
	}
	if sub := s.Subscription; sub != nil {
		return s.Status == stripe.CheckoutSessionStatusComplete && (sub.Status == "" ||
			sub.Status == stripe.SubscriptionStatusCanceled || sub.Status == stripe.SubscriptionStatusIncompleteExpired ||
			sub.Status == stripe.SubscriptionStatusUnpaid)
	}
	return true
}

// Require a failed or canceled attempt with no money collected or authorized. An unexpanded
// intent in a retrieval proves neither.
func noPaymentInFlight(pi *stripe.PaymentIntent) bool {
	if pi == nil {
		return true
	}
	if _, err := payments.ParseIntentID(pi.ID); err != nil || pi.AmountReceived != 0 || pi.AmountCapturable != 0 {
		return false
	}
	return pi.Status == stripe.PaymentIntentStatusCanceled || pi.Status == stripe.PaymentIntentStatusRequiresPaymentMethod
}

// CloseUnpaid requires positive evidence. An invalid request might mean the buyer paid in another tab.
func (g Gateway) CloseUnpaid(ctx context.Context, a checkouts.Attempt) (bool, error) {
	params := &stripe.CheckoutSessionExpireParams{}
	params.AddExpand("payment_intent")
	session, err := g.client.V1CheckoutSessions.Expire(ctx, a.Session.String(), params)
	var refused *stripe.Error
	if errors.As(err, &refused) && refused.Type == stripe.ErrorTypeInvalidRequest {
		current, readErr := g.Inspect(ctx, a)
		return current.Expired, readErr
	}
	if err != nil {
		return false, fmt.Errorf("close the existing checkout: %w", err)
	}
	current, err := livePage(a, session)
	return current.Expired, err
}
