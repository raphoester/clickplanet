package stripe_gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const topUpKey = "shekel_order_id"

func (Off) OpenTopUp(context.Context, wallet.TopUp) (checkouts.Page, error) {
	return checkouts.Page{}, wallet.ErrUnavailable
}

func (Off) TopUpResult(context.Context, wallet.TopUp) (wallet.Result, error) {
	return wallet.Result{}, wallet.ErrUnavailable
}

// WithTestTopUps checks the key used by the SDK before any call. The same client
// may still be serving earlier Managed Payments checkouts.
func (g Gateway) WithTestTopUps(key string) Gateway {
	g.testTopUps = g.client != nil && g.client.V1CheckoutSessions != nil && g.client.V1Disputes != nil &&
		g.client.V1CheckoutSessions.Key == key && g.client.V1Disputes.Key == key &&
		(strings.HasPrefix(key, "sk_test_") || strings.HasPrefix(key, "rk_test_")) && len(key) > len("sk_test_")
	return g
}

func topUpMetadata(o wallet.TopUp) map[string]string {
	m := map[string]string{
		topUpKey: string(o.ID), "account_id": o.Buyer.String(),
		"shekels":              strconv.FormatUint(uint64(o.Quote.Quantity), 10),
		"eur_cents":            strconv.FormatUint(uint64(o.Quote.Cents), 10),
		"starts_now_agreed_at": o.AgreedAt.UTC().Format(time.RFC3339),
	}
	if o.Source != "" {
		m["source"] = o.Source.String()
	}
	if o.SKU != "" {
		m["shortfall_for"] = o.SKU
	}
	return m
}

// OpenTopUp uses the stored quote even on an idempotent retry. Each line is a
// single pack because its cost per Shekel need not be a whole cent.
func (g Gateway) OpenTopUp(ctx context.Context, o wallet.TopUp) (checkouts.Page, error) {
	if !g.testTopUps {
		return checkouts.Page{}, wallet.ErrUnavailable
	}
	if orders.ParseCheckoutID(string(o.ID)) == "" || o.Buyer == (orders.AccountID{}) || o.AgreedAt.IsZero() ||
		o.Quote.Quantity == 0 || o.Quote.Cents == 0 {
		return checkouts.Page{}, wallet.ErrMismatch
	}
	back := func(outcome string) string {
		u := g.returnURL.ResolveReference(&url.URL{Path: "/play"})
		u.RawQuery = "shekels=" + outcome + "&order=" + url.QueryEscape(string(o.ID))
		return u.String()
	}
	metadata := topUpMetadata(o)
	params := &stripe.CheckoutSessionCreateParams{
		// The account can default to Managed Payments for legacy purchases.
		ManagedPayments:           &stripe.CheckoutSessionCreateManagedPaymentsParams{Enabled: stripe.Bool(false)},
		Mode:                      stripe.String(string(stripe.CheckoutSessionModePayment)),
		AllowedPaymentMethodTypes: []*string{stripe.String(string(stripe.PaymentMethodTypeCard))},
		AdaptivePricing:           &stripe.CheckoutSessionCreateAdaptivePricingParams{Enabled: stripe.Bool(false)},
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{{
			Quantity: stripe.Int64(1),
			PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
				Currency: stripe.String(string(stripe.CurrencyEUR)), UnitAmount: stripe.Int64(int64(o.Quote.Cents)),
				ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{
					Name: stripe.String(fmt.Sprintf("%d ClickPlanet Shekels", o.Quote.Quantity)),
				},
			},
		}},
		ClientReferenceID: stripe.String(o.Buyer.String()), Metadata: metadata,
		PaymentIntentData: &stripe.CheckoutSessionCreatePaymentIntentDataParams{
			Metadata: metadata, CaptureMethod: stripe.String(string(stripe.PaymentIntentCaptureMethodAutomatic)),
		},
		SuccessURL: stripe.String(back(paidQuery)), CancelURL: stripe.String(back(cancelledQuery)),
		ExpiresAt: stripe.Int64(o.ExpiresAt().Unix()),
	}
	params.AddExpand("line_items")
	params.SetIdempotencyKey("shekels-" + string(o.ID))
	s, err := g.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return checkouts.Page{}, fmt.Errorf("open Stripe top-up: %w", err)
	}
	id, err := checkouts.ParseSessionID(s.ID)
	if err != nil || (o.Session != "" && o.Session != id) || !matchesTopUp(o, s) || s.Status != stripe.CheckoutSessionStatusOpen ||
		s.PaymentStatus != stripe.CheckoutSessionPaymentStatusUnpaid || s.PaymentIntent != nil || s.URL == "" {
		return checkouts.Page{}, wallet.ErrMismatch
	}
	return checkouts.Page{Session: id, URL: s.URL}, nil
}

