// Package wallet records Shekels. Only verified Checkout receipts fund the
// account. A spend is a separate, buyer-confirmed operation, including after a redirect.
package wallet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type (
	ID    string
	State string
)

const (
	Pending    State = "pending"
	Processing State = "processing"
	Paid       State = "paid"
	Expired    State = "expired"
	Failed     State = "failed"
	Reversed   State = "reversed"
	Delivered  State = "delivered"
	Refunded   State = "refunded"
)

var (
	ErrInvalid      = errors.New("invalid wallet request")
	ErrConsent      = errors.New("immediate delivery requires agreement")
	ErrUnknown      = errors.New("unknown wallet operation")
	ErrMismatch     = errors.New("wallet operation does not match the original terms")
	ErrUnavailable  = errors.New("wallet offer unavailable")
	ErrInsufficient = errors.New("insufficient Shekels")
)

type Activity struct {
	ID              ID
	RequestID       string
	SKU             string
	Delta           int64
	Cents           uint32
	RefundedCents   uint32
	RevokedShekels  uint32
	ReturnedShekels uint32
	State           State
	At              time.Time
}

type Store interface {
	RepairPurchased(context.Context, orders.AccountID, string) (bool, error)
	LastCredit(context.Context, orders.AccountID, time.Time, time.Time) (time.Time, error)
	Balance(context.Context, orders.AccountID) (int64, error)
	Activity(context.Context, orders.AccountID) ([]Activity, error)
	Reserve(context.Context, TopUp, Offer, Tariff) (TopUp, error)
	Bind(context.Context, TopUp, time.Time) error
	Order(context.Context, ID) (TopUp, error)
	Apply(context.Context, TopUp, Result) error
	Reverse(context.Context, Reversal) (bool, error)
	Receipt(context.Context, orders.AccountID, string) (Receipt, error)
	Debit(context.Context, Receipt, Offer, []orders.Target) (Receipt, error)
	Finish(context.Context, Delivery, State, time.Time) error
	Restore(context.Context, Delivery, time.Time) error
	Rejected(context.Context, string, time.Time) ([]Delivery, error)
	Due(context.Context, time.Time) ([]Work, error)
	XsollaPayment(context.Context, int64) (TopUp, Settlement, error)
}

type Service struct {
	live          bool
	taxCode       string
	localPayments bool
	pricing       Pricing
	clock         cptime.Clock
	catalog       cosmetics.Catalog
	store         Store
	gateway       Gateway
	xsolla        XsollaGateway
	routes        Routes
	delivery      Fulfillment
	opening       singleflight.Group
}

func New(clock cptime.Clock, catalog cosmetics.Catalog, store Store, gateway Gateway, delivery Fulfillment) *Service {
	return &Service{clock: clock, catalog: catalog, store: store, gateway: gateway, delivery: delivery}
}

// InMode and WithTaxCode configure the service before its first use. Neither
// the selected catalog nor the payment gateway can implicitly enable live sales.
func (s *Service) InMode(live bool) *Service {
	s.live = live
	return s
}

func (s *Service) LiveMode() bool { return s.live }

// WithPricing sets the sale and the charge rule before the service starts. Without it the list has no floor.
func (s *Service) WithPricing(p Pricing) *Service {
	s.pricing = p
	return s
}

func (s *Service) WithTaxCode(code string) *Service {
	s.taxCode = code
	return s
}

// WithLocalPayments sets the checkout options for new top-ups before the service starts.
func (s *Service) WithLocalPayments(enabled bool) *Service {
	s.localPayments = enabled
	return s
}

func validID(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id != uuid.Nil && s == id.String()
}

func validate(buyer orders.AccountID, requestID string, consent bool) error {
	if buyer == (orders.AccountID{}) || !validID(requestID) {
		return ErrInvalid
	}
	if !consent {
		return ErrConsent
	}
	return nil
}

func (s *Service) Balance(ctx context.Context, buyer orders.AccountID) (int64, error) {
	balance, err := s.store.Balance(ctx, buyer)
	if err != nil {
		return 0, fmt.Errorf("read wallet balance: %w", err)
	}
	return balance, nil
}

func (s *Service) Activity(ctx context.Context, buyer orders.AccountID) ([]Activity, error) {
	activity, err := s.store.Activity(ctx, buyer)
	if err != nil {
		return nil, fmt.Errorf("read wallet activity: %w", err)
	}
	return activity, nil
}
