package stripe_gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v87"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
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

var taxCodeID = regexp.MustCompile(`^txcd_[0-9]{8}$`)

// ValidTaxCode checks the ID format. Stripe validates the code on session creation.
func ValidTaxCode(code string) bool { return taxCodeID.MatchString(code) }

// WithTopUps checks the Stripe clients independently of the order's mode.
// Historical sessions use the tax code reserved with the order, even while
// new sales are paused and no tax code is configured.
func (g Gateway) WithTopUps(key string, live bool) Gateway {
	g.topUpLive = nil
	mode := "test_"
	if live {
		mode = "live_"
	}
	if g.client != nil && g.client.V1CheckoutSessions != nil && g.client.V1Disputes != nil &&
		g.client.V1Charges != nil && g.client.V1Refunds != nil &&
		g.client.V1CheckoutSessions.Key == key && g.client.V1Disputes.Key == key &&
		g.client.V1Charges.Key == key && g.client.V1Refunds.Key == key &&
		(strings.HasPrefix(key, "sk_"+mode) || strings.HasPrefix(key, "rk_"+mode)) && len(key) > len("sk_")+len(mode) {
		g.topUpLive = &live
	}
	return g
}

func (g Gateway) checkTopUp(o wallet.TopUp) error {
	if g.topUpLive == nil {
		return wallet.ErrUnavailable
	}
	if *g.topUpLive != o.LiveMode || ((o.LiveMode || o.TaxCode != "") && !ValidTaxCode(o.TaxCode)) {
		return wallet.ErrMismatch
	}
	return nil
}

func topUpLines(o wallet.TopUp) string {
	if o.TaxCode != "" {
		return "line_items.data.price.product"
	}
	return "line_items"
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
	if o.PercentOff != 0 {
		m["list_eur_cents"] = strconv.FormatUint(uint64(o.ListCents), 10)
		m["sale_percent_off"] = strconv.FormatUint(uint64(o.PercentOff), 10)
	}
	return m
}

// The stored profile fixes both the method set and its request order for retries.
var topUpMethods = [...]string{
	string(stripe.PaymentMethodTypeCard),
	string(stripe.PaymentMethodTypeBLIK),
	string(stripe.PaymentMethodTypeBancontact),
	string(stripe.PaymentMethodTypeEPS),
	string(stripe.PaymentMethodTypeMbWay),
	string(stripe.PaymentMethodTypeSatispay),
}

func allowedTopUpMethods(local bool) []string {
	if local {
		return topUpMethods[:]
	}
	return topUpMethods[:1]
}

func matchesTopUpMethods(local bool, s *stripe.CheckoutSession) bool {
	allowed := allowedTopUpMethods(local)
	if len(s.AllowedPaymentMethodTypes) != len(allowed) {
		return false
	}
	for _, method := range allowed {
		if !slices.Contains(s.AllowedPaymentMethodTypes, method) {
			return false
		}
	}
	if local {
		return s.AdaptivePricing != nil && s.AdaptivePricing.Enabled
	}
	return s.AdaptivePricing == nil || !s.AdaptivePricing.Enabled
}

