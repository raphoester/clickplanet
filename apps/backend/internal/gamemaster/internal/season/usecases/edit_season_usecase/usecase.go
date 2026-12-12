package edit_season_usecase

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/moments"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/season"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Seasons interface {
	sync.Locker
	Calendar(ctx context.Context) (season.Calendar, error)
	Save(ctx context.Context, season season.Season) error
}

type Entries interface {
	Unended(ctx context.Context, at time.Time) ([]schedule.Entry, error)
}

func New(seasons Seasons, entries Entries, keepers []schedule.Keeper, cutoff season.Cutoff, clock cptime.Clock) *UseCase {
	return &UseCase{seasons: seasons, entries: entries, keepers: keepers, cutoff: cutoff, clock: clock}
}

// UseCase changes a season that has not ended. Scoring hears of a running one's new end at the next play of the seasons.
// Its finale names a set every module keeps, and every battle fits between the days once the seasons after it moved.
type UseCase struct {
	seasons Seasons
	entries Entries
	keepers []schedule.Keeper
	cutoff  season.Cutoff
	clock   cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, number season.Number, draft season.Draft) error {
	u.seasons.Lock()
	defer u.seasons.Unlock()

	calendar, err := u.seasons.Calendar(ctx)
	if err != nil {
		return fmt.Errorf("could not read the seasons: %w", err)
	}
	if draft.Finale.Planned() {
		if _, err := calendar.Edited(number, draft, u.clock.Now()); err != nil {
			return err //nolint:wrapcheck // the calendar says why.
		}
		if err := schedule.Playable(ctx, draft.Finale.Set, u.keepers...); err != nil {
			return fmt.Errorf("cannot schedule the finale's rule set %q: %w", draft.Finale.Set, err)
		}
	}
	entries, err := u.entries.Unended(ctx, u.clock.Now())
	if err != nil {
		return fmt.Errorf("could not read the schedule: %w", err)
	}
	now := u.clock.Now()
	edited, err := calendar.Edited(number, draft, now)
	if err != nil {
		return err //nolint:wrapcheck // the calendar says why.
	}
	if err := moments.NewPlan(calendar.With(edited), u.cutoff, now, nil, entries...).Clashes(now); err != nil {
		return err //nolint:wrapcheck // the plan names each battle.
	}
	if err := u.seasons.Save(ctx, edited); err != nil {
		return fmt.Errorf("could not keep season %d: %w", number, err)
	}
	return nil
}
