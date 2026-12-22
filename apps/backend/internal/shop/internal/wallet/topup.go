package wallet

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

type Checkout struct {
	RepairDay string
	Method    Method
	Country   Country
	Buyer     orders.AccountID
	RequestID string
	Quote     Quote
	SKU       string // Only for the optional exact shortfall. No entitlement or automatic purchase.
	StartsNow bool
	Source    orders.Source
}

type TopUp struct {
	RepairDay     string
	ID            ID
	Method        Method
	Country       Country
	LiveMode      bool
	TaxCode       string
	LocalPayments bool // Chosen at reservation. Earlier orders used card only.
	Buyer         orders.AccountID
	RequestID     string
	Quote         Quote
	// A sale's order keeps the list price it was cut from and the cut. Both zero at the list price.
	ListCents     uint32
	PercentOff    uint32
	SKU           string
	AgreedAt      time.Time
	Source        orders.Source
	State         State
	Session       checkouts.SessionID
	Intent        payments.IntentID
	PaidAt        time.Time
	RefundedCents uint32
}

func (o TopUp) ExpiresAt() time.Time { return o.AgreedAt.Add(2 * time.Hour) }

// A voucher can be bought at a kiosk after the page opens, so a card-free order waits longer than a Stripe page.
func (o TopUp) AbandonedAt() time.Time { return o.AgreedAt.Add(26 * time.Hour) }

// Pay Station can still take a card-free order Shop closed for lack of news. That payment still credits it.
func (o TopUp) PayableLate(next State) bool {
	return o.State == Expired && o.Method.Provider() == Xsolla && next == Paid
}

func (o TopUp) outstanding() bool { return o.State == Pending || o.State == Processing }

func (o TopUp) needsCheck() bool { return o.outstanding() || o.State == Paid || o.State == Reversed }

// NetCredited uses the original pack amount for a cumulative refund. Rounding
// down only once means two partial refunds revoke the same units as one.
func (o TopUp) NetCredited() uint32 {
	if o.State != Paid || o.Quote.Cents == 0 || o.RefundedCents >= o.Quote.Cents {
		return 0
	}
	revoked := uint64(o.Quote.Quantity) * uint64(o.RefundedCents) / uint64(o.Quote.Cents)
	return o.Quote.Quantity - uint32(revoked)
}

// Validate is only for a new or still payable order. A historical receipt can
// outlive its SKU, and a repeated request must first match the persisted terms.
func (o TopUp) Validate(offer Offer, tariff Tariff) error {
	price, err := tariff.Price(o.Quote.Quantity)
	if err != nil {
		return err
	}
	if o.SKU == "" && !tariff.offers(price) {
		return ErrInvalid
	}
	listCents, percentOff := tariff.terms(o.Quote.Quantity)
	if o.Quote != price || o.ListCents != listCents || o.PercentOff != percentOff || (o.SKU != "" && o.SKU != offer.SKU) {
		return ErrUnavailable
	}
	if o.Method.Provider() == Xsolla && (o.SKU != "" || !o.Country.Known() || !slices.Contains(CardFreePacks(), o.Quote)) {
		return ErrUnavailable
	}
	return nil
}

type Page struct {
	Order TopUp
	URL   string
}

type Gateway interface {
	OpenTopUp(context.Context, TopUp) (checkouts.Page, error)
	TopUpResult(context.Context, TopUp) (Result, error)
}

type refundGateway interface {
	TopUpRefund(context.Context, string, payments.IntentID) ([]Refund, error)
}

// Refund identifies a verified succeeded refund or its terminal failure.
// Pending refunds provide no evidence in either direction.
type Refund struct {
	ID     string
	Cents  uint32
	Failed bool // Failed or canceled, including after an earlier success.
}

type Result struct {
	VerifiedAt    time.Time
	State         State
	Intent        payments.IntentID
	PaidAt        time.Time
	LiveMode      *bool
	URL           string
	RefundedCents uint32
	Refunds       []Refund
	Disputed      bool
	Settlement    Settlement
}

type Notice struct {
	Order   ID
	Session checkouts.SessionID
}

type Reversal struct {
	Provider Provider
	Intent   payments.IntentID
	Charge   string // A refund notice requests verification of this charge.
	Cents    uint32 // Legacy cumulative refund. Zero without a charge or refunds denotes a lost dispute.
	Refunds  []Refund
	At       time.Time
}

// PaymentMethods lists the ways to pay this exact quote in this country. Card always comes first.
func (s *Service) PaymentMethods(q Quote, country Country) []Method {
	methods := []Method{Card}
	if s.xsolla != nil {
		methods = append(methods, s.routes.Methods(q, country)...)
	}
	return methods
}

