package levels

import (
	"context"
	"errors"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

var ErrRefused = errors.New("the bonuses module refused it for good")

type Bonuses interface {
	KeepUnlocks(ctx context.Context, account accounts.AccountID, kinds []Kind, at time.Time) error
	PayLevelUp(ctx context.Context, account accounts.AccountID, level Level, unlocked []Kind) error
}
