package get_flag_mission_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/days"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Calendar interface {
	DayAt(ctx context.Context, at time.Time) (days.Day, error)
}

type Briefing interface {
	OfPlayer(ctx context.Context, day days.Day, account flagmissions.AccountID) (flagmissions.Day, error)
}

type In struct {
	Account flagmissions.AccountID
}

// Out is the zero Out when no day runs, and while the flag's mission waits for the season's table.
type Out struct {
	Flag flagmissions.Day
}

func New(calendar Calendar, clock cptime.Clock, briefing Briefing) *UseCase {
	return &UseCase{calendar: calendar, clock: clock, briefing: briefing}
}

type UseCase struct {
	calendar Calendar
	clock    cptime.Clock
	briefing Briefing
}

func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	day, err := u.calendar.DayAt(ctx, u.clock.Now())
	if errors.Is(err, days.ErrNoDay) {
		return Out{}, nil
	}
	if err != nil {
		return Out{}, fmt.Errorf("failed to read the day: %w", err)
	}

	flag, err := u.briefing.OfPlayer(ctx, day, in.Account)
	if errors.Is(err, flagmissions.ErrUnsettled) {
		return Out{}, nil
	}
	if err != nil {
		return Out{}, fmt.Errorf("failed to read the flag's mission: %w", err)
	}
	return Out{Flag: flag}, nil
}
