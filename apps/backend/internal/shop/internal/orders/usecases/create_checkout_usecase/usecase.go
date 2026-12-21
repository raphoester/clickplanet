package create_checkout_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/plans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/renewals"
)

// Payables asks the flags module whether the account may buy time for the target now, and which targets buy time for
// the same flag.
type Payables interface {
	Payable(ctx context.Context, buyer orders.AccountID, target orders.Target) ([]orders.Target, error)
	UseCredit(ctx context.Context, buyer orders.AccountID, target orders.Target, credit string) error
}

// Pages are Stripe's Checkout Sessions.
type Pages interface {
	Checkout(ctx context.Context, order orders.Order, offer plans.Offer) (checkouts.Page, error)
	Inspect(ctx context.Context, attempt checkouts.Attempt) (checkouts.Live, error)
	CloseUnpaid(ctx context.Context, attempt checkouts.Attempt) (bool, error)
}

type Attempts interface {
	Removed(ctx context.Context, order orders.Snapshot) (bool, error)
	Owns(ctx context.Context, buyer orders.AccountID, target orders.Target, id orders.CheckoutID) (bool, error)
	Outstanding(ctx context.Context, buyer orders.AccountID, same []orders.Target) (checkouts.Attempt, error)
	PendingPayment(ctx context.Context, buyer orders.AccountID, same []orders.Target) (checkouts.Attempt, error)
	Reserve(ctx context.Context, attempt checkouts.Attempt) error
	Bind(ctx context.Context, id orders.CheckoutID, session checkouts.SessionID) error
	Retire(ctx context.Context, attempt checkouts.Attempt, at time.Time) error
}

type Renewals interface {
	OfTarget(ctx context.Context, target orders.Target) ([]renewals.Renewal, error)
}

// Stores is what a checkout reads and keeps: the renewals of the flag, and the pages opened.
type Stores struct {
	Renewals  Renewals
	Checkouts Attempts
	DB        cpatomic.Transactioner
}

type In struct {
	Account   string
	Linked    bool
	Plan      string
	Target    orders.Target
	StartsNow bool
	// Where the buyer came from, as the page tagged it: none for an empty one.
	Source   string
	Previous string
}

func New(clock cptime.Clock, catalog plans.Catalog, payables Payables, stores Stores, pages Pages) *UseCase {
	return &UseCase{clock: clock, catalog: catalog, payables: payables, stores: stores, pages: pages}
}

type UseCase struct {
	clock    cptime.Clock
	catalog  plans.Catalog
	payables Payables
	stores   Stores
	pages    Pages
	choices  choices
	pending  PendingSpends
}

var (
	ErrPrevious = errors.New("no such previous checkout")
	ErrNoPage   = errors.New("the checkout session has no page")
)

type InProgress struct{ ID orders.CheckoutID }

func (*InProgress) Error() string { return "check the previous checkout before paying again" }

type Result struct {
	URL string
	ID  orders.CheckoutID
}

// Execute reserves before calling Stripe. The transaction never waits for a network round trip.
func (u *UseCase) Execute(ctx context.Context, in In) (Result, error) {
	now := u.clock.Now().UTC().Truncate(time.Second)
	buyer, err := orders.BuyerOf(in.Account, in.Linked)
	if err != nil {
		return Result{}, err //nolint:wrapcheck // the order names it.
	}
	plan, err := plans.ParsePlan(in.Plan)
	if err != nil {
		return Result{}, err //nolint:wrapcheck // the parse names it.
	}
	offer, err := u.catalog.OfferAt(plan, now)
	if err != nil {
		return Result{}, err //nolint:wrapcheck // the catalog names it.
	}
	source, err := orders.ParseSource(in.Source)
	if err != nil {
		return Result{}, err //nolint:wrapcheck // the parse names it.
	}
	order, err := orders.Place(buyer, plan, in.Target, in.StartsNow, source, now)
	if err != nil {
		return Result{}, err //nolint:wrapcheck // the order names it.
	}
	release, err := u.choices.begin(buyer, in.Target, false)
	if err != nil {
		return Result{}, err
	}
	defer release()
	previous := orders.ParseCheckoutID(in.Previous)
	if in.Previous != "" {
		if previous == "" {
			return Result{}, ErrPrevious
		}
		own, err := u.stores.Checkouts.Owns(ctx, buyer, in.Target, previous)
		if err != nil {
			return Result{}, fmt.Errorf("read previous checkout: %w", err)
		}
		if !own {
			return Result{}, ErrPrevious
		}
	}
	candidate := checkouts.Reserved(order, offer)
	attempt, err := u.reserve(ctx, candidate, previous)
	if err != nil {
		return Result{}, err
	}
	if attempt.Order.Checkout() == order.Checkout() {
		return u.open(ctx, attempt, offer)
	}
	return u.resume(ctx, attempt, candidate, previous, offer)
}

