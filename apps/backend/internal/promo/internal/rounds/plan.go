// Package rounds is what a round of the marketing mails decides, every 10 minutes, from what it read once: the
// sequences it starts, the ones that end and why, the steps it skips, and the mails that go, one an account at most.
// It decides and sends nothing itself: run_round_usecase applies it.
package rounds

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type AccountID = accounts.AccountID

const (
	// One marketing mail per account in any 24 hours, every scenario counted: no edit changes it.
	Cap = 24 * time.Hour
	// A step more than a day overdue is skipped, never sent late.
	Overdue = 24 * time.Hour
)

// Facts is what the round read, once.
type Facts struct {
	Now time.Time
	// Nil while none runs.
	Sale      *sales.Sale
	Scenarios []scenarios.Scenario
	// Each audience a scenario that is on names, read once.
	Members map[audiences.Name]audiences.Members
	Running []sequences.Sequence
	// When each entry's last sequence ended, and its last mail of that scenario.
	LastEnded  map[sequences.Entry]time.Time
	LastMailed map[sequences.Entry]time.Time
	// Each account's latest marketing mail within the cap's window.
	Mailed   map[AccountID]time.Time
	OptedOut *cpcolls.Set[AccountID]
	Leaving  *cpcolls.Set[AccountID]
}

// Decisions is what the round does, in the order it does it.
type Decisions struct {
	Started []sequences.Sequence
	// Ended for a reason of the round's: left, opted out, leaving, step removed.
	Ended []sequences.Sequence
	// Moved past a step more than a day overdue, and finished past their last.
	Skipped []sequences.Sequence
	// The most overdue first, one an account.
	Sends []Send
	// The due steps the cap holds this round.
	Held int
}

// Send is a step that goes now, about every item the audience names.
type Send struct {
	Sequence sequences.Sequence
	Scenario scenarios.Scenario
	Kind     scenarios.Kind
	Items    []audiences.Item
	Due      time.Time
}

func Plan(facts Facts, ids sequences.IDProvider) Decisions {
	var decided Decisions
	running := map[scenarios.Name][]sequences.Sequence{}
	entered := cpcolls.NewSet[sequences.Entry]()
	for _, sequence := range facts.Running {
		running[sequence.Scenario()] = append(running[sequence.Scenario()], sequence)
		entered.Add(sequence.Entry())
	}

	var due []Send
	for _, scenario := range facts.Scenarios {
		// Off, nobody enters and every sequence holds where it is.
		if !scenario.On() {
			continue
		}
		members := facts.Members[scenario.Audience()]
		for _, account := range sortedAccounts(members) {
			entry := sequences.Entry{Account: account, Scenario: scenario.Name()}
			if entered.Contains(entry) {
				continue
			}
			start, ok := facts.startOf(entry, scenario, members[account])
			if !ok {
				continue
			}
			started := sequences.Start(ids.NewSequenceID(), account, scenario.Name(), start, facts.Now)
			decided.Started = append(decided.Started, started)
			running[scenario.Name()] = append(running[scenario.Name()], started)
		}

		for _, sequence := range running[scenario.Name()] {
			send, ended, skipped, ok := facts.check(sequence, scenario, members)
			switch {
			case ended:
				decided.Ended = append(decided.Ended, sequence.Closed(endOf(facts, sequence, scenario, members), facts.Now))
			case skipped:
				decided.Skipped = append(decided.Skipped, sequence.Moved(facts.Now, scenario.Steps()))
			case ok:
				due = append(due, send)
			}
		}
	}

	slices.SortFunc(due, func(a, b Send) int {
		return cmp.Or(a.Due.Compare(b.Due), cmp.Compare(a.Sequence.Account().String(), b.Sequence.Account().String()),
			cmp.Compare(a.Sequence.Scenario(), b.Sequence.Scenario()))
	})
	mailed := cpcolls.NewSet[AccountID]()
	for _, send := range due {
		account := send.Sequence.Account()
		if mailed.Contains(account) || facts.capped(account) {
			decided.Held++
			continue
		}
		mailed.Add(account)
		decided.Sends = append(decided.Sends, send)
	}
	return decided
}

// startOf is when an entry's new sequence starts, if it enters: when it never ran this scenario, or when it holds an
// item that joined after its last sequence ended and its last mail of the scenario is reenterAfter old. The sequence
// starts at its oldest new item's moment.
func (f Facts) startOf(entry sequences.Entry, scenario scenarios.Scenario, items []audiences.Item) (time.Time, bool) {
	fresh := items
	if ended, ran := f.LastEnded[entry]; ran {
		fresh = nil
		for _, item := range items {
			if item.JoinedAt().After(ended) {
				fresh = append(fresh, item)
			}
		}
		if mailed, ok := f.LastMailed[entry]; ok && f.Now.Sub(mailed) < scenario.ReenterAfter() {
			return time.Time{}, false
		}
	}
	if len(fresh) == 0 {
		return time.Time{}, false
	}
	oldest := fresh[0].JoinedAt()
	for _, item := range fresh[1:] {
		if item.JoinedAt().Before(oldest) {
			oldest = item.JoinedAt()
		}
	}
	return oldest, true
}

// check is what a sequence's step comes to now: nothing while it is not due, else an end, a skip, or a send.
func (f Facts) check(
	sequence sequences.Sequence, scenario scenarios.Scenario, members audiences.Members,
) (send Send, ended, skipped, ok bool) {
	if sequence.Step() >= scenario.Steps() {
		return Send{}, true, false, false
	}
	at, _, err := scenario.Due(sequence.Step(), sequence.WaitsFrom(), f.saleEnds())
	if err != nil || at.After(f.Now) {
		return Send{}, false, false, false
	}
	items, named := members[sequence.Account()]
	if !named || f.OptedOut.Contains(sequence.Account()) || f.Leaving.Contains(sequence.Account()) {
		return Send{}, true, false, false
	}
	// No step is overdue before the round started its sequence, or while the cap held it.
	since := later(at, sequence.EnteredAt())
	if mailed, ok := f.Mailed[sequence.Account()]; ok {
		since = later(since, mailed.Add(Cap))
	}
	if f.Now.Sub(since) > Overdue {
		return Send{}, false, true, false
	}
	return Send{
		Sequence: sequence, Scenario: scenario, Kind: scenarios.KindOf(len(items), f.Sale != nil), Items: items, Due: at,
	}, false, false, true
}

func endOf(f Facts, sequence sequences.Sequence, scenario scenarios.Scenario, members audiences.Members) sequences.EndReason {
	switch {
	case sequence.Step() >= scenario.Steps():
		return sequences.StepRemoved
	case !hasKey(members, sequence.Account()):
		return sequences.Left
	case f.OptedOut.Contains(sequence.Account()):
		return sequences.OptedOut
	default:
		return sequences.Leaving
	}
}

func (f Facts) capped(account AccountID) bool {
	mailed, ok := f.Mailed[account]
	return ok && f.Now.Sub(mailed) < Cap
}

func (f Facts) saleEnds() *time.Time {
	if f.Sale == nil {
		return nil
	}
	ends := f.Sale.EndsAt()
	return &ends
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func hasKey(members audiences.Members, account AccountID) bool {
	_, ok := members[account]
	return ok
}

func sortedAccounts(members audiences.Members) []AccountID {
	return slices.SortedFunc(maps.Keys(members), func(a, b AccountID) int {
		return cmp.Compare(a.String(), b.String())
	})
}
