package send_alerts_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	ForgetSubscriptions(ctx context.Context, ids ...push.SubscriptionID) error
	SaveSends(ctx context.Context, sends ...push.Send) error
}

// ErrGone when the push service no longer knows the browser.
type Pusher interface {
	Push(ctx context.Context, to push.Subscription, payload []byte) error
}

type IDs interface {
	NewSendID() (push.SendID, error)
}

// The pushes in flight at once: a flag's few hundred browsers go in a second or two.
const workers = 16

const timeout = 15 * time.Second

const writeTimeout = 5 * time.Second

func New(clock cptime.Clock, store Store, pusher Pusher, ids IDs) *UseCase {
	return &UseCase{clock: clock, store: store, pusher: pusher, ids: ids}
}

type UseCase struct {
	clock  cptime.Clock
	store  Store
	pusher Pusher
	ids    IDs
}

type outcome struct {
	sent push.Send
	ok   bool
	gone bool
}

// Each browser of the attacked flag is sent the attack once, with a send id of its own. A browser the push service
// forgot (404, 410) is forgotten; any other failure is not tried again: the attack is old news by then.
func (u *UseCase) Execute(ctx context.Context, ping pings.PingID, attack pings.Attack, to push.Subscriptions) error {
	pushing, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	now := u.clock.Now()
	outcomes := make([]outcome, len(to))
	var group errgroup.Group
	group.SetLimit(workers)
	for i, subscription := range to {
		id, err := u.ids.NewSendID()
		if err != nil {
			return fmt.Errorf("failed to get a send id: %w", err)
		}
		payload, err := push.Alert{Send: id, Attack: attack}.Payload()
		if err != nil {
			return err //nolint:wrapcheck // the alert named it.
		}
		group.Go(func() error {
			err := u.pusher.Push(pushing, subscription, payload)
			switch {
			case errors.Is(err, push.ErrGone):
				outcomes[i].gone = true
			case err == nil:
				sent, err := subscription.Sent(id, ping, now)
				if err != nil {
					return err //nolint:wrapcheck // the rule named it.
				}
				outcomes[i] = outcome{sent: sent, ok: true}
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return err //nolint:wrapcheck // the rule named it.
	}

	var (
		sent []push.Send
		gone []push.SubscriptionID
	)
	for i, outcome := range outcomes {
		switch {
		case outcome.ok:
			sent = append(sent, outcome.sent)
		case outcome.gone:
			gone = append(gone, to[i].TakeSnapshot().ID)
		}
	}
	// The pushes may have used up their time: what they did is kept all the same.
	ctx, cancelWrites := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancelWrites()
	var errs []error
	if err := u.store.SaveSends(ctx, sent...); err != nil {
		errs = append(errs, fmt.Errorf("failed to keep the sends: %w", err))
	}
	if err := u.store.ForgetSubscriptions(ctx, gone...); err != nil {
		errs = append(errs, fmt.Errorf("failed to forget the browsers the push service forgot: %w", err))
	}
	return errors.Join(errs...)
}