func (u *UseCase) reserve(ctx context.Context, candidate checkouts.Attempt, previous orders.CheckoutID) (checkouts.Attempt, error) {
	order := candidate.Order.TakeSnapshot()
	same, err := u.payables.Payable(ctx, order.Buyer, order.Target)
	if err != nil {
		if previous != "" {
			return checkouts.Attempt{}, &InProgress{ID: previous}
		}
		return checkouts.Attempt{}, fmt.Errorf("the flags module refused the order: %w", err)
	}
	// A credit or a wallet spend might have opened this flag under its submission id.
	if u.choices.heldExclusively(order.Buyer, same) {
		return checkouts.Attempt{}, ErrChoosing
	}
	if err := u.checkPending(ctx, order.Buyer, same); err != nil {
		return checkouts.Attempt{}, err
	}
	var attempt checkouts.Attempt
	err = u.stores.DB.InTx(ctx, func(ctx context.Context) error {
		kept, err := u.stores.Checkouts.Outstanding(ctx, order.Buyer, same)
		if err != nil {
			return fmt.Errorf("read previous checkout: %w", err)
		}
		id := kept.Order.Checkout()
		if previous != "" && id != previous {
			return &InProgress{ID: previous}
		}
		if kept.Processing {
			return &InProgress{ID: id}
		}
		if err := u.checkRenewals(ctx, same); err != nil {
			if previous != "" && errors.Is(err, renewals.ErrRenewing) {
				return &InProgress{ID: previous}
			}
			return err
		}
		if id != "" {
			attempt = kept
			return nil
		}
		if err := u.stores.Checkouts.Reserve(ctx, candidate); err != nil {
			return fmt.Errorf("reserve checkout: %w", err)
		}
		attempt = candidate
		return nil
	})
	if err != nil {
		return checkouts.Attempt{}, fmt.Errorf("check outstanding orders: %w", err)
	}
	return attempt, nil
}

func (u *UseCase) checkRenewals(ctx context.Context, same []orders.Target) error {
	for _, target := range same {
		subs, err := u.stores.Renewals.OfTarget(ctx, target)
		if err != nil {
			return fmt.Errorf("read renewal: %w", err)
		}
		if err := renewals.NoneRenewing(subs); err != nil {
			return err //nolint:wrapcheck // the renewals name it.
		}
	}
	return nil
}

func (u *UseCase) open(ctx context.Context, a checkouts.Attempt, offer plans.Offer) (Result, error) {
	page, err := u.pages.Checkout(ctx, a.Order, offer)
	if err != nil {
		return Result{}, fmt.Errorf("failed to make the checkout: %w", err)
	}
	if page.URL == "" || page.Session == "" {
		return Result{}, ErrNoPage
	}
	id := a.Order.Checkout()
	if err := u.stores.Checkouts.Bind(ctx, id, page.Session); err != nil {
		return Result{}, fmt.Errorf("attach checkout: %w", err)
	}
	a.Session = page.Session
	return u.redirect(ctx, a, page.URL)
}