// OpenTopUp uses the stored quote even on an idempotent retry. Each line is a
// single pack because its cost per Shekel need not be a whole cent.
func (g Gateway) OpenTopUp(ctx context.Context, o wallet.TopUp) (checkouts.Page, error) {
	if err := g.checkTopUp(o); err != nil {
		return checkouts.Page{}, err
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
	var methods []*string
	for _, method := range allowedTopUpMethods(o.LocalPayments) {
		methods = append(methods, stripe.String(method))
	}
	params := &stripe.CheckoutSessionCreateParams{
		// The account can default to Managed Payments for legacy purchases.
		ManagedPayments:           &stripe.CheckoutSessionCreateManagedPaymentsParams{Enabled: stripe.Bool(false)},
		Mode:                      stripe.String(string(stripe.CheckoutSessionModePayment)),
		AllowedPaymentMethodTypes: methods,
		AdaptivePricing:           &stripe.CheckoutSessionCreateAdaptivePricingParams{Enabled: stripe.Bool(o.LocalPayments)},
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
	if o.TaxCode != "" {
		params.AutomaticTax = &stripe.CheckoutSessionCreateAutomaticTaxParams{Enabled: stripe.Bool(true)}
		price := params.LineItems[0].PriceData
		price.TaxBehavior = stripe.String(string(stripe.PriceTaxBehaviorInclusive))
		price.ProductData.TaxCode = stripe.String(o.TaxCode)
	}
	params.AddExpand(topUpLines(o))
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
func topUpEvidence(o wallet.TopUp, s *stripe.CheckoutSession) bool {
	var modes struct {
		stripeMode
		Items struct {
			HasMore *bool `json:"has_more"`
			Data    []struct {
				Price struct {
					stripeMode
					Product json.RawMessage `json:"product"`
				} `json:"price"`
			} `json:"data"`
		} `json:"line_items"`
		Intent *struct {
			stripeMode
			Received   *int64 `json:"amount_received"`
			Capturable *int64 `json:"amount_capturable"`
			Charge     *struct {
				stripeMode
				Refunded       *bool           `json:"refunded"`
				AmountRefunded *int64          `json:"amount_refunded"`
				Disputed       *bool           `json:"disputed"`
				Intent         json.RawMessage `json:"payment_intent"`
			} `json:"latest_charge"`
		} `json:"payment_intent"`
	}
	if s.LastResponse == nil || json.Unmarshal(s.LastResponse.RawJSON, &modes) != nil ||
		!modes.matches(o.LiveMode) || modes.Items.HasMore == nil || *modes.Items.HasMore ||
		len(modes.Items.Data) != 1 || !modes.Items.Data[0].Price.matches(o.LiveMode) {
		return false
	}
	if o.TaxCode != "" {
		var product stripeMode
		if json.Unmarshal(modes.Items.Data[0].Price.Product, &product) != nil || !product.matches(o.LiveMode) {
			return false
		}
	}
	if s.PaymentIntent == nil {
		return true
	}
	pi := modes.Intent
	if pi == nil || !pi.matches(o.LiveMode) || pi.Received == nil || pi.Capturable == nil {
		return false
	}
	ch := pi.Charge
	return s.PaymentIntent.LatestCharge == nil ||
		(ch != nil && ch.matches(o.LiveMode) && ch.AmountRefunded != nil && ch.Refunded != nil && ch.Disputed != nil &&
			matchingReference(ch.Intent, o.LiveMode))
}

func matchesTopUp(o wallet.TopUp, s *stripe.CheckoutSession) bool {
	if !topUpEvidence(o, s) || s.Mode != stripe.CheckoutSessionModePayment || s.Subscription != nil || s.Invoice != nil ||
		!matchesTopUpMethods(o.LocalPayments, s) || (s.ManagedPayments != nil && s.ManagedPayments.Enabled) ||
		s.ClientReferenceID != o.Buyer.String() || !maps.Equal(s.Metadata, topUpMetadata(o)) ||
		s.AmountTotal != int64(o.Quote.Cents) || s.Currency != stripe.CurrencyEUR || s.LineItems == nil ||
		len(s.LineItems.Data) != 1 {
		return false
	}
	line := s.LineItems.Data[0]
	return line != nil && line.Quantity == 1 && line.AmountTotal == s.AmountTotal && line.Currency == s.Currency &&
		line.Price != nil && line.Price.ID != "" && line.Price.Type == stripe.PriceTypeOneTime && line.Price.Recurring == nil &&
		line.Price.UnitAmount == s.AmountTotal && line.Price.Currency == s.Currency && matchesTax(o, s, line.Price)
}

func matchesTax(o wallet.TopUp, s *stripe.CheckoutSession, price *stripe.Price) bool {
	if o.TaxCode == "" {
		return s.AutomaticTax == nil || !s.AutomaticTax.Enabled
	}
	tax := s.AutomaticTax
	if tax == nil || !tax.Enabled || price.TaxBehavior != stripe.PriceTaxBehaviorInclusive ||
		price.Product == nil || price.Product.ID == "" || price.Product.TaxCode == nil || price.Product.TaxCode.ID != o.TaxCode {
		return false
	}
	// Checkout may still need the buyer's location before calculating tax.
	// Never publish a failed calculation or require a calculation to expire a page.
	if s.PaymentStatus == stripe.CheckoutSessionPaymentStatusUnpaid {
		if s.Status != stripe.CheckoutSessionStatusOpen || tax.Status == "" ||
			tax.Status == stripe.CheckoutSessionAutomaticTaxStatusRequiresLocationInputs {
			return true
		}
	}
	return tax.Status == stripe.CheckoutSessionAutomaticTaxStatusComplete
}

// TopUpResult is the only source of payment evidence, whether a signed event,
// a buyer's return or recovery after a missed webhook triggered the lookup.
func (g Gateway) TopUpResult(ctx context.Context, o wallet.TopUp) (wallet.Result, error) {
	if err := g.checkTopUp(o); err != nil {
		return wallet.Result{}, err
	}
	if _, err := checkouts.ParseSessionID(o.Session.String()); err != nil {
		return wallet.Result{}, wallet.ErrMismatch
	}
	params := &stripe.CheckoutSessionRetrieveParams{}
	params.AddExpand(topUpLines(o))
	// A refund notice can precede the first settlement. Even if its amount
	// has since cleared, the charge's refund history prompts a full lookup.
	if o.State == wallet.Paid || o.RefundedCents > 0 {
		params.AddExpand("payment_intent.latest_charge")
	} else {
		params.AddExpand("payment_intent.latest_charge.refunds")
	}
	if o.LocalPayments {
		params.AddExpand("payment_intent.latest_charge.balance_transaction")
	}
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
		return unpaidTopUp(o.LocalPayments, s, intent)
	}
	if s.Status != stripe.CheckoutSessionStatusComplete || s.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid ||
		pi == nil || pi.Status != stripe.PaymentIntentStatusSucceeded || pi.AmountReceived != s.AmountTotal {
		return wallet.Result{}, wallet.ErrMismatch
	}
	return g.paidTopUp(ctx, o, s, intent)
}

func unpaidTopUp(local bool, s *stripe.CheckoutSession, intent payments.IntentID) (wallet.Result, error) {
	if pi := s.PaymentIntent; pi != nil {
		ch := pi.LatestCharge
		if pi.AmountReceived != 0 || (ch != nil && (ch.Paid || ch.Captured || ch.AmountCaptured != 0 || ch.Status == stripe.ChargeStatusSucceeded)) {
			return wallet.Result{}, wallet.ErrMismatch
		}
		if pi.Status == stripe.PaymentIntentStatusProcessing {
			return wallet.Result{State: wallet.Processing, Intent: intent}, nil
		}
		if local && (pi.Status == stripe.PaymentIntentStatusRequiresAction || pi.Status == stripe.PaymentIntentStatusRequiresConfirmation) {
			if s.Status == stripe.CheckoutSessionStatusOpen && s.URL != "" {
				return wallet.Result{State: wallet.Pending, URL: s.URL}, nil
			}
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

func (g Gateway) paidTopUp(ctx context.Context, o wallet.TopUp, s *stripe.CheckoutSession, intent payments.IntentID) (wallet.Result, error) {
	pi := s.PaymentIntent
	ch := pi.LatestCharge
	// A local payment can be marked paid before the charge is available to expand.
	if o.LocalPayments && ch == nil {
		return wallet.Result{State: wallet.Processing, Intent: intent}, nil
	}
	if ch == nil || ch.ID == "" || ch.PaymentIntent == nil || ch.PaymentIntent.ID != pi.ID ||
		!authorizedTopUpMethod(o.LocalPayments, s, ch.PaymentMethodDetails) ||
		ch.Status != stripe.ChargeStatusSucceeded || !ch.Paid || !ch.Captured || ch.Created <= 0 || ch.Created < pi.Created ||
		ch.Currency != pi.Currency || ch.Amount != pi.Amount || ch.AmountCaptured != pi.Amount ||
		ch.AmountRefunded < 0 || ch.AmountRefunded > ch.Amount || ch.Refunded != (ch.AmountRefunded == ch.Amount) {
		return wallet.Result{}, wallet.ErrMismatch
	}
	paidAt := ch.Created
	if ch.PaymentMethodDetails.Type != stripe.ChargePaymentMethodDetailsTypeCard {
		// A redirect can start the charge before the buyer approves it. Date
		// the receipt from Stripe's balance entry for the successful payment.
		balance := ch.BalanceTransaction
		if balance == nil {
			return wallet.Result{State: wallet.Processing, Intent: intent}, nil
		}
		if balance.ID == "" || balance.Source == nil || balance.Source.ID != ch.ID ||
			balance.ReportingCategory != stripe.BalanceTransactionReportingCategoryCharge ||
			(balance.Type != stripe.BalanceTransactionTypePayment && balance.Type != stripe.BalanceTransactionTypeCharge) ||
			(balance.Status != stripe.BalanceTransactionStatusPending && balance.Status != stripe.BalanceTransactionStatusAvailable) ||
			balance.Created < ch.Created || balance.Amount <= 0 {
			return wallet.Result{}, wallet.ErrMismatch
		}
		paidAt = balance.Created
	}
	r := wallet.Result{
		State: wallet.Paid, Intent: intent, LiveMode: stripe.Bool(ch.Livemode),
		PaidAt: time.Unix(paidAt, 0).UTC(),
	}
	// A refund initially reported as successful can later fail and disappear
	// from amount_refunded. Its ID is still present in the refund history.
	if ch.AmountRefunded > 0 || o.RefundedCents > 0 || (ch.Refunds != nil && (ch.Refunds.HasMore || len(ch.Refunds.Data) > 0)) {
		refunds, err := g.confirmedRefunds(ctx, ch)
		if err != nil {
			return wallet.Result{}, err
		}
		r.Refunds = refunds
		for _, refund := range refunds {
			if !refund.Failed {
				r.RefundedCents += refund.Cents
			}
		}
	}
	if !ch.Disputed {
		return r, nil
	}
	// A dispute can have been won. Only a loss reverses a payment.
	list := g.client.V1Disputes.List(ctx, &stripe.DisputeListParams{Charge: stripe.String(ch.ID)})
	if err := list.Err(); err != nil {
		return wallet.Result{}, fmt.Errorf("retrieve Stripe top-up disputes: %w", err)
	}
	var page struct {
		HasMore *bool `json:"has_more"`
	}
	if list.LastResponse() == nil || json.Unmarshal(list.LastResponse().RawJSON, &page) != nil ||
		page.HasMore == nil || *page.HasMore || len(list.Data()) == 0 {
		return wallet.Result{}, wallet.ErrMismatch
	}
	for _, d := range list.Data() {
		if d == nil || d.LastResponse == nil || !matchingObject(d.LastResponse.RawJSON, ch.Livemode) ||
			d.ID == "" || d.Charge == nil || d.Charge.ID != ch.ID || d.PaymentIntent == nil || d.PaymentIntent.ID != pi.ID ||
			(d.Charge.PaymentIntent != nil && d.Charge.PaymentIntent.ID != pi.ID) {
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

func authorizedTopUpMethod(local bool, s *stripe.CheckoutSession, details *stripe.ChargePaymentMethodDetails) bool {
	if details == nil {
		return false
	}
	method := string(details.Type)
	return slices.Contains(s.AllowedPaymentMethodTypes, method) && (!local ||
		(slices.Contains(s.PaymentMethodTypes, method) && slices.Contains(s.PaymentIntent.PaymentMethodTypes, method)))
}

var chargeID = regexp.MustCompile(`^ch_[A-Za-z0-9_]+$`)

func topUpRefundMethod(ch *stripe.Charge, tagged bool) bool {
	// Legacy card refunds can still identify a wallet order by intent. Route a
	// refund of a local method here only when Stripe copied the top-up metadata.
	return ch.PaymentMethodDetails == nil || slices.Contains(allowedTopUpMethods(tagged), string(ch.PaymentMethodDetails.Type))
}

// TopUpRefund rechecks the charge named by a signed notice. The first notice
// can precede both the payment receipt and the completion of a pending refund.
func (g Gateway) TopUpRefund(ctx context.Context, id string, intent payments.IntentID) ([]wallet.Refund, error) {
	if g.topUpLive == nil {
		return nil, wallet.ErrUnavailable
	}
	if _, err := payments.ParseIntentID(intent.String()); err != nil || !chargeID.MatchString(id) {
		return nil, wallet.ErrMismatch
	}
	ch, err := g.client.V1Charges.Retrieve(ctx, id, &stripe.ChargeRetrieveParams{})
	if err != nil {
		return nil, fmt.Errorf("retrieve Stripe top-up charge: %w", err)
	}
	tagged, tagErr := topUpTag(ch.Metadata)
	var evidence struct {
		Refunded       *bool  `json:"refunded"`
		AmountRefunded *int64 `json:"amount_refunded"`
	}
	if ch.LastResponse == nil || !matchingObject(ch.LastResponse.RawJSON, *g.topUpLive) ||
		json.Unmarshal(ch.LastResponse.RawJSON, &evidence) != nil || evidence.Refunded == nil || evidence.AmountRefunded == nil ||
		ch.ID != id || ch.PaymentIntent == nil || ch.PaymentIntent.ID != intent.String() ||
		tagErr != nil || !topUpRefundMethod(ch, tagged) ||
		ch.Currency != stripe.CurrencyEUR || !ch.Paid || !ch.Captured || ch.Status != stripe.ChargeStatusSucceeded ||
		ch.Amount <= 0 || ch.Amount > math.MaxUint32 || ch.AmountCaptured != ch.Amount ||
		ch.AmountRefunded < 0 || ch.AmountRefunded > ch.Amount || ch.Refunded != (ch.AmountRefunded == ch.Amount) {
		return nil, wallet.ErrMismatch
	}
	return g.confirmedRefunds(ctx, ch)
}

// Stripe's charge total can include refunds that later fail or get canceled.
// Return successes and terminal failures by ID so the wallet can compensate
// for a late failure without undoing other refunds on the same payment.
func (g Gateway) confirmedRefunds(ctx context.Context, ch *stripe.Charge) ([]wallet.Refund, error) {
	seen := cpcolls.NewSet[string]()
	params := &stripe.RefundListParams{Charge: stripe.String(ch.ID), ListParams: stripe.ListParams{Limit: stripe.Int64(100)}}
	var outcomes []wallet.Refund
	var succeeded, listed int64
	for {
		list := g.client.V1Refunds.List(ctx, params)
		if err := list.Err(); err != nil {
			return nil, fmt.Errorf("retrieve Stripe top-up refunds: %w", err)
		}
		var page struct {
			HasMore *bool `json:"has_more"`
		}
		if list.LastResponse() == nil || json.Unmarshal(list.LastResponse().RawJSON, &page) != nil ||
			page.HasMore == nil || list.Data() == nil || (len(list.Data()) == 0 && (*page.HasMore || !seen.Empty())) {
			return nil, wallet.ErrMismatch
		}
		for _, refund := range list.Data() {
			if !refundForCharge(refund, ch) || seen.Contains(refund.ID) {
				return nil, wallet.ErrMismatch
			}
			seen.Add(refund.ID)
			listed += refund.Amount
			switch refund.Status {
			case stripe.RefundStatusSucceeded:
				if refund.FailureReason != "" || refund.FailureBalanceTransaction != nil {
					return nil, wallet.ErrMismatch
				}
				succeeded += refund.Amount
			case stripe.RefundStatusFailed, stripe.RefundStatusCanceled:
				// A failure supersedes an earlier success for this refund only.
			case stripe.RefundStatusPending, stripe.RefundStatusRequiresAction:
				continue
			default:
				return nil, wallet.ErrMismatch
			}
			outcomes = append(outcomes, wallet.Refund{
				ID: refund.ID, Cents: uint32(refund.Amount), Failed: refund.Status != stripe.RefundStatusSucceeded,
			})
		}
		if !*page.HasMore {
			break
		}
		params.StartingAfter = stripe.String(list.Data()[len(list.Data())-1].ID)
	}
	if listed < ch.AmountRefunded || succeeded > ch.AmountRefunded {
		return nil, wallet.ErrMismatch
	}
	return outcomes, nil
}

func refundForCharge(r *stripe.Refund, ch *stripe.Charge) bool {
	// Stripe refunds have no livemode. Use the same key as the verified charge
	// and check any expanded references as well as both foreign keys.
	var refs struct {
		stripeMode
		Charge json.RawMessage `json:"charge"`
		Intent json.RawMessage `json:"payment_intent"`
	}
	return r != nil && r.ID != "" && r.Amount > 0 && r.Amount <= ch.Amount && r.Currency == ch.Currency &&
		r.Charge != nil && r.Charge.ID == ch.ID && r.PaymentIntent != nil && r.PaymentIntent.ID == ch.PaymentIntent.ID &&
		(r.Charge.PaymentIntent == nil || r.Charge.PaymentIntent.ID == r.PaymentIntent.ID) &&
		r.LastResponse != nil && json.Unmarshal(r.LastResponse.RawJSON, &refs) == nil &&
		(refs.LiveMode == nil || refs.matches(ch.Livemode)) &&
		matchingReference(refs.Charge, ch.Livemode) && matchingReference(refs.Intent, ch.Livemode)
}
