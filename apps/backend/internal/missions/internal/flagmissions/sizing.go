package flagmissions

import (
	"context"
	"errors"
	"fmt"
)

const (
	goalStep    = 10
	mostAllowed = 100
)

var ErrInvalidSizing = errors.New("these numbers cannot size a flag mission")

type SizingSnapshot struct {
	GoalPercent  uint32
	LeastGoal    uint32
	MostGoal     uint32
	FewestPoints uint32
	MostPoints   uint32
}

// The numbers a flag mission is drawn with, as the operator set them: its goal is GoalPercent of all the flag did to
// other flags the day before, LeastGoal to MostGoal, and it is worth MostPoints to a flag with no season points,
// FewestPoints to the season's leader.
type Sizing struct {
	goalPercent  uint32
	leastGoal    uint32
	mostGoal     uint32
	fewestPoints uint32
	mostPoints   uint32
}

// Every number that cannot play is named, by its name in missions.v1.FlagMissionRules.
func SizingOf(snapshot SizingSnapshot) (Sizing, error) {
	var flaws []error
	if snapshot.GoalPercent < 1 || snapshot.GoalPercent > mostAllowed {
		flaws = append(flaws, fmt.Errorf("goalPercent is %d, and must be 1 to 100", snapshot.GoalPercent))
	}
	if snapshot.LeastGoal < goalStep {
		flaws = append(flaws, fmt.Errorf("leastGoal is %d, and must be %d or more", snapshot.LeastGoal, goalStep))
	}
	if snapshot.MostGoal < snapshot.LeastGoal {
		flaws = append(flaws, fmt.Errorf("mostGoal is %d, and must be leastGoal (%d) or more", snapshot.MostGoal,
			snapshot.LeastGoal))
	}
	if snapshot.FewestPoints < 1 {
		flaws = append(flaws, fmt.Errorf("fewestPoints is %d, and must be 1 or more", snapshot.FewestPoints))
	}
	if snapshot.MostPoints < snapshot.FewestPoints || snapshot.MostPoints > mostAllowed {
		flaws = append(flaws, fmt.Errorf("mostPoints is %d, and must be fewestPoints (%d) to 100", snapshot.MostPoints,
			snapshot.FewestPoints))
	}
	if len(flaws) > 0 {
		return Sizing{}, fmt.Errorf("%w: %w", ErrInvalidSizing, errors.Join(flaws...))
	}
	return Sizing{
		goalPercent: snapshot.GoalPercent, leastGoal: snapshot.LeastGoal, mostGoal: snapshot.MostGoal,
		fewestPoints: snapshot.FewestPoints, mostPoints: snapshot.MostPoints,
	}, nil
}

func (s Sizing) Snapshot() SizingSnapshot {
	return SizingSnapshot{
		GoalPercent: s.goalPercent, LeastGoal: s.leastGoal, MostGoal: s.mostGoal, FewestPoints: s.fewestPoints,
		MostPoints: s.mostPoints,
	}
}

// Where the operator's numbers are kept. A draw reads them, so a save plays from the next draw on.
type Sizings interface {
	Sizing(ctx context.Context) (Sizing, error)
}

// Both kinds ask a part of all the flag did to other flags: blank land taken is no conquest of another flag.
func (s Sizing) goalOf(yesterday Day) uint32 {
	goal := min(max(uint64(s.leastGoal), yesterday.attacks()*uint64(s.goalPercent)/100), uint64(s.mostGoal))
	goal -= goal % goalStep
	return uint32(goal) //nolint:gosec // at most mostGoal.
}

// mostPoints for a flag with no season points, fewestPoints for the season's leader, and in proportion to the leader's
// points between, rounded.
func (s Sizing) pointsOf(flag string, standing Standing) uint32 {
	leader := uint64(standing.leader())
	if leader == 0 {
		return s.mostPoints
	}
	won := uint64(standing.points[flag])
	spread := uint64(s.mostPoints - s.fewestPoints)
	return s.mostPoints - uint32((spread*won*2+leader)/(2*leader)) //nolint:gosec // at most mostPoints - fewestPoints.
}
