package get_missions_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Briefing interface {
	OfPlayer(ctx context.Context, account missions.AccountID, at time.Time) (missions.Slate, error)
}

type In struct {
	Account missions.AccountID
}

// Out is the account's slate at At, read under the rules in force then.
type Out struct {
	At    time.Time
	Slate missions.Slate
	Rules missions.Rules
}

func New(clock cptime.Clock, briefing Briefing, rules func() missions.Rules) *UseCase {
	return &UseCase{clock: clock, briefing: briefing, rules: rules}
}

type UseCase struct {
	clock    cptime.Clock
	briefing Briefing
	rules    func() missions.Rules
}

func (u *UseCase) Execute(ctx context.Context, in In) (Out, error) {
	at := u.clock.Now()
	slate, err := u.briefing.OfPlayer(ctx, in.Account, at)
	if err != nil {
		return Out{}, fmt.Errorf("failed to read the account's missions: %w", err)
	}
	return Out{At: at, Slate: slate, Rules: u.rules()}, nil
}