func (s *Service) Create(ctx context.Context, in Checkout) (Page, error) {
	if err := validate(in.Buyer, in.RequestID, in.StartsNow); err != nil {
		return Page{}, err
	}
	if s.catalog.LiveMode != s.live {
		return Page{}, ErrUnavailable
	}
	if (in.SKU == RepairSKU) != (in.RepairDay != "") {
		return Page{}, ErrInvalid
	}
	order := TopUp{
		RepairDay: in.RepairDay,
		ID:        ID(uuid.NewString()), Method: in.Method, Country: in.Country, Buyer: in.Buyer, RequestID: in.RequestID,
		Quote: in.Quote, SKU: in.SKU, LiveMode: s.live, AgreedAt: s.clock.Now().UTC().Truncate(time.Second),
		Source: in.Source, State: Pending,
	}
	switch in.Method.Provider() {
	case Stripe:
		if s.gateway == nil || (s.live && s.taxCode == "") {
			return Page{}, ErrUnavailable
		}
		order.TaxCode, order.LocalPayments = s.taxCode, s.localPayments
	case Xsolla:
		if in.SKU != "" || !slices.Contains(s.PaymentMethods(in.Quote, in.Country), in.Method) {
			return Page{}, ErrUnavailable
		}
	default:
		return Page{}, ErrInvalid
	}
	if _, err := orders.ParseSource(in.Source.String()); err != nil {
		return Page{}, ErrInvalid
	}
	tariff := s.Tariff()
	order.ListCents, order.PercentOff = tariff.terms(in.Quote.Quantity)
	offer, err := s.fundingOffer(ctx, order)
	if err != nil {
		return Page{}, err
	}
	order, err = s.store.Reserve(ctx, order, offer, tariff)
	if err != nil {
		return Page{}, fmt.Errorf("reserve top-up: %w", err)
	}
	page, err, _ := s.opening.Do(string(order.ID), func() (any, error) { return s.resume(ctx, order) })
	if err != nil {
		return Page{}, fmt.Errorf("open top-up: %w", err)
	}
	answer := page.(Page)
	if answer.URL != "" && order.SKU != "" {
		offer, err = s.fundingOffer(ctx, order)
		if err != nil {
			return Page{}, err
		}
		latest, err := s.store.Reserve(ctx, order, offer, tariff)
		if err != nil {
			return Page{}, fmt.Errorf("recheck shortfall: %w", err)
		}
		if latest.State != Pending {
			return Page{Order: latest}, nil
		}
	}
	return answer, nil
}

// An open checkout must still target the loss on its original reservation day.
// An empty offer lets Reserve replay a settled order without issuing a new URL.
func (s *Service) fundingOffer(ctx context.Context, order TopUp) (Offer, error) {
	if order.SKU == RepairSKU {
		if order.RepairDay != order.AgreedAt.UTC().Format(time.DateOnly) {
			return Offer{}, nil
		}
		repair, err := s.repairAt(ctx, order.Buyer, order.AgreedAt)
		if err != nil {
			return Offer{}, err
		}
		if repair.LostOn != order.RepairDay {
			return Offer{}, nil
		}
	}
	return s.offer(order.SKU), nil
}

func (s *Service) provider(order TopUp) (Gateway, error) {
	switch order.Method.Provider() {
	case Stripe:
		if s.gateway == nil {
			return nil, ErrUnavailable
		}
		return s.gateway, nil
	case Xsolla:
		if s.xsolla == nil {
			return nil, ErrUnavailable
		}
		return s.xsolla, nil
	default:
		return nil, ErrMismatch
	}
}

func (s *Service) resume(ctx context.Context, order TopUp) (Page, error) {
	if order.LiveMode != s.live || !order.Method.Known() {
		return Page{}, ErrMismatch
	}
	if !order.outstanding() {
		return Page{Order: order}, nil
	}
	if order.Session != "" {
		return s.check(ctx, order)
	}
	if !s.clock.Now().Before(order.ExpiresAt().Add(-31 * time.Minute)) {
		return Page{}, ErrUnavailable
	}
	gateway, err := s.provider(order)
	if err != nil {
		return Page{}, err
	}
	page, err := gateway.OpenTopUp(ctx, order)
	if err != nil {
		return Page{}, fmt.Errorf("create checkout: %w", err)
	}
	if !validSession(order.Method, page.Session) || page.URL == "" {
		return Page{}, ErrMismatch
	}
	order.Session = page.Session
	if err := s.store.Bind(ctx, order, s.clock.Now()); err != nil {
		return Page{}, fmt.Errorf("bind checkout: %w", err)
	}
	return Page{Order: order, URL: page.URL}, nil
}

