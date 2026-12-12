package stripe_gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/notices"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

const cosmeticKey = "cosmetic_order_id"

func (Off) OpenCosmetic(context.Context, cosmetics.Order) (checkouts.Page, error) {
	return checkouts.Page{}, plans.ErrOff
}

func (Off) CosmeticResult(context.Context, cosmetics.Order) (cosmetics.Result, error) {
	return cosmetics.Result{}, plans.ErrOff
}

// WithCosmeticMode sets the expected environment independently of the order and Stripe's response.
func (g Gateway) WithCosmeticMode(live bool) Gateway {
	g.cosmeticLive = live
	return g
}

func (g Gateway) OpenCosmetic(ctx context.Context, o cosmetics.Order) (checkouts.Page, error) {
	if o.LiveMode != g.cosmeticLive {
		return checkouts.Page{}, cosmetics.ErrMismatch
	}
	metadata := map[string]string{
		cosmeticKey: string(o.ID), "account_id": o.Buyer.String(), "product_id": string(o.Offer.ProductID),
		"starts_now_agreed_at": o.AgreedAt.UTC().Format(time.RFC3339),
	}
	if o.Source != "" {
		metadata["source"] = o.Source.String()
	}
	back := func(outcome string) string {
		target := g.returnURL.ResolveReference(&url.URL{Path: "/play"})
		target.RawQuery = url.Values{"cosmeticOrder": {string(o.ID)}, "shop": {outcome}}.Encode()
		return target.String()
	}
	params := &stripe.CheckoutSessionCreateParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		ManagedPayments:   &stripe.CheckoutSessionCreateManagedPaymentsParams{Enabled: stripe.Bool(true)},
		LineItems:         []*stripe.CheckoutSessionCreateLineItemParams{{Price: stripe.String(o.Offer.PriceID.String()), Quantity: stripe.Int64(1)}},
		ClientReferenceID: stripe.String(o.Buyer.String()), Metadata: metadata,
		PaymentIntentData: &stripe.CheckoutSessionCreatePaymentIntentDataParams{Metadata: metadata},
		SuccessURL:        stripe.String(back(paidQuery)), CancelURL: stripe.String(back(cancelledQuery)),
		ExpiresAt: stripe.Int64(o.ExpiresAt().Unix()),
	}
	params.AddExpand("line_items")
	params.SetIdempotencyKey("cosmetic-" + string(o.ID))
	session, err := g.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return checkouts.Page{}, fmt.Errorf("open Stripe cosmetic checkout: %w", err)
	}
	id, err := checkouts.ParseSessionID(session.ID)
	if err != nil {
		return checkouts.Page{}, fmt.Errorf("read cosmetic session: %w", err)
	}
	if !matches(o, session) || session.Status != stripe.CheckoutSessionStatusOpen || session.URL == "" {
		return checkouts.Page{}, cosmetics.ErrMismatch
	}
	return checkouts.Page{Session: id, URL: session.URL}, nil
}

// stripe-go decodes both a missing boolean and false as false. Require an explicit
// environment on the session, expanded price and any expanded intent.
type stripeMode struct {
	LiveMode *bool `json:"livemode"`
}

func (m stripeMode) matches(live bool) bool {
	return m.LiveMode != nil && *m.LiveMode == live
}

func matches(o cosmetics.Order, s *stripe.CheckoutSession) bool {
	var modes struct {
		stripeMode
		Intent *stripeMode `json:"payment_intent"`
		Items  struct {
			Data []struct {
				Price stripeMode `json:"price"`
			} `json:"data"`
		} `json:"line_items"`
	}
	if s.LastResponse == nil || json.Unmarshal(s.LastResponse.RawJSON, &modes) != nil ||
		!modes.matches(o.LiveMode) || len(modes.Items.Data) != 1 || !modes.Items.Data[0].Price.matches(o.LiveMode) ||
		(s.PaymentIntent != nil && (modes.Intent == nil || !modes.Intent.matches(o.LiveMode))) {
		return false
	}
	if s.Livemode != o.LiveMode || s.Mode != stripe.CheckoutSessionModePayment || s.ManagedPayments == nil || !s.ManagedPayments.Enabled ||
		s.ClientReferenceID != o.Buyer.String() || s.Metadata[cosmeticKey] != string(o.ID) ||
		s.Metadata["account_id"] != o.Buyer.String() || s.Metadata["product_id"] != string(o.Offer.ProductID) ||
		s.AmountTotal != int64(o.Offer.Amount) || string(s.Currency) != o.Offer.Currency ||
		s.LineItems == nil || s.LineItems.HasMore || len(s.LineItems.Data) != 1 {
		return false
	}
	line := s.LineItems.Data[0]
	return line != nil && line.Quantity == 1 && line.Price != nil && line.Price.ID == o.Offer.PriceID.String() &&
		line.AmountTotal == s.AmountTotal && line.Currency == s.Currency
}

