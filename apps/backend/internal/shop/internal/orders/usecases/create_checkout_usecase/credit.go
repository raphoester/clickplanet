package create_checkout_usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/checkouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

var ErrChoosing = errors.New("already choosing how to pay for this flag")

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
	release, err := u.choices.begin(buyer, in.Target, true)
	if err != nil {
		return err
	}
	defer release()

	same, err := u.payables.Payable(ctx, buyer, in.Target)
	if err != nil {
		return fmt.Errorf("check the credit's target: %w", err)
	}
	// Keep a cash request from waiting on the flags transaction under another name and proceeding just after it.
	var aliases []func()
	defer func() {
		for _, releaseAlias := range aliases {
			releaseAlias()
		}
	}()
	for _, alias := range same {
		if alias == in.Target {
			continue
		}
		releaseAlias, err := u.choices.begin(buyer, alias, true)
		if err != nil {
			return err
		}
		aliases = append(aliases, releaseAlias)
	}
	if err := u.checkPayment(ctx, buyer, same); err != nil {
		return err
	}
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

func (u *UseCase) checkPayment(ctx context.Context, buyer orders.AccountID, same []orders.Target) error {
	// At most one retirement and a fresh check. Older orders may predate the one-page rule.
	for retired := false; ; retired = true {
		var old checkouts.Attempt
		err := u.stores.DB.InTx(ctx, func(ctx context.Context) error {
			var err error
			old, err = u.stores.Checkouts.PendingPayment(ctx, buyer, same)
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

// The one API process admits concurrent cash resumes, but never a credit alongside one. Register the requested
// target before asking flags for aliases. Both paths check those aliases before acting. No mutex is held over I/O.
type choices struct {
	mu     sync.Mutex
	active map[choice]int // positive counts cash requests; -1 is a credit.
}

type choice struct {
	buyer  orders.AccountID
	target orders.Target
}

func (c *choices) begin(buyer orders.AccountID, target orders.Target, credit bool) (func(), error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := choice{buyer, target}
	if n := c.active[key]; n < 0 || credit && n > 0 {
		return nil, ErrChoosing
	}
	if c.active == nil {
		c.active = make(map[choice]int)
	}
	if credit {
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

func (c *choices) crediting(buyer orders.AccountID, same []orders.Target) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, target := range same {
		if c.active[choice{buyer, target}] < 0 {
			return true
		}
	}
	return false
}
