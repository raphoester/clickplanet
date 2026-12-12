package end_finished_battle_usecase

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Plans interface {
	Plan(ctx context.Context) (moments.Plan, error)
}

type Entries interface {
	sync.Locker
	Entry(ctx context.Context, id schedule.EntryID) (schedule.Entry, error)
	Save(ctx context.Context, entry schedule.Entry) error
}

// Ended is the battle's entry whose end a finish moved sooner; Moved is false when the finish changed nothing.
type Ended struct {
	Entry  schedule.EntryID
	EndsAt time.Time
	Moved  bool
}

type Executor interface {
	Execute(ctx context.Context, arena moments.RoundID, finishedAt time.Time) (Ended, error)
}

func New(plans Plans, entries Entries, clock cptime.Clock, grace time.Duration) *UseCase {
	return &UseCase{plans: plans, entries: entries, clock: clock, grace: grace}
}

// UseCase ends the battle whose arena finished, grace after the finish: an arena that no longer plays, a finale's, or a
// battle that ends by then already is left as it is, so a finish heard twice or late changes nothing.
type UseCase struct {
	plans   Plans
	entries Entries
	clock   cptime.Clock
	grace   time.Duration
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context, arena moments.RoundID, finishedAt time.Time) (Ended, error) {
	u.entries.Lock()
	defer u.entries.Unlock()

	plan, err := u.plans.Plan(ctx)
	if err != nil {
		return Ended{}, fmt.Errorf("could not plan the seasons: %w", err)
	}
	battle, ok := plan.BattleAt(u.clock.Now())
	if !ok || battle.EndsSeason || battle.Round() != arena {
		return Ended{}, nil
	}
	entry, err := u.entries.Entry(ctx, battle.Entry)
	if err != nil {
		return Ended{}, err //nolint:wrapcheck // the store names the entry.
	}
	ended, moved, err := entry.Finished(finishedAt.Add(u.grace), u.clock.Now())
	if err != nil || !moved {
		return Ended{}, err //nolint:wrapcheck // the entry says every reason.
	}
	if err := u.entries.Save(ctx, ended); err != nil {
		return Ended{}, fmt.Errorf("could not keep the entry %s: %w", battle.Entry, err)
	}
	return Ended{Entry: battle.Entry, EndsAt: ended.TakeSnapshot().EndsAt, Moved: true}, nil
}