// Webhook payloads omit line items. The same authoritative retrieval verifies a
// delayed payment, a retry of the browser request and recovery after missed events.
func (g Gateway) CosmeticResult(ctx context.Context, o cosmetics.Order) (cosmetics.Result, error) {
	if o.LiveMode != g.cosmeticLive {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	params := &stripe.CheckoutSessionRetrieveParams{}
	params.AddExpand("line_items")
	params.AddExpand("payment_intent")
	s, err := g.client.V1CheckoutSessions.Retrieve(ctx, o.Session.String(), params)
	if err != nil {
		return cosmetics.Result{}, fmt.Errorf("retrieve Stripe cosmetic checkout: %w", err)
	}
	if s.ID != o.Session.String() || !matches(o, s) {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	pi := s.PaymentIntent
	if o.Intent != "" && (pi == nil || pi.ID != o.Intent.String()) {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	if pi == nil {
		return unpaidResult(s, "")
	}
	intent, err := payments.ParseIntentID(pi.ID)
	if err != nil {
		return cosmetics.Result{}, fmt.Errorf("read cosmetic intent: %w", err)
	}
	if pi.Livemode != o.LiveMode || pi.Amount != s.AmountTotal || pi.Currency != s.Currency {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	if s.Status == stripe.CheckoutSessionStatusComplete && s.PaymentStatus == stripe.CheckoutSessionPaymentStatusPaid &&
		pi.Status == stripe.PaymentIntentStatusSucceeded && pi.AmountReceived == s.AmountTotal {
		return g.paidCosmetic(ctx, s, intent)
	}
	return unpaidResult(s, intent)
}

func unpaidResult(s *stripe.CheckoutSession, intent payments.IntentID) (cosmetics.Result, error) {
	if s.PaymentStatus != stripe.CheckoutSessionPaymentStatusUnpaid {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	if pi := s.PaymentIntent; pi != nil {
		if pi.AmountReceived != 0 || pi.Status == stripe.PaymentIntentStatusSucceeded {
			return cosmetics.Result{}, cosmetics.ErrMismatch
		}
		// Expiring a Checkout page cannot cancel a delayed payment. Only an
		// independently failed or canceled intent can release its reservation.
		if pi.Status == stripe.PaymentIntentStatusProcessing {
			return cosmetics.Result{State: cosmetics.Processing, Intent: intent}, nil
		}
		if pi.Status != stripe.PaymentIntentStatusCanceled && pi.Status != stripe.PaymentIntentStatusRequiresPaymentMethod {
			return cosmetics.Result{}, cosmetics.ErrMismatch
		}
	}
	switch s.Status {
	case stripe.CheckoutSessionStatusExpired:
		return cosmetics.Result{State: cosmetics.Expired, Intent: intent}, nil
	case stripe.CheckoutSessionStatusOpen:
		if s.URL != "" {
			return cosmetics.Result{State: cosmetics.Pending, URL: s.URL}, nil
		}
	case stripe.CheckoutSessionStatusComplete:
		if intent != "" {
			return cosmetics.Result{State: cosmetics.Failed, Intent: intent}, nil
		}
	}
	return cosmetics.Result{}, cosmetics.ErrMismatch
}

// Managed Payments issues an invoice even for a one-off. Only the matching
// InvoicePayment's success time dates the charge, including after a missed webhook.
func (g Gateway) paidCosmetic(ctx context.Context, s *stripe.CheckoutSession, intent payments.IntentID) (cosmetics.Result, error) {
	list := g.client.V1InvoicePayments.List(ctx, &stripe.InvoicePaymentListParams{
		Payment: &stripe.InvoicePaymentListPaymentParams{
			Type: stripe.String(string(stripe.InvoicePaymentPaymentTypePaymentIntent)), PaymentIntent: stripe.String(intent.String()),
		},
		Status: stripe.String("paid"),
	})
	if err := list.Err(); err != nil {
		return cosmetics.Result{}, fmt.Errorf("retrieve Stripe cosmetic invoice payment: %w", err)
	}
	if list.Meta().HasMore || len(list.Data()) != 1 {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	p := list.Data()[0]
	if p == nil || p.Livemode != g.cosmeticLive || p.Status != "paid" || p.AmountPaid != s.AmountTotal || p.Currency != s.Currency ||
		p.Payment == nil || p.Payment.Type != stripe.InvoicePaymentPaymentTypePaymentIntent ||
		p.Payment.PaymentIntent == nil || p.Payment.PaymentIntent.ID != intent.String() ||
		p.Invoice == nil || p.Invoice.ID == "" || (s.Invoice != nil && p.Invoice.ID != s.Invoice.ID) ||
		p.StatusTransitions == nil || p.StatusTransitions.PaidAt <= 0 {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	// The SDK's boolean alone cannot distinguish a test receipt from a missing mode.
	var receipt stripeMode
	if p.LastResponse == nil || json.Unmarshal(p.LastResponse.RawJSON, &receipt) != nil || !receipt.matches(g.cosmeticLive) {
		return cosmetics.Result{}, cosmetics.ErrMismatch
	}
	return cosmetics.Result{
		State: cosmetics.Paid, Intent: intent, PaidAt: time.Unix(p.StatusTransitions.PaidAt, 0).UTC(), LiveMode: receipt.LiveMode,
	}, nil
}

func cosmeticNotice(n *notices.Notice, e stripe.Event) (bool, error) {
	switch e.Type {
	case stripe.EventTypeCheckoutSessionCompleted, stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded,
		stripe.EventTypeCheckoutSessionExpired, stripe.EventTypeCheckoutSessionAsyncPaymentFailed:
	default:
		return false, nil
	}
	var session struct {
		ID       string            `json:"id"`
		Metadata map[string]string `json:"metadata"`
	}
	if err := json.Unmarshal(e.Data.Raw, &session); err != nil {
		return false, fmt.Errorf("%w: %w", notices.ErrInvalidNote, err)
	}
	id := session.Metadata[cosmeticKey]
	if id == "" || session.Metadata["plan"] != "" {
		return false, nil
	}
	if err := uuid.Validate(id); err != nil {
		return false, fmt.Errorf("%w: %w", notices.ErrInvalidNote, err)
	}
	sessionID, err := checkouts.ParseSessionID(session.ID)
	if err != nil {
		return false, fmt.Errorf("%w: %w", notices.ErrInvalidNote, err)
	}
	n.Kind = notices.Cosmetic
	n.Cosmetic = cosmetics.Notice{Order: cosmetics.OrderID(id), Session: sessionID}
	return true, nil
}
