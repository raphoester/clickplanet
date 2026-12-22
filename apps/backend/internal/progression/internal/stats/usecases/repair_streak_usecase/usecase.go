package repair_streak_usecase

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Repairs interface {
	DecideRepair(context.Context, accounts.AccountID, stats.RepairGrantID, func(stats.Stats) (stats.Stats, bool)) (stats.RepairDecision, error)
}

type Publisher interface {
	Publish(...proto.Message)
}

type In struct {
	Account accounts.AccountID
	Grant   stats.RepairGrantID
	Repair  stats.Repair
}

type UseCase struct {
	repairs Repairs
	events  Publisher
	clock   cptime.Clock
}

func New(repairs Repairs, events Publisher, clock cptime.Clock) *UseCase {
	return &UseCase{repairs: repairs, events: events, clock: clock}
}

func (u *UseCase) Execute(ctx context.Context, in In) (bool, error) {
	// Read the delivery day after acquiring the account lock.
	decision, err := u.repairs.DecideRepair(ctx, in.Account, in.Grant, func(current stats.Stats) (stats.Stats, bool) {
		return current.WithRepair(in.Repair, stats.DayOf(u.clock.Now()))
	})
	if err != nil {
		return false, fmt.Errorf("repair the streak: %w", err)
	}
	if decision.Changed {
		u.events.Publish(&progressionv1.StatsChanged{AccountId: in.Account.String()})
	}
	return decision.Repaired, nil
}
