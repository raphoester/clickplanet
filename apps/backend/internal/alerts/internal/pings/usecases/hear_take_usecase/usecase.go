package hear_take_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/nations"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/pings"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/push"
	"github.com/raphoester/clickplanet.lol-backend/internal/alerts/internal/roles"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Store interface {
	AttackPingsOf(ctx context.Context, victim nations.Flag, since time.Time) (pings.History, error)
	SaveAttackPing(ctx context.Context, id pings.PingID, victim nations.Flag, at time.Time) error
}

type Herald interface {
	CallToDefend(ctx context.Context, attack pings.Attack) error
}

// The browsers subscribed to a flag's alerts: push.Nobody while push is off.
type Subscribers interface {
	SubscriptionsOfFlag(ctx context.Context, flag nations.Flag) (push.Subscriptions, error)
}

type Alerts interface {
	Execute(ctx context.Context, ping pings.PingID, attack pings.Attack, to push.Subscriptions) error
}

const timeout = 10 * time.Second

func New(
	watch *pings.Watch,
	clock cptime.Clock,
	store Store,
	ids pings.IDProvider,
	herald Herald,
	subscribers Subscribers,
	alerts Alerts,
	transactioner cpatomic.Transactioner,
) *UseCase {
	return &UseCase{
		watch: watch, clock: clock, store: store, ids: ids, herald: herald, subscribers: subscribers, alerts: alerts,
		transactioner: transactioner,
	}
}

type UseCase struct {
	watch         *pings.Watch
	clock         cptime.Clock
	store         Store
	ids           pings.IDProvider
	herald        Herald
	subscribers   Subscribers
	alerts        Alerts
	transactioner cpatomic.Transactioner
}

// The takes of a batch, heard in order: each victim is told once at most, for the first attack the batch made on it,
// as the quiet time would have it. A ping Discord refused is not tried again: the watch already counted the attack.
func (u *UseCase) Execute(ctx context.Context, takes ...pings.Take) error {
	var attacks []pings.Attack
	attacked := cpcolls.NewSet[nations.Flag]()
	for _, take := range takes {
		attack, heard := u.watch.Hear(take)
		if !heard || attacked.Contains(attack.Victim) {
			continue
		}
		attacked.Add(attack.Victim)
		attacks = append(attacks, attack)
	}

	for _, attack := range attacks {
		if err := u.callToDefend(ctx, attack); err != nil {
			return err
		}
	}
	return nil
}

var errNobody = errors.New("nobody to tell")

// One attack, one row in the history, on two channels: the flag's role in Discord, and its subscribed browsers. A flag
// with neither is told nothing and keeps no row. With browsers, a post Discord refused keeps the row and the alerts go
// out all the same: the refusal is the error, after.
func (u *UseCase) callToDefend(ctx context.Context, attack pings.Attack) error {
	now := u.clock.Now()
	if attack.Stale(now) {
		return nil
	}

	told, err := u.told(ctx, attack, now)
	if err != nil {
		return err
	}
	if !told.kept {
		return nil
	}
	var errs []error
	if told.posted != nil {
		errs = append(errs, told.posted)
	}
	if len(told.browsers) > 0 {
		if err := u.alerts.Execute(ctx, told.ping, attack, told.browsers); err != nil {
			errs = append(errs, fmt.Errorf("failed to alert the browsers of %s: %w", attack.Victim, err))
		}
	}
	return errors.Join(errs...)
}

type telling struct {
	kept     bool
	ping     pings.PingID
	browsers push.Subscriptions
	// Discord's refusal, when the browsers kept the row.
	posted error
}

func (u *UseCase) told(ctx context.Context, attack pings.Attack, now time.Time) (telling, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	history, err := u.store.AttackPingsOf(ctx, attack.Victim, now.Add(-pings.Day))
	if err != nil {
		return telling{}, fmt.Errorf("failed to read the pings of %s: %w", attack.Victim, err)
	}
	if !history.Allows(now) {
		return telling{}, nil
	}
	browsers, err := u.subscribers.SubscriptionsOfFlag(ctx, attack.Victim)
	if err != nil {
		return telling{}, fmt.Errorf("failed to read the browsers of %s: %w", attack.Victim, err)
	}
	ping, err := u.ids.NewPingID()
	if err != nil {
		return telling{}, fmt.Errorf("failed to get a ping id: %w", err)
	}

	told := telling{kept: true, ping: ping, browsers: browsers}
	err = u.transactioner.InTx(ctx, func(ctx context.Context) error {
		if err := u.store.SaveAttackPing(ctx, ping, attack.Victim, now); err != nil {
			return fmt.Errorf("failed to keep the ping: %w", err)
		}
		posted := u.herald.CallToDefend(ctx, attack)
		switch {
		case posted == nil:
			return nil
		case len(browsers) == 0 && errors.Is(posted, roles.ErrNoRole):
			return errNobody
		case len(browsers) == 0:
			return posted //nolint:wrapcheck // the herald named it.
		case !errors.Is(posted, roles.ErrNoRole):
			told.posted = posted
		}
		return nil
	})
	if errors.Is(err, errNobody) {
		return telling{}, nil
	}
	if err != nil {
		return telling{}, err //nolint:wrapcheck // each step named its own.
	}
	return told, nil
}