// Stripe's Go structs use false and zero for omitted fields. Neither a missing
// mode nor missing refund or authorization data can prove a safe outcome.
func testTopUpEvidence(s *stripe.CheckoutSession) bool {
	var modes struct {
		stripeMode
		Items struct {
			HasMore *bool                        `json:"has_more"`
			Data    []struct{ Price stripeMode } `json:"data"`
		} `json:"line_items"`
		Intent *struct {
			stripeMode
			Received   *int64 `json:"amount_received"`
			Capturable *int64 `json:"amount_capturable"`
			Charge     *struct {
				stripeMode
				Refunded       *bool  `json:"refunded"`
				AmountRefunded *int64 `json:"amount_refunded"`
				Disputed       *bool  `json:"disputed"`
			} `json:"latest_charge"`
		} `json:"payment_intent"`
	}
	if s.LastResponse == nil || json.Unmarshal(s.LastResponse.RawJSON, &modes) != nil ||
		!modes.matches(false) || modes.Items.HasMore == nil || *modes.Items.HasMore ||
		len(modes.Items.Data) != 1 || !modes.Items.Data[0].Price.matches(false) {
		return false
	}
	if s.PaymentIntent == nil {
		return true
	}
	pi := modes.Intent
	if pi == nil || !pi.matches(false) || pi.Received == nil || pi.Capturable == nil {
		return false
	}
	ch := pi.Charge
	return s.PaymentIntent.LatestCharge == nil ||
		(ch != nil && ch.matches(false) && ch.AmountRefunded != nil && ch.Refunded != nil && ch.Disputed != nil)
}

func matchesTopUp(o wallet.TopUp, s *stripe.CheckoutSession) bool {
	if !testTopUpEvidence(s) || s.Mode != stripe.CheckoutSessionModePayment || s.Subscription != nil || s.Invoice != nil ||
		len(s.AllowedPaymentMethodTypes) != 1 || s.AllowedPaymentMethodTypes[0] != string(stripe.PaymentMethodTypeCard) ||
		(s.ManagedPayments != nil && s.ManagedPayments.Enabled) || (s.AdaptivePricing != nil && s.AdaptivePricing.Enabled) ||
		s.ClientReferenceID != o.Buyer.String() || !maps.Equal(s.Metadata, topUpMetadata(o)) ||
		s.AmountTotal != int64(o.Quote.Cents) || s.Currency != stripe.CurrencyEUR || s.LineItems == nil ||
		len(s.LineItems.Data) != 1 {
		return false
	}
	line := s.LineItems.Data[0]
	return line != nil && line.Quantity == 1 && line.AmountTotal == s.AmountTotal && line.Currency == s.Currency &&
		line.Price != nil && line.Price.ID != "" && line.Price.Type == stripe.PriceTypeOneTime && line.Price.Recurring == nil &&
		line.Price.UnitAmount == s.AmountTotal && line.Price.Currency == s.Currency
}

// TopUpResult is the only source of payment evidence, whether a signed event,
// a buyer's return or recovery after a missed webhook triggered the lookup.
func (g Gateway) TopUpResult(ctx context.Context, o wallet.TopUp) (wallet.Result, error) {
	if !g.testTopUps {
		return wallet.Result{}, wallet.ErrUnavailable
	}
	if _, err := checkouts.ParseSessionID(o.Session.String()); err != nil {
		return wallet.Result{}, wallet.ErrMismatch
	}
	params := &stripe.CheckoutSessionRetrieveParams{}
	params.AddExpand("line_items")
	params.AddExpand("payment_intent.latest_charge")
	s, err := g.client.V1CheckoutSessions.Retrieve(ctx, o.Session.String(), params)
	if err != nil {
		return wallet.Result{}, fmt.Errorf("retrieve Stripe top-up: %w", err)
	}
	if s.ID != o.Session.String() || !matchesTopUp(o, s) {
		return wallet.Result{}, wallet.ErrMismatch
	}
	pi := s.PaymentIntent
	var intent payments.IntentID
	if pi != nil {
		intent, err = payments.ParseIntentID(pi.ID)
		if err != nil || !maps.Equal(pi.Metadata, s.Metadata) || pi.Amount != s.AmountTotal || pi.Currency != s.Currency ||
			(pi.ManagedPayments != nil && pi.ManagedPayments.Enabled) || pi.AmountCapturable != 0 ||
			pi.CaptureMethod != stripe.PaymentIntentCaptureMethodAutomatic {
			return wallet.Result{}, wallet.ErrMismatch
		}
	}
	if o.Intent != "" && o.Intent != intent {
		return wallet.Result{}, wallet.ErrMismatch
	}
	if s.PaymentStatus == stripe.CheckoutSessionPaymentStatusUnpaid {
		return unpaidTopUp(s, intent)
	}
	if s.Status != stripe.CheckoutSessionStatusComplete || s.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid ||
		pi == nil || pi.Status != stripe.PaymentIntentStatusSucceeded || pi.AmountReceived != s.AmountTotal {
		return wallet.Result{}, wallet.ErrMismatch
	}
	return g.paidTopUp(ctx, pi, intent)
}

