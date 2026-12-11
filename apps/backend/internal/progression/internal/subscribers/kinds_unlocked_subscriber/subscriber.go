package kinds_unlocked_subscriber

import (
	"context"
	"errors"
	"fmt"
	"time"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/planetwords"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

var ErrNoTime = errors.New("the unlocks have no time")

type Bonuses interface {
	KeepUnlocks(ctx context.Context, account accounts.AccountID, kinds []levels.Kind, at time.Time) error
}

func New(bonuses Bonuses) Subscriber {
	return Subscriber{bonuses: bonuses}
}

type Subscriber struct {
	bonuses Bonuses
}

var _ cpredis.Handler[*progressionv1.KindsUnlocked] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *progressionv1.KindsUnlocked) error {
	account, err := accounts.AccountIDOf(event.GetAccountId())
	if err != nil {
		return fmt.Errorf("kinds unlocked: %w", err)
	}
	kinds, err := planetwords.KindsOf(event.GetKinds())
	if err != nil {
		return fmt.Errorf("the kinds %s unlocked: %w", account, err)
	}
	if err := event.GetDecidedAt().CheckValid(); err != nil {
		return fmt.Errorf("%w: %w", ErrNoTime, err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	err = s.bonuses.KeepUnlocks(ctx, account, kinds, event.GetDecidedAt().AsTime())
	if errors.Is(err, levels.ErrRefused) {
		return nil
	}
	return err //nolint:wrapcheck // the bonuses named it.
}
