package create_checkout_usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

var ErrChoosing = errors.New("already choosing how to pay for this flag")

// PendingSpends guards credits and cash even after a restart or a switch back from the wallet.
type PendingSpends interface {
	Pending(ctx context.Context, buyer orders.AccountID, same []orders.Target) (bool, error)
}

func (u *UseCase) CheckPendingWith(spends PendingSpends) {
	u.pending = spends
}

func (u *UseCase) checkPending(ctx context.Context, buyer orders.AccountID, same []orders.Target) error {
	if u.pending == nil {
		return nil
	}
	pending, err := u.pending.Pending(ctx, buyer, same)
	if err != nil {
		return fmt.Errorf("check outstanding spends: %w", err)
	}
	if pending {
		return ErrChoosing
	}
	return nil
}

type Credit struct {
	Account string
	Linked  bool
	Target  orders.Target
	ID      string
}

// UseCredit never opens or closes a payable page. Only the flags module spends the credit and adds the time.
func (u *UseCase) UseCredit(ctx context.Context, in Credit) error {
	buyer, err := orders.BuyerOf(in.Account, in.Linked)
	if err != nil {
		return err //nolint:wrapcheck // the order names it.
	}
	_, release, err := u.hold(ctx, buyer, in.Target, false)
	if err != nil {
		return err
	}
	defer release()
	if err := ctx.Err(); err != nil {
		return err //nolint:wrapcheck // the caller left before the spend.
	}
	// A disconnected tab must not free the choice while flags still spends the credit. Flags bounds its transaction
	// to five seconds. Give its answer a little longer on loopback, without retrying an ambiguous result.
	spend, cancel := context.WithTimeout(context.WithoutCancel(ctx), 7*time.Second)
	defer cancel()
	if err := u.payables.UseCredit(spend, buyer, in.Target, in.ID); err != nil {
		return fmt.Errorf("use the flag credit: %w", err)
	}
	return nil
}

// HoldForSpend reserves every name of the flag until the wallet records the debit. After that
// the wallet's durable pending check also protects a grant waiting for recovery.
func (u *UseCase) HoldForSpend(ctx context.Context, buyer orders.AccountID, target orders.Target) ([]orders.Target, func(), error) {
	return u.hold(ctx, buyer, target, true)
}

func (u *UseCase) hold(ctx context.Context, buyer orders.AccountID, target orders.Target, spend bool) ([]orders.Target, func(), error) {
	first, err := u.choices.begin(buyer, target, true)
	if err != nil {
		return nil, nil, err
	}
	held := []func(){first}
	release := func() {
		for _, done := range held {
			done()
		}
	}
	same, err := u.payables.Payable(ctx, buyer, target)
	if err != nil {
		release()
		return nil, nil, fmt.Errorf("check the payment's target: %w", err)
	}
	if !slices.Contains(same, target) {
		release()
		return nil, nil, orders.ErrInvalidTarget
	}
	for _, alias := range same {
		if alias == target {
			continue
		}
		done, err := u.choices.begin(buyer, alias, true)
		if err != nil {
			release()
			return nil, nil, err
		}
		held = append(held, done)
	}
	// The wallet checks its own pending spends under the buyer's lock with the debit.
	if !spend {
		if err := u.checkPending(ctx, buyer, same); err != nil {
			release()
			return nil, nil, err
		}
	}
	if err := u.checkPayment(ctx, buyer, same, spend); err != nil {
		release()
		return nil, nil, err
	}
	return same, release, nil
}

func (u *UseCase) checkPayment(ctx context.Context, buyer orders.AccountID, same []orders.Target, spend bool) error {
	// At most one retirement and a fresh check. Older orders may predate the one-page rule.
	for retired := false; ; retired = true {
		var old checkouts.Attempt
		err := u.stores.DB.InTx(ctx, func(ctx context.Context) error {
			var err error
			if spend {
				old, err = u.stores.Checkouts.Outstanding(ctx, buyer, same)
				if err == nil && old.Order.Checkout() == "" {
					return u.checkRenewals(ctx, same)
				}
			} else {
				old, err = u.stores.Checkouts.PendingPayment(ctx, buyer, same)
			}
			return err //nolint:wrapcheck // wrapped below.
		})
		if err != nil {
			return fmt.Errorf("check for an outstanding payment: %w", err)
		}
		id := old.Order.Checkout()
		if id == "" {
			return nil
		}
		if old.Processing || retired {
			return &InProgress{ID: id}
		}
		if old.Session != "" {
			page, err := u.pages.Inspect(ctx, old)
			if err != nil {
				return fmt.Errorf("verify checkout expiry: %w", err)
			}
			if !page.Expired {
				return &InProgress{ID: id}
			}
		}
		// An unpublished reservation never returned a URL. Retire compares the session, so a late Bind cannot win too.
		if err := u.stores.Checkouts.Retire(ctx, old, u.clock.Now()); err != nil {
			return fmt.Errorf("retire an unpaid checkout: %w", err)
		}
	}
}

// The one API process admits concurrent cash resumes, but a credit or wallet spend is exclusive. Register the requested
// target before asking flags for aliases. Both paths check those aliases before acting. No mutex is held over I/O.
type choices struct {
	mu     sync.Mutex
	active map[choice]int // positive counts cash requests; -1 is an exclusive choice.
}

type choice struct {
	buyer  orders.AccountID
	target orders.Target
}

func (c *choices) begin(buyer orders.AccountID, target orders.Target, exclusive bool) (func(), error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := choice{buyer, target}
	if n := c.active[key]; n < 0 || exclusive && n > 0 {
		return nil, ErrChoosing
	}
	if c.active == nil {
		c.active = make(map[choice]int)
	}
	if exclusive {
		c.active[key] = -1
	} else {
		c.active[key]++
	}
	return func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.active[key] > 1 {
			c.active[key]--
		} else {
			delete(c.active, key)
		}
	}, nil
}

func (c *choices) heldExclusively(buyer orders.AccountID, same []orders.Target) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, target := range same {
		if c.active[choice{buyer, target}] < 0 {
			return true
		}
	}
	return false
}