func unpaidTopUp(s *stripe.CheckoutSession, intent payments.IntentID) (wallet.Result, error) {
	if pi := s.PaymentIntent; pi != nil {
		ch := pi.LatestCharge
		if pi.AmountReceived != 0 || (ch != nil && (ch.Paid || ch.Captured || ch.AmountCaptured != 0 || ch.Status == stripe.ChargeStatusSucceeded)) {
			return wallet.Result{}, wallet.ErrMismatch
		}
		if pi.Status == stripe.PaymentIntentStatusProcessing {
			return wallet.Result{State: wallet.Processing, Intent: intent}, nil
		}
		if !noPaymentInFlight(pi) || (ch != nil && ch.Status != stripe.ChargeStatusFailed) {
			return wallet.Result{}, wallet.ErrMismatch
		}
	}
	switch s.Status {
	case stripe.CheckoutSessionStatusExpired:
		return wallet.Result{State: wallet.Expired, Intent: intent}, nil
	case stripe.CheckoutSessionStatusOpen:
		if s.URL != "" {
			return wallet.Result{State: wallet.Pending, URL: s.URL}, nil
		}
	case stripe.CheckoutSessionStatusComplete:
		if intent != "" {
			return wallet.Result{State: wallet.Failed, Intent: intent}, nil
		}
	}
	return wallet.Result{}, wallet.ErrMismatch
}

// Only automatically captured cards use the successful charge's creation time.
// Delayed methods would need their own settlement evidence. The cumulative
// refund covers a missed or out-of-order notice.
func (g Gateway) paidTopUp(ctx context.Context, pi *stripe.PaymentIntent, intent payments.IntentID) (wallet.Result, error) {
	ch := pi.LatestCharge
	if ch == nil || ch.ID == "" || ch.PaymentIntent == nil || ch.PaymentIntent.ID != pi.ID ||
		ch.PaymentMethodDetails == nil || ch.PaymentMethodDetails.Type != stripe.ChargePaymentMethodDetailsTypeCard ||
		ch.Status != stripe.ChargeStatusSucceeded || !ch.Paid || !ch.Captured || ch.Created <= 0 || ch.Created < pi.Created ||
		ch.Currency != pi.Currency || ch.Amount != pi.Amount || ch.AmountCaptured != pi.Amount ||
		ch.AmountRefunded < 0 || ch.AmountRefunded > ch.Amount || ch.Refunded != (ch.AmountRefunded == ch.Amount) {
		return wallet.Result{}, wallet.ErrMismatch
	}
	r := wallet.Result{
		State: wallet.Paid, Intent: intent, LiveMode: stripe.Bool(ch.Livemode),
		PaidAt: time.Unix(ch.Created, 0).UTC(), RefundedCents: uint32(ch.AmountRefunded),
	}
	if !ch.Disputed {
		return r, nil
	}
	// A dispute can have been won. Only a loss reverses a payment.
	list := g.client.V1Disputes.List(ctx, &stripe.DisputeListParams{Charge: stripe.String(ch.ID)})
	if err := list.Err(); err != nil {
		return wallet.Result{}, fmt.Errorf("retrieve Stripe top-up disputes: %w", err)
	}
	if list.Meta().HasMore || len(list.Data()) == 0 {
		return wallet.Result{}, wallet.ErrMismatch
	}
	for _, d := range list.Data() {
		var m stripeMode
		if d == nil || d.LastResponse == nil || json.Unmarshal(d.LastResponse.RawJSON, &m) != nil || !m.matches(false) ||
			d.ID == "" || d.Charge == nil || d.Charge.ID != ch.ID || d.PaymentIntent == nil || d.PaymentIntent.ID != pi.ID {
			return wallet.Result{}, wallet.ErrMismatch
		}
		switch d.Status {
		case stripe.DisputeStatusLost:
			r.Disputed = true
		case stripe.DisputeStatusWon, stripe.DisputeStatusPrevented, stripe.DisputeStatusWarningClosed,
			stripe.DisputeStatusNeedsResponse, stripe.DisputeStatusUnderReview,
			stripe.DisputeStatusAppealNeedsResponse, stripe.DisputeStatusAppealUnderReview,
			stripe.DisputeStatusWarningNeedsResponse, stripe.DisputeStatusWarningUnderReview:
			// A loss will be sent in charge.dispute.closed.
		default:
			return wallet.Result{}, wallet.ErrMismatch
		}
	}
	return r, nil
}
