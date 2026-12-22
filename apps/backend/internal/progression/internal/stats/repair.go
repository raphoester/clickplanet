package stats

import (
	"slices"
	"time"
)

// StreakLoss identifies the run and its first uncovered UTC midnight. The first
// take after the loss saves both so a new freeze cannot move that midnight.
type StreakLoss struct {
	Streak Streak
	On     Day
}

// Repairable also sees a loss before the next take records it. Shop checks
// whether its funding window is still open for this particular loss.
func (s Stats) Repairable(day Day) StreakLoss {
	if s.streak.lastDay.Empty() || day.Before(s.lost.On) {
		return StreakLoss{}
	}
	on := Day{midnight: s.streak.lastDay.midnight.AddDate(0, 0, int(s.freezes)+2)}
	if day.Before(on) {
		return s.lost
	}
	if s.streak.days < 2 {
		return StreakLoss{}
	}
	return StreakLoss{Streak: s.streak, On: on}
}

type RepairGrantID string

type Repair struct {
	LostOn    Day
	AgreedAt  time.Time
	ExpiresAt time.Time
}

type RepairDecision struct {
	Repaired bool
	Changed  bool
}

// WithRepair checks eligibility at the committed spend time, and restores a
// live streak as of delivery. Shop alone can extend the deadline for a top-up.
func (s Stats) WithRepair(repair Repair, today Day) (Stats, bool) {
	agreed := DayOf(repair.AgreedAt)
	if repair.LostOn.Empty() || agreed.Before(repair.LostOn) || today.Before(agreed) || !repair.AgreedAt.Before(repair.ExpiresAt) ||
		repair.ExpiresAt.After(repair.LostOn.Following().Following().midnight) {
		return s, false
	}
	lost := s.Repairable(today)
	if lost.On != repair.LostOn {
		return s, false
	}

	// Before a take, bridge through yesterday. After one, keep the entire
	// resumed run, including any further takes that arrived during checkout.
	until, last, days := today, today.Preceding(), lost.Streak.days
	if lost.Streak != s.streak {
		last = s.streak.lastDay
		until = Day{midnight: last.midnight.AddDate(0, 0, 1-int(s.streak.days))}
		days += s.streak.days
	}
	// A delivery across midnight can cover the day of the loss as well.
	// A later delivery needs a run that resumed in time and is still alive.
	if lost.On.Following().Before(until) || !lost.Streak.lastDay.Following().Before(until) {
		return s, false
	}

	forgiven := slices.Clone(s.forgivenDays)
	for day := lost.Streak.lastDay.Following(); day.Before(until); day = day.Following() {
		forgiven = append(forgiven, day)
		days++
	}
	s.forgivenDays = daysOf(forgiven)
	s.streak = StreakOf(days, last)
	s.streakBest = max(s.streakBest, days)
	s.lost = StreakLoss{}
	return s, true
}
