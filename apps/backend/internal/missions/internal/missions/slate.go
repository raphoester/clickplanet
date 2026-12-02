package missions

import (
	"errors"
	"slices"
	"time"
)

const (
	// An open mission lapses this long after it was drawn, and another takes its place.
	Lapse = 24 * time.Hour
	// The cap counts the missions finished this far back.
	Window = 24 * time.Hour
)

// Since is how far back an account's missions are read at at: a mission drawn before can be neither open, nor
// finished in the window, nor paid any more.
func Since(at time.Time) time.Time {
	return at.Add(-Lapse - Window)
}

var ErrUnordered = errors.New("an account's missions are numbered once each, in the order drawn")

// A mission drawn to an account: its place among the account's, when it was drawn, how far it went, when it was done
// (zero while not), and whether it was paid.
type DrawnSnapshot struct {
	Mission  MissionSnapshot
	Number   int
	DrawnAt  time.Time
	Progress uint32
	DoneAt   time.Time
	Paid     bool
}

type drawn struct {
	mission  Mission
	number   int
	drawnAt  time.Time
	progress uint32
	doneAt   time.Time
	paid     bool
}

func (d drawn) done() bool { return !d.doneAt.IsZero() }

// A fact may come after a read that drew a mission, though it happened before: it counts on it too.
func (d drawn) open(at time.Time) bool {
	return !d.done() && at.Before(d.drawnAt.Add(Lapse))
}

func (d drawn) snapshot() DrawnSnapshot {
	return DrawnSnapshot{
		Mission: d.mission.Snapshot(), Number: d.number, DrawnAt: d.drawnAt, Progress: d.progress, DoneAt: d.doneAt,
		Paid: d.paid,
	}
}

// SlateSnapshot is an account's missions drawn since Since, in the order drawn, the number of the last one ever drawn,
// and the marks of the facts counted.
type SlateSnapshot struct {
	Missions []DrawnSnapshot
	Last     int
	Counted  Counted
}

// A slate is an account's missions, one after another: up to Open at once, a new one drawn as soon as one is done or
// lapsed, until the account finished MaxDonePerDay in Window.
type Slate struct {
	missions []drawn
	last     int
	counted  Counted
}

func SlateOf(snapshot SlateSnapshot) (Slate, error) {
	slate := Slate{missions: make([]drawn, 0, len(snapshot.Missions)), last: snapshot.Last, counted: snapshot.Counted}
	for _, each := range snapshot.Missions {
		mission, err := MissionOf(each.Mission)
		if err != nil {
			return Slate{}, err
		}
		if each.Number > slate.last || len(slate.missions) > 0 && each.Number <= slate.missions[len(slate.missions)-1].number {
			return Slate{}, ErrUnordered
		}
		slate.missions = append(slate.missions, drawn{
			mission: mission, number: each.Number, drawnAt: each.DrawnAt, progress: each.Progress, doneAt: each.DoneAt,
			paid: each.Paid,
		})
	}
	return slate, nil
}

func (s Slate) Snapshot() SlateSnapshot {
	snapshot := SlateSnapshot{Missions: make([]DrawnSnapshot, 0, len(s.missions)), Last: s.last, Counted: s.counted}
	for _, each := range s.missions {
		snapshot.Missions = append(snapshot.Missions, each.snapshot())
	}
	return snapshot
}

func (s Slate) clone() Slate {
	return Slate{missions: slices.Clone(s.missions), last: s.last, counted: s.counted}
}

func (s Slate) doneWithin(at time.Time) int {
	done := 0
	for _, each := range s.missions {
		if each.done() && each.doneAt.After(at.Add(-Window)) {
			done++
		}
	}
	return done
}

func (s Slate) open(at time.Time) []drawn {
	var open []drawn
	for _, each := range s.missions {
		if each.open(at) {
			open = append(open, each)
		}
	}
	return open
}

// Due is how many missions to draw at at: none while the rules are off or the account finished its most in Window.
func (s Slate) Due(at time.Time, rules Rules) int {
	if rules.Off || s.doneWithin(at) >= rules.MaxDonePerDay {
		return 0
	}
	return max(rules.Open-len(s.open(at)), 0)
}

// The kinds open at at: a mission drawn beside them is of another kind.
func (s Slate) OpenKinds(at time.Time) []Kind {
	open := s.open(at)
	kinds := make([]Kind, 0, len(open))
	for _, each := range open {
		kinds = append(kinds, each.mission.order.kind())
	}
	return kinds
}

// Next is the number the next mission drawn takes.
func (s Slate) Next() int {
	return s.last + 1
}

// NextAt is when the account may finish a mission again: once the oldest it finished in Window is Window old. False
// while it may.
func (s Slate) NextAt(at time.Time, rules Rules) (time.Time, bool) {
	var done []time.Time
	for _, each := range s.missions {
		if each.done() && each.doneAt.After(at.Add(-Window)) {
			done = append(done, each.doneAt)
		}
	}
	if len(done) < rules.MaxDonePerDay || len(done) == 0 {
		return time.Time{}, false
	}
	slices.SortFunc(done, func(a, b time.Time) int { return a.Compare(b) })
	return done[len(done)-rules.MaxDonePerDay].Add(Window), true
}

// A fact counts on each mission not lapsed at its time that it fits, up to the most the account may finish in Window: a
// mission it would finish past that counts nothing. While the rules are off, nothing counts. A fact that moves no
// mission leaves the marks, so nothing is written.
func (s Slate) WithFact(fact Fact, at time.Time, rules Rules) Slate {
	counted, fresh := fact.counted(s.counted)
	if !fresh || rules.Off {
		return s
	}
	at = at.UTC().Truncate(time.Microsecond)
	room := rules.MaxDonePerDay - s.doneWithin(at)
	if room <= 0 {
		return s
	}

	next := s.clone()
	changed := false
	for n, each := range next.missions {
		if !each.open(at) {
			continue
		}
		advanced := each.mission.order.advanced(each.progress, fact)
		if advanced == each.progress {
			continue
		}
		if each.mission.order.done(advanced) {
			if room == 0 {
				continue
			}
			room--
			next.missions[n].doneAt = at
		}
		next.missions[n].progress = advanced
		changed = true
	}
	if !changed {
		return s
	}
	next.counted = counted
	return next
}

// Each mission done is paid once.
func (s Slate) WithPayments() (Slate, []MissionID) {
	next := s.clone()
	var paid []MissionID
	for n, each := range next.missions {
		if each.done() && !each.paid {
			next.missions[n].paid = true
			paid = append(paid, each.mission.id)
		}
	}
	return next, paid
}

type MissionStatus struct {
	Mission  MissionSnapshot
	Progress uint32
	Done     bool
	Paid     bool
	// Zero once done.
	LapsesAt time.Time
}

// What the account sees at at: the missions it finished in Window, then the ones open, in the order drawn.
func (s Slate) Statuses(at time.Time) []MissionStatus {
	var statuses []MissionStatus
	for _, each := range s.missions {
		switch {
		case each.done() && each.doneAt.After(at.Add(-Window)):
			statuses = append(statuses, MissionStatus{Mission: each.mission.Snapshot(), Progress: each.progress, Done: true, Paid: each.paid})
		case each.open(at):
			statuses = append(statuses, MissionStatus{
				Mission: each.mission.Snapshot(), Progress: each.progress, LapsesAt: each.drawnAt.Add(Lapse),
			})
		}
	}
	return statuses
}
