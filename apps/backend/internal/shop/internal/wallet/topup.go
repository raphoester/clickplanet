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
	Buyer     orders.AccountID
	RequestID string
	Quote     Quote
	SKU       string // Only for the optional exact shortfall. No entitlement or automatic purchase.
	StartsNow bool
	Source    orders.Source
}

type TopUp struct {
	ID            ID
	Buyer         orders.AccountID
	RequestID     string
	Quote         Quote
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

func (o TopUp) outstanding() bool { return o.State == Pending || o.State == Processing }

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
func (o TopUp) Validate(offer Offer) error {
	price, err := Price(o.Quote.Quantity)
	if err != nil {
		return err
	}
	if o.SKU == "" && !slices.Contains(Packs(), price) {
		return ErrInvalid
	}
	if o.Quote != price || (o.SKU != "" && o.SKU != offer.SKU) {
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

type Result struct {
	State         State
	Intent        payments.IntentID
	PaidAt        time.Time
	LiveMode      *bool
	URL           string
	RefundedCents uint32
	Disputed      bool
}

type Notice struct {
	Order   ID
	Session checkouts.SessionID
}

type Reversal struct {
	Intent payments.IntentID
	Cents  uint32 // Cumulative amount refunded. Zero denotes a lost dispute.
	At     time.Time
}

func (s *Service) Create(ctx context.Context, in Checkout) (Page, error) {
	if err := validate(in.Buyer, in.RequestID, in.StartsNow); err != nil {
		return Page{}, err
	}
	if s.catalog.LiveMode || s.gateway == nil {
		return Page{}, ErrUnavailable
	}
	if _, err := orders.ParseSource(in.Source.String()); err != nil {
		return Page{}, ErrInvalid
	}
	// A missing SKU is a zero offer. Resolve the buyer's request key before
	// validating the current catalog so that a settled replay still works.
	offer := s.offer(in.SKU)
	order, err := s.store.Reserve(ctx, TopUp{
		ID: ID(uuid.NewString()), Buyer: in.Buyer, RequestID: in.RequestID, Quote: in.Quote, SKU: in.SKU,
		AgreedAt: s.clock.Now().UTC().Truncate(time.Second), Source: in.Source, State: Pending,
	}, offer)
	if err != nil {
		return Page{}, fmt.Errorf("reserve top-up: %w", err)
	}
	page, err, _ := s.opening.Do(string(order.ID), func() (any, error) { return s.resume(ctx, order) })
	if err != nil {
		return Page{}, fmt.Errorf("open top-up: %w", err)
	}
	answer := page.(Page)
	if answer.URL != "" && order.SKU != "" {
		// Funding, another purchase or a legacy grant could have landed
		// during provider I/O. Recheck under the buyer lock before redirect.
		offer = s.offer(order.SKU)
		latest, err := s.store.Reserve(ctx, order, offer)
		if err != nil {
			return Page{}, fmt.Errorf("recheck shortfall: %w", err)
		}
		if latest.State != Pending {
			return Page{Order: latest}, nil
		}
	}
	return answer, nil
}

func (s *Service) resume(ctx context.Context, order TopUp) (Page, error) {
	if !order.outstanding() {
		return Page{Order: order}, nil
	}
	if order.Session != "" {
		return s.check(ctx, order)
	}
	// A retry uses the same server key and fixed expiry, only while Stripe can
	// still open this exact session. No URL escapes before binding succeeds.
	if !s.clock.Now().Before(order.ExpiresAt().Add(-31 * time.Minute)) {
		return Page{}, ErrUnavailable
	}
	page, err := s.gateway.OpenTopUp(ctx, order)
	if err != nil {
		return Page{}, fmt.Errorf("create checkout: %w", err)
	}
	if _, err := checkouts.ParseSessionID(page.Session.String()); err != nil || page.URL == "" {
		return Page{}, ErrMismatch
	}
	order.Session = page.Session
	if err := s.store.Bind(ctx, order, s.clock.Now()); err != nil {
		return Page{}, fmt.Errorf("bind checkout: %w", err)
	}
	return Page{Order: order, URL: page.URL}, nil
}

func (s *Service) Order(ctx context.Context, buyer orders.AccountID, id ID) (TopUp, error) {
	if !validID(string(id)) {
		return TopUp{}, ErrInvalid
	}
	order, err := s.store.Order(ctx, id)
	if err != nil {
		return TopUp{}, fmt.Errorf("read top-up: %w", err)
	}
	if order.Buyer != buyer {
		return TopUp{}, ErrUnknown
	}
	if order.outstanding() && order.Session != "" && s.gateway != nil {
		page, err := s.check(ctx, order)
		return page.Order, err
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
	if order.Session == "" || order.Session != n.Session {
		return ErrMismatch
	}
	if !order.outstanding() && order.State != Paid {
		return nil
	}
	_, err = s.check(ctx, order)
	return err
}

func (s *Service) check(ctx context.Context, order TopUp) (Page, error) {
	if s.gateway == nil || s.catalog.LiveMode {
		return Page{}, ErrUnavailable
	}
	result, err := s.gateway.TopUpResult(ctx, order)
	if err != nil {
		return Page{}, fmt.Errorf("verify top-up: %w", err)
	}
	if result.State == Pending {
		return Page{Order: order, URL: result.URL}, nil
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

func (s *Service) Reverse(ctx context.Context, r Reversal) (bool, error) {
	if s.catalog.LiveMode {
		return false, ErrUnavailable
	}
	if _, err := payments.ParseIntentID(r.Intent.String()); err != nil || r.At.IsZero() {
		return false, ErrInvalid
	}
	matched, err := s.store.Reverse(ctx, r)
	if err != nil {
		return false, fmt.Errorf("reverse top-up: %w", err)
	}
	return matched, nil
}
