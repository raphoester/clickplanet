// Package checkouts keeps each Stripe page the shop opened, so a flag rejected meanwhile closes its page before it is
// paid, and the source its buyer came from, which the funnel counts.
package checkouts

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
)

var ErrInvalidCheckout = errors.New("not a Checkout Session of Stripe's")

// SessionID is a Stripe Checkout Session (cs_): its page is open until paid, expired, or a day old.
type SessionID string

var sessionShape = regexp.MustCompile(`^cs_[A-Za-z0-9_]+$`)

func ParseSessionID(s string) (SessionID, error) {
	if !sessionShape.MatchString(s) {
		return "", fmt.Errorf("%w: %q", ErrInvalidCheckout, s)
	}
	return SessionID(s), nil
}

func (id SessionID) String() string {
	return string(id)
}

// Page is a Checkout Session as Stripe answers it: its id, and the page the buyer goes to.
type Page struct {
	Session SessionID
	URL     string
}

// Checkout is a page opened for a target, tagged with where its buyer came from.
type Checkout struct {
	id       orders.CheckoutID
	buyer    orders.AccountID
	plan     plans.Plan
	session  SessionID
	target   orders.Target
	source   orders.Source
	openedAt time.Time
}

func Opened(page Page, order orders.Order) Checkout {
	kept := order.TakeSnapshot()
	return Checkout{
		id: order.Checkout(), buyer: kept.Buyer, plan: kept.Plan, session: page.Session,
		target: kept.Target, source: order.Source(), openedAt: kept.AgreedAt,
	}
}

// Stripe closes a Checkout Session's page after a day.
const pageLife = 24 * time.Hour

// Expirable is the session to expire while its page may still be open.
func (c Checkout) Expirable(now time.Time) (SessionID, bool) {
	return c.session, now.Sub(c.openedAt) < pageLife
}

func (c Checkout) TakeSnapshot() Snapshot {
	return Snapshot{ID: c.id, Buyer: c.buyer, Plan: c.plan, Session: c.session, Target: c.target, Source: c.source, OpenedAt: c.openedAt}
}

type Snapshot struct {
	ID      orders.CheckoutID
	Buyer   orders.AccountID
	Plan    plans.Plan
	Session SessionID
	Target  orders.Target
	// None for a page the buyer opened with no source.
	Source   orders.Source
	OpenedAt time.Time
}

func (s Snapshot) Restore() (Checkout, error) {
	if _, err := ParseSessionID(s.Session.String()); err != nil {
		return Checkout{}, err
	}
	if _, err := orders.ParseSource(s.Source.String()); err != nil {
		return Checkout{}, fmt.Errorf("the checkout %s: %w", s.Session, err)
	}
	return Checkout{id: s.ID, buyer: s.Buyer, plan: s.Plan, session: s.Session, target: s.Target, source: s.Source, openedAt: s.OpenedAt}, nil
}

// Attempt precedes Stripe's answer. The original price and coupon must be replayed with the same checkout id.
type Attempt struct {
	Order   orders.Order
	Price   plans.PriceID
	Coupon  plans.CouponID
	Session SessionID
	// A payment is already recorded but delivery, a refund, or the subscription's state is outstanding.
	Processing bool
}

func Reserved(order orders.Order, offer plans.Offer) Attempt {
	a := Attempt{Order: order, Price: offer.Price.ID}
	if len(offer.Coupons) > 0 {
		a.Coupon = offer.Coupons[0]
	}
	return a
}

func (a Attempt) Offer() plans.Offer {
	offer := plans.Offer{Price: plans.Price{Plan: a.Order.TakeSnapshot().Plan, ID: a.Price}, Coupons: []plans.CouponID{}}
	if a.Coupon != "" {
		offer.Coupons = append(offer.Coupons, a.Coupon)
	}
	return offer
}

// Live is what Stripe just confirmed. A completed page, including a delayed payment, is neither open nor expired.
type Live struct {
	URL     string
	Expired bool
}
