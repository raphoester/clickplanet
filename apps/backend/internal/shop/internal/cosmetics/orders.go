package cosmetics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/payments"
)

var (
	ErrOwned    = errors.New("already own an item in this offer")
	ErrReserved = errors.New("another checkout reserves an item in this offer")
	ErrNotOwned = errors.New("no such item owned for this slot")
	ErrUnknown  = errors.New("unknown cosmetic order")
	ErrMismatch = errors.New("checkout does not match the cosmetic order")
	ErrConsent  = errors.New("immediate delivery requires agreement")
)

type (
	OrderID string
	State   string
)

const (
	Pending    State = "pending"
	Processing State = "processing"
	Paid       State = "paid"
	Expired    State = "expired"
	Failed     State = "failed"
	Reversed   State = "reversed"
)

type Order struct {
	LiveMode bool
	ID       OrderID
	Buyer    orders.AccountID
	Offer    Offer
	AgreedAt time.Time
	Source   orders.Source
	State    State
	Session  checkouts.SessionID
	Intent   payments.IntentID
	PaidAt   time.Time
}

// A reversal ends access immediately, but the original payment may still need verifying.
func (o Order) needsConfirmation() bool {
	return o.State == Pending || o.State == Processing || (o.State == Reversed && o.PaidAt.IsZero())
}

func (o Order) ExpiresAt() time.Time { return o.AgreedAt.Add(2 * time.Hour) }

// OpenUntil is the last safe time to create a Checkout Session with its original fixed expiry.
func (o Order) OpenUntil() time.Time { return o.ExpiresAt().Add(-31 * time.Minute) }

type Result struct {
	State    State
	Intent   payments.IntentID
	PaidAt   time.Time
	LiveMode *bool
	URL      string
}

type Gateway interface {
	OpenCosmetic(ctx context.Context, order Order) (checkouts.Page, error)
	CosmeticResult(ctx context.Context, order Order) (Result, error)
}

type Store interface {
	Reserve(ctx context.Context, proposed Order) (Order, error)
	Bind(ctx context.Context, id OrderID, session checkouts.SessionID, at time.Time) error
	Order(ctx context.Context, id OrderID) (Order, error)
	Apply(ctx context.Context, order Order, result Result) error
	Reverse(ctx context.Context, intent payments.IntentID, at time.Time) error
	Due(ctx context.Context, at time.Time) ([]OrderID, error)
}

type Sales struct {
	clock   cptime.Clock
	catalog Catalog
	store   Store
	gateway Gateway
	opening singleflight.Group
}

func New(clock cptime.Clock, catalog Catalog, store Store, gateway Gateway) *Sales {
	return &Sales{clock: clock, catalog: catalog, store: store, gateway: gateway}
}

type Checkout struct {
	LiveMode  bool
	Amount    uint32
	Currency  string
	Buyer     orders.AccountID
	Product   ProductID
	StartsNow bool
	Source    orders.Source
}

type Page struct {
	Order OrderID
	URL   string
}

func (s *Sales) Create(ctx context.Context, in Checkout) (Page, error) {
	if !in.StartsNow {
		return Page{}, ErrConsent
	}
	if in.LiveMode != s.catalog.LiveMode {
		return Page{}, ErrUnavailable
	}
	now := s.clock.Now().UTC()
	for _, offer := range s.catalog.Offers(now) {
		if offer.ProductID != in.Product || offer.WalletOnly {
			continue
		}
		// A stale client must never turn a sandbox offer or a different price into a live checkout.
		if s.catalog.LiveMode && (in.Amount != offer.Amount || in.Currency != offer.Currency) {
			return Page{}, ErrUnavailable
		}
		order, err := s.store.Reserve(ctx, Order{
			LiveMode: s.catalog.LiveMode,
			ID:       OrderID(uuid.NewString()), Buyer: in.Buyer, Offer: offer, AgreedAt: now.Truncate(time.Second),
			Source: in.Source, State: Pending,
		})
		if err != nil {
			return Page{}, fmt.Errorf("reserve cosmetics: %w", err)
		}
		page, err, _ := s.opening.Do(string(order.ID), func() (any, error) {
			return s.resume(ctx, order)
		})
		if err != nil {
			return Page{}, fmt.Errorf("open cosmetic checkout: %w", err)
		}
		return page.(Page), nil
	}
	return Page{}, ErrUnavailable
}

func (s *Sales) resume(ctx context.Context, order Order) (Page, error) {
	if order.LiveMode != s.catalog.LiveMode {
		return Page{}, ErrMismatch
	}
	page := Page{Order: order.ID}
	if order.State == Processing {
		return page, nil
	}
	if order.Session != "" {
		result, err := s.check(ctx, order)
		page.URL = result.URL
		return page, err
	}
	// No URL leaves the shop before the binding commits. Retry the identical Stripe
	// request only while its fixed expiry still allows Checkout to create a page.
	if !s.clock.Now().Before(order.OpenUntil()) {
		// A timeout may have created a page. Keep the reservation through its fixed expiry, without
		// returning an empty URL that would suggest that payment is being confirmed.
		return Page{}, ErrReserved
	}
	opened, err := s.gateway.OpenCosmetic(ctx, order)
	if err != nil {
		return Page{}, fmt.Errorf("create session: %w", err)
	}
	now := s.clock.Now()
	if !now.Before(order.ExpiresAt()) {
		return Page{}, ErrReserved
	}
	if err := s.store.Bind(ctx, order.ID, opened.Session, now); err != nil {
		return Page{}, fmt.Errorf("bind session: %w", err)
	}
	page.URL = opened.URL
	return page, nil
}

type Notice struct {
	Order   OrderID
	Session checkouts.SessionID
}

func (s *Sales) Confirm(ctx context.Context, n Notice) error {
	order, err := s.store.Order(ctx, n.Order)
	if errors.Is(err, ErrUnknown) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read cosmetic order: %w", err)
	}
	if !order.needsConfirmation() {
		return nil
	}
	if order.Session == "" || order.Session != n.Session {
		return ErrMismatch
	}
	_, err = s.check(ctx, order)
	return err
}

func (s *Sales) check(ctx context.Context, order Order) (Result, error) {
	if order.LiveMode != s.catalog.LiveMode {
		return Result{}, ErrMismatch
	}
	result, err := s.gateway.CosmeticResult(ctx, order)
	if err != nil {
		return Result{}, fmt.Errorf("inspect cosmetic checkout: %w", err)
	}
	if result.State != Pending {
		if err := s.store.Apply(ctx, order, result); err != nil {
			return Result{}, fmt.Errorf("settle cosmetic order: %w", err)
		}
	}
	return result, nil
}

func (s *Sales) AcceptsMode(live *bool) bool {
	return live != nil && *live == s.catalog.LiveMode
}

func (s *Sales) Reverse(ctx context.Context, intent payments.IntentID, at time.Time) error {
	if err := s.store.Reverse(ctx, intent, at); err != nil {
		return fmt.Errorf("reverse cosmetics: %w", err)
	}
	return nil
}