func (u *UseCase) redirect(ctx context.Context, a checkouts.Attempt, url string) (Result, error) {
	removed, err := u.stores.Checkouts.Removed(ctx, a.Order.TakeSnapshot())
	if err != nil {
		return Result{}, fmt.Errorf("check flag after checkout: %w", err)
	}
	if removed {
		if _, err := u.pages.CloseUnpaid(ctx, a); err != nil {
			return Result{}, fmt.Errorf("close late checkout: %w", err)
		}
		return Result{}, ErrNoPage
	}
	return Result{URL: url, ID: a.Order.Checkout()}, nil
}

// Never replay an unpublished reservation beyond the provider's idempotency window. No such URL has reached a buyer.
// Retire checks the session is still absent. A late successful response cannot then bind or redirect the buyer.
const recoveryWindow = 23 * time.Hour

func (u *UseCase) resume(ctx context.Context, old, next checkouts.Attempt, previous orders.CheckoutID, offer plans.Offer) (Result, error) {
	original, wanted := old.Order.TakeSnapshot(), next.Order.TakeSnapshot()
	id := old.Order.Checkout()
	if original.Target != wanted.Target {
		return Result{}, &InProgress{ID: id}
	}
	if old.Session == "" {
		if !u.clock.Now().Before(original.AgreedAt.Add(recoveryWindow)) {
			return u.replace(ctx, old, next, previous, offer)
		}
		// A timeout may have lost the response even though Stripe created the session. Replay its exact request.
		if _, err := u.open(ctx, old, old.Offer()); err != nil {
			// A rejected coupon or a cached failure must not block later purchases. No URL was returned before
			// Bind. Retire only if a concurrent response has not attached a payable session in the meantime.
			if retireErr := u.stores.Checkouts.Retire(ctx, old, u.clock.Now()); retireErr != nil {
				return Result{}, errors.Join(err, fmt.Errorf("retire an unpublished checkout: %w", retireErr))
			}
			return Result{}, err
		}
		// Recover the session id without exposing an unverified, possibly stale URL.
		var err error
		old, err = u.reserve(ctx, next, id)
		if err != nil {
			return Result{}, err
		}
		if old.Session == "" {
			return Result{}, &InProgress{ID: id}
		}
	}
	page, err := u.pages.Inspect(ctx, old)
	if err != nil {
		return Result{}, fmt.Errorf("check the existing page: %w", err)
	}
	if page.Expired {
		return u.replace(ctx, old, next, previous, offer)
	}
	if page.URL == "" {
		return Result{}, &InProgress{ID: id}
	}
	if original.Plan == wanted.Plan && old.Price == next.Price && old.Coupon == next.Coupon {
		return u.redirect(ctx, old, page.URL)
	}
	if previous != id {
		return Result{}, &InProgress{ID: id}
	}
	closed, err := u.pages.CloseUnpaid(ctx, old)
	if err != nil {
		return Result{}, fmt.Errorf("expire previous checkout: %w", err)
	}
	if !closed {
		return Result{}, &InProgress{ID: id}
	}
	return u.replace(ctx, old, next, previous, offer)
}

// One bounded replacement. A second tab may have reserved the next checkout while Stripe closed the first.
func (u *UseCase) replace(ctx context.Context, old, next checkouts.Attempt, previous orders.CheckoutID, offer plans.Offer) (Result, error) {
	if err := u.stores.Checkouts.Retire(ctx, old, u.clock.Now()); err != nil {
		return Result{}, fmt.Errorf("retire checkout: %w", err)
	}
	if previous != "" && old.Order.TakeSnapshot().Plan == next.Order.TakeSnapshot().Plan {
		return Result{}, &InProgress{ID: previous}
	}
	reserved, err := u.reserve(ctx, next, "")
	if err != nil {
		return Result{}, err
	}
	if reserved.Order.Checkout() != next.Order.Checkout() {
		return Result{}, &InProgress{ID: reserved.Order.Checkout()}
	}
	return u.open(ctx, reserved, offer)
}
