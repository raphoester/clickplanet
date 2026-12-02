package rules

import (
	"context"
	"errors"
	"fmt"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissions"
)

var ErrInvalidRules = errors.New("these rules cannot play")

// The numbers a flag's mission is drawn with, one document the operator edits.
type Rules struct {
	flagMissions flagmissions.Sizing
}

// The snapshot is the wire's message: postgres keeps it as protojson, and the operator's calls carry it.
func RulesOf(snapshot *flagmissionsv1.Rules) (Rules, error) {
	sizing, err := flagmissions.SizingOf(flagmissions.SizingSnapshot{
		GoalPercent: snapshot.GetGoalPercent(), LeastGoal: snapshot.GetLeastGoal(), MostGoal: snapshot.GetMostGoal(),
		FewestPoints: snapshot.GetFewestPoints(), MostPoints: snapshot.GetMostPoints(),
	})
	if err != nil {
		return Rules{}, fmt.Errorf("%w: %w", ErrInvalidRules, err)
	}
	return Rules{flagMissions: sizing}, nil
}

func (r Rules) Snapshot() *flagmissionsv1.Rules {
	flags := r.flagMissions.Snapshot()
	return &flagmissionsv1.Rules{
		GoalPercent: flags.GoalPercent, LeastGoal: flags.LeastGoal, MostGoal: flags.MostGoal, FewestPoints: flags.FewestPoints,
		MostPoints: flags.MostPoints,
	}
}

func (r Rules) FlagMissions() flagmissions.Sizing {
	return r.flagMissions
}

type Store interface {
	Rules(ctx context.Context) (Rules, error)
	Save(ctx context.Context, rules Rules) error
}