func validSession(method Method, session checkouts.SessionID) bool {
	if method.Provider() == Xsolla {
		return IsXsollaOrderID(session.String())
	}
	_, err := checkouts.ParseSessionID(session.String())
	return err == nil
}

func (s *Service) Order(ctx context.Context, buyer orders.AccountID, id ID) (TopUp, error) {
	if !validID(string(id)) {
		return TopUp{}, ErrInvalid
	}
	order, err := s.store.Order(ctx, id)
	if err != nil {
		return TopUp{}, fmt.Errorf("read top-up: %w", err)
	}
	if order.Buyer != buyer || order.LiveMode != s.live {
		return TopUp{}, ErrUnknown
	}
	if order.outstanding() && order.Session != "" {
		if _, err := s.provider(order); err == nil {
			page, err := s.check(ctx, order)
			return page.Order, err
		}
	}
	return order, nil
}

func (s *Service) Confirm(ctx context.Context, n Notice) error {
	if !validID(string(n.Order)) {
		return ErrInvalid
	}
	order, err := s.store.Order(ctx, n.Order)
	if errors.Is(err, ErrUnknown) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read top-up notice: %w", err)
	}
	if order.Method.Provider() != Stripe || order.LiveMode != s.live || order.Session == "" || order.Session != n.Session {
		return ErrMismatch
	}
	if !order.needsCheck() {
		return nil
	}
	_, err = s.check(ctx, order)
	return err
}

func (s *Service) check(ctx context.Context, order TopUp) (Page, error) {
	if order.LiveMode != s.live {
		return Page{}, ErrMismatch
	}
	gateway, err := s.provider(order)
	if err != nil {
		return Page{}, err
	}
	if s.catalog.LiveMode != s.live {
		return Page{}, ErrUnavailable
	}
	result, err := gateway.TopUpResult(ctx, order)
	if errors.Is(err, ErrMismatch) && order.Method.Provider() == Xsolla && order.outstanding() {
		if err := s.store.Apply(ctx, order, Result{State: Expired}); err != nil {
			return Page{}, fmt.Errorf("close a refused Xsolla order: %w", err)
		}
		return Page{}, fmt.Errorf("verify top-up: %w: closed: %w", ErrUnsettled, err)
	}
	if err != nil {
		return Page{}, fmt.Errorf("verify top-up: %w", err)
	}
	if order.Method.Provider() == Xsolla {
		result = s.observed(order, result)
	}
	if result.State == Pending {
		return Page{Order: order, URL: result.URL}, nil
	}
	if result.State == Paid {
		result.VerifiedAt = s.clock.Now()
	}
	if err := s.store.Apply(ctx, order, result); err != nil {
		return Page{}, fmt.Errorf("settle top-up: %w", err)
	}
	updated, err := s.store.Order(ctx, order.ID)
	if err != nil {
		return Page{}, fmt.Errorf("read settled top-up: %w", err)
	}
	return Page{Order: updated}, nil
}

// Xsolla's order search carries no payment date: a payment it reports is dated when Shop first sees it.
// An order still unpaid long after its page opened is closed here, and a later paid notice still credits it.
func (s *Service) observed(order TopUp, result Result) Result {
	now := s.clock.Now().UTC().Truncate(time.Second)
	switch {
	case result.State == Paid && result.PaidAt.IsZero():
		result.PaidAt = now
		if !order.PaidAt.IsZero() {
			result.PaidAt = order.PaidAt
		}
	case result.State == Pending && order.outstanding() && !now.Before(order.AbandonedAt()):
		return Result{State: Expired}
	}
	return result
}

func (s *Service) Reverse(ctx context.Context, r Reversal) (bool, error) {
	if s.catalog.LiveMode != s.live {
		return false, ErrUnavailable
	}
	if _, err := payments.ParseIntentID(r.Intent.String()); err != nil || r.At.IsZero() {
		return false, ErrInvalid
	}
	r.Provider = Stripe
	if r.Charge != "" {
		// A charge can include a pending refund. Verify individual refunds
		// before taking locks, even if the first payment has yet to bind its
		// intent. Zero here must never become the lost-dispute sentinel.
		gateway, ok := s.gateway.(refundGateway)
		if !ok {
			return false, ErrUnavailable
		}
		refunds, err := gateway.TopUpRefund(ctx, r.Charge, r.Intent)
		if err != nil {
			return false, fmt.Errorf("verify top-up refund: %w", err)
		}
		if len(refunds) == 0 {
			return false, nil
		}
		r.Charge, r.Cents, r.Refunds = "", 0, refunds
	}
	matched, err := s.store.Reverse(ctx, r)
	if err != nil {
		return false, fmt.Errorf("reverse top-up: %w", err)
	}
	return matched, nil
}
