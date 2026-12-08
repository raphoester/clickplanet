package rounds

import (
	"cmp"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
)

// Due is a running sequence's step and when it goes, by its scenario and the sale as they are now.
type Due struct {
	Account  AccountID
	Scenario scenarios.Name
	// 0 for the first.
	Step     int
	At       time.Time
	LastCall bool
}

// DueWithin is every step of a running sequence of a scenario that is on, due by now plus within, the most overdue
// first. The cap, the opt-out, the audience and the address are the round's, when each one is due.
func DueWithin(facts Facts, within time.Duration) []Due {
	on := map[scenarios.Name]scenarios.Scenario{}
	for _, scenario := range facts.Scenarios {
		if scenario.On() {
			on[scenario.Name()] = scenario
		}
	}
	var due []Due
	for _, sequence := range facts.Running {
		scenario, ok := on[sequence.Scenario()]
		if !ok || sequence.Step() >= scenario.Steps() {
			continue
		}
		at, lastCall, err := scenario.Due(sequence.Step(), sequence.WaitsFrom(), facts.saleEnds())
		if err != nil || at.After(facts.Now.Add(within)) {
			continue
		}
		due = append(due, Due{
			Account: sequence.Account(), Scenario: sequence.Scenario(), Step: sequence.Step(), At: at, LastCall: lastCall,
		})
	}
	slices.SortFunc(due, func(a, b Due) int {
		return cmp.Or(a.At.Compare(b.At), cmp.Compare(a.Account.String(), b.Account.String()), cmp.Compare(a.Scenario, b.Scenario))
	})
	return due
}
