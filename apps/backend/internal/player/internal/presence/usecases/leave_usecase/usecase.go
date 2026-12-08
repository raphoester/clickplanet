package leave_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Visits interface {
	Forget(account players.AccountID)
}

type LastSeen interface {
	Left(ctx context.Context, account players.AccountID, at time.Time) error
}

type UseCase struct {
	visits   Visits
	lastSeen LastSeen
	clock    cptime.Clock
}

func New(visits Visits, lastSeen LastSeen, clock cptime.Clock) *UseCase {
	return &UseCase{visits: visits, lastSeen: lastSeen, clock: clock}
}

func (u *UseCase) Execute(ctx context.Context, account players.AccountID) error {
	u.visits.Forget(account)

	if err := u.lastSeen.Left(ctx, account, u.clock.Now()); err != nil {
		return fmt.Errorf("failed to keep when the player left: %w", err)
	}
	return nil
}
