package level_raised_subscriber

import (
	"context"
	"errors"
	"fmt"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/planetwords"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/subscribers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Bonuses interface {
	PayLevelUp(ctx context.Context, account accounts.AccountID, level levels.Level, unlocked []levels.Kind) error
}

func New(bonuses Bonuses) Subscriber {
	return Subscriber{bonuses: bonuses}
}

type Subscriber struct {
	bonuses Bonuses
}

var _ cpredis.Handler[*progressionv1.LevelRaised] = Subscriber{}

func (s Subscriber) Handle(ctx context.Context, event *progressionv1.LevelRaised) error {
	account, err := accounts.AccountIDOf(event.GetAccountId())
	if err != nil {
		return fmt.Errorf("level raised: %w", err)
	}
	unlocked, err := planetwords.KindsOf(event.GetUnlocked())
	if err != nil {
		return fmt.Errorf("the kinds level %d unlocks: %w", event.GetLevel(), err)
	}

	ctx, cancel := context.WithTimeout(ctx, subscribers.Timeout)
	defer cancel()

	err = s.bonuses.PayLevelUp(ctx, account, levels.Level(event.GetLevel()), unlocked)
	if errors.Is(err, levels.ErrRefused) {
		return nil
	}
	return err //nolint:wrapcheck // the bonuses named it.
}
