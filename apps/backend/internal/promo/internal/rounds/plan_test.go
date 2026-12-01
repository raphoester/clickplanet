package rounds_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ada = rounds.AccountID{15: 1}
	bob = rounds.AccountID{15: 2}
)

const flagWaiting scenarios.Name = "flag-waiting"

type ids struct{ drawn byte }

func (i *ids) NewSequenceID() sequences.SequenceID {
	i.drawn++
	return sequences.SequenceID{0: 0xab, 15: i.drawn}
}

func item(id string, joined time.Time) audiences.Item {
	return audiences.NewItem(audiences.ItemID(id), "Flag "+id, "https://media.test/"+id+".png",
		"https://clickplanet.test/play?submission="+id, joined)
}

// facts is a round with the first scenario on and nothing else, at now.
func facts(scenario ...scenarios.Snapshot) rounds.Facts {
	if len(scenario) == 0 {
		scenario = []scenarios.Snapshot{scenarios.TestFlagWaiting()}
	}
	read := rounds.Facts{
		Now:        now,
		Members:    map[audiences.Name]audiences.Members{audiences.FlagWaiting: {}},
		LastEnded:  map[sequences.Entry]time.Time{},
		LastMailed: map[sequences.Entry]time.Time{},
		Mailed:     map[rounds.AccountID]time.Time{},
		OptedOut:   cpcolls.NewSet[rounds.AccountID](),
		Leaving:    cpcolls.NewSet[rounds.AccountID](),
	}
	for _, snapshot := range scenario {
		read.Scenarios = append(read.Scenarios, scenarios.Restored(snapshot))
	}
	return read
}

func waiting(f rounds.Facts, account rounds.AccountID, items ...audiences.Item) {
	f.Members[audiences.FlagWaiting][account] = items
}

// running is a sequence of the first scenario that entered at enteredAt and waits on a step from waitsFrom.
func running(account rounds.AccountID, step int, waitsFrom, enteredAt time.Time) sequences.Sequence {
	restored, err := sequences.Snapshot{
		ID: sequences.SequenceID{0: 0xcd, 15: account[15]}, Account: account, Scenario: flagWaiting,
		StartedAt: waitsFrom, EnteredAt: enteredAt, Step: step, WaitsFrom: waitsFrom,
	}.Restore()
	if err != nil {
		panic(err)
	}
	return restored
}

func plan(f rounds.Facts) rounds.Decisions {
	return rounds.Plan(f, &ids{})
}

func TestAFlagApprovedEntersAndGoesTwoHoursAfterItsApproval(t *testing.T) {
	read := facts()
	waiting(read, ada, item("s-1", now.Add(-time.Hour)))

	decided := plan(read)

	require.Len(t, decided.Started, 1)
	started := decided.Started[0].TakeSnapshot()
	assert.Equal(t, ada, started.Account)
	assert.Equal(t, now.Add(-time.Hour), started.StartedAt, "the sequence starts at its item's moment")
	assert.Equal(t, now, started.EnteredAt)
	assert.Equal(t, 0, started.Step)
	assert.Empty(t, decided.Sends, "the first step waits 2 hours from the approval")

	read.Running = decided.Started
	read.Now = now.Add(time.Hour)
	assert.Empty(t, plan(read).Started, "an account with a sequence running starts none")
	require.Len(t, plan(read).Sends, 1, "two hours after the approval")
}

func TestTheBacklogIsMailedAtTheFirstRoundAndNotSkipped(t *testing.T) {
	read := facts()
	waiting(read, ada, item("s-2", now.Add(-2*24*time.Hour)), item("s-1", now.Add(-20*24*time.Hour)))

	decided := plan(read)

	require.Len(t, decided.Started, 1)
	assert.Equal(t, now.Add(-20*24*time.Hour), decided.Started[0].TakeSnapshot().StartedAt, "its oldest item's moment")
	require.Len(t, decided.Sends, 1, "due 20 days ago, but no step is overdue before the round started its sequence")
	send := decided.Sends[0]
	assert.Equal(t, scenarios.Several, send.Kind)
	assert.Equal(t, []audiences.ItemID{"s-2", "s-1"}, itemIDs(send.Items), "every item the audience names, the newest first")
	assert.Empty(t, decided.Skipped)
}

func TestAPlayerEntersAgainWithANewItemOnceItsLastMailIsAWeekOld(t *testing.T) {
	ended := now.Add(-3 * 24 * time.Hour)
	entry := sequences.Entry{Account: ada, Scenario: flagWaiting}
	for name, round := range map[string]struct {
		items  []audiences.Item
		mailed time.Time
		enters bool
	}{
		"a new item, its last mail 8 days old": {
			items:  []audiences.Item{item("s-2", now.Add(-time.Hour)), item("s-1", now.Add(-10*24*time.Hour))},
			mailed: now.Add(-8 * 24 * time.Hour), enters: true,
		},
		"a new item, its last mail 6 days old": {
			items: []audiences.Item{item("s-2", now.Add(-time.Hour))}, mailed: now.Add(-6 * 24 * time.Hour),
		},
		"no item that joined after the end": {
			items: []audiences.Item{item("s-1", ended.Add(-time.Second))}, mailed: now.Add(-30 * 24 * time.Hour),
		},
		"a new item and no mail ever, the sequence skipped every step": {
			items: []audiences.Item{item("s-2", now.Add(-time.Hour))}, enters: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			read := facts()
			waiting(read, ada, round.items...)
			read.LastEnded[entry] = ended
			if !round.mailed.IsZero() {
				read.LastMailed[entry] = round.mailed
			}

			decided := plan(read)

			if !round.enters {
				assert.Empty(t, decided.Started)
				return
			}
			require.Len(t, decided.Started, 1)
			assert.Equal(t, now.Add(-time.Hour), decided.Started[0].TakeSnapshot().StartedAt,
				"its oldest new item's moment, not the old one's")
		})
	}
}

func TestALastCallGoesOnTheSalesLastDayAndInTheSaleVersion(t *testing.T) {
	firstMail := now.Add(-time.Hour)
	read := facts()
	waiting(read, ada, item("s-1", now.Add(-48*time.Hour)))
	read.Running = []sequences.Sequence{running(ada, 1, firstMail, now.Add(-47*time.Hour))}

	assert.Empty(t, plan(read).Sends, "with no sale, the second step waits 3 days")

	sale := sales.New(50, now.Add(20*time.Hour))
	read.Sale = &sale
	decided := plan(read)
	require.Len(t, decided.Sends, 1, "the sale ends before the 3 days: the last call goes in its last day, now")
	assert.Equal(t, scenarios.SaleOne, decided.Sends[0].Kind)
	assert.Equal(t, now.Add(-4*time.Hour), decided.Sends[0].Due)

	later := sales.New(50, now.Add(10*24*time.Hour))
	read.Sale = &later
	read.Now = firstMail.Add(80 * time.Hour)
	assert.Empty(t, plan(read).Sends, "the sale's last day is still far: the last call waits for it")
}

func TestAStepMoreThanADayOverdueIsSkippedAndTheNextWaitsFromTheSkip(t *testing.T) {
	read := facts()
	waiting(read, ada, item("s-1", now.Add(-6*24*time.Hour)))
	// The scenario was off for days: its sequence entered 6 days ago and its first step was due 2 hours later.
	read.Running = []sequences.Sequence{running(ada, 0, now.Add(-6*24*time.Hour), now.Add(-6*24*time.Hour))}

	decided := plan(read)

	assert.Empty(t, decided.Sends, "never sent late")
	require.Len(t, decided.Skipped, 1)
	skipped := decided.Skipped[0].TakeSnapshot()
	assert.Equal(t, 1, skipped.Step)
	assert.Equal(t, now, skipped.WaitsFrom, "the next step waits from the skip")
	assert.Empty(t, skipped.Ended)

	read.Running = []sequences.Sequence{running(ada, 1, now.Add(-5*24*time.Hour), now.Add(-6*24*time.Hour))}
	decided = plan(read)
	require.Len(t, decided.Skipped, 1)
	assert.Equal(t, sequences.Finished, decided.Skipped[0].TakeSnapshot().Ended, "its last step skipped, it finished")

	read.Running = []sequences.Sequence{running(ada, 0, now.Add(-26*time.Hour), now.Add(-26*time.Hour))}
	assert.Len(t, plan(read).Sends, 1, "a day overdue to the minute still goes")
}

func TestOneMarketingMailPerAccountInAny24Hours(t *testing.T) {
	other := scenarios.TestFlagWaiting()
	other.Name = "flag-waiting-again"
	read := facts(scenarios.TestFlagWaiting(), other)
	waiting(read, ada, item("s-1", now.Add(-5*time.Hour)))
	waiting(read, bob, item("s-2", now.Add(-5*time.Hour)))
	again, err := sequences.Snapshot{
		ID: sequences.SequenceID{15: 9}, Account: ada, Scenario: "flag-waiting-again", StartedAt: now.Add(-4 * time.Hour),
		EnteredAt: now.Add(-4 * time.Hour), WaitsFrom: now.Add(-4 * time.Hour),
	}.Restore()
	require.NoError(t, err)
	read.Running = []sequences.Sequence{
		running(ada, 0, now.Add(-5*time.Hour), now.Add(-5*time.Hour)), again,
		running(bob, 0, now.Add(-5*time.Hour), now.Add(-5*time.Hour)),
	}
	read.Mailed[bob] = now.Add(-23 * time.Hour)

	decided := plan(read)

	require.Len(t, decided.Sends, 1)
	assert.Equal(t, flagWaiting, decided.Sends[0].Sequence.Scenario(), "every scenario counted, the most overdue first")
	assert.Equal(t, ada, decided.Sends[0].Sequence.Account())
	assert.Equal(t, 3, decided.Held, "ada's other scenario, and bob's two, mailed 23 hours ago")

	read.Now = now.Add(2 * time.Hour)
	delete(read.Members[audiences.FlagWaiting], ada)
	read.Running = []sequences.Sequence{running(bob, 0, now.Add(-5*time.Hour), now.Add(-5*time.Hour))}
	decided = plan(read)
	require.Len(t, decided.Sends, 1, "once the cap frees, one of bob's two")
	assert.Equal(t, bob, decided.Sends[0].Sequence.Account())
	assert.Equal(t, 1, decided.Held)
}

func TestAStepTheCapHeldGoesWhenTheCapFrees(t *testing.T) {
	read := facts()
	waiting(read, ada, item("s-1", now.Add(-3*24*time.Hour)))
	// Due two days ago, held by another scenario's mail since.
	read.Running = []sequences.Sequence{running(ada, 0, now.Add(-50*time.Hour), now.Add(-50*time.Hour))}
	read.Mailed[ada] = now.Add(-24 * time.Hour)

	decided := plan(read)

	assert.Empty(t, decided.Skipped, "no step is overdue while the cap holds it")
	assert.Len(t, decided.Sends, 1)
}

func TestEachEndOfASequence(t *testing.T) {
	removed := scenarios.TestFlagWaiting()
	removed.Steps = removed.Steps[:1]
	for name, round := range map[string]struct {
		scenario scenarios.Snapshot
		arrange  func(rounds.Facts)
		reason   sequences.EndReason
	}{
		"its flag paid for or taken": {
			scenario: scenarios.TestFlagWaiting(), arrange: func(rounds.Facts) {}, reason: sequences.Left,
		},
		"the account said no": {
			scenario: scenarios.TestFlagWaiting(), reason: sequences.OptedOut,
			arrange: func(f rounds.Facts) {
				waiting(f, ada, item("s-1", now.Add(-time.Hour)))
				f.OptedOut.Add(ada)
			},
		},
		"its player asked it deleted": {
			scenario: scenarios.TestFlagWaiting(), reason: sequences.Leaving,
			arrange: func(f rounds.Facts) {
				waiting(f, ada, item("s-1", now.Add(-time.Hour)))
				f.Leaving.Add(ada)
			},
		},
		"the step it waits on removed": {
			scenario: removed, reason: sequences.StepRemoved,
			arrange: func(f rounds.Facts) { waiting(f, ada, item("s-1", now.Add(-time.Hour))) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			read := facts(round.scenario)
			round.arrange(read)
			read.Running = []sequences.Sequence{running(ada, 1, now.Add(-4*24*time.Hour), now.Add(-5*24*time.Hour))}

			decided := plan(read)

			require.Len(t, decided.Ended, 1)
			ended := decided.Ended[0].TakeSnapshot()
			assert.Equal(t, round.reason, ended.Ended)
			assert.Equal(t, now, ended.EndedAt)
			assert.Empty(t, decided.Sends)
		})
	}
}

func TestASequenceNotDueIsNotChecked(t *testing.T) {
	read := facts()
	read.Running = []sequences.Sequence{running(ada, 1, now.Add(-time.Hour), now.Add(-3*time.Hour))}
	read.OptedOut.Add(ada)

	decided := plan(read)

	assert.Empty(t, decided.Ended, "its audience and its no are read when it is due")
}

func TestOffNobodyEntersAndEverySequenceHolds(t *testing.T) {
	off := scenarios.TestFlagWaiting()
	off.On = false
	read := facts(off)
	waiting(read, ada, item("s-1", now.Add(-10*24*time.Hour)))
	read.Running = []sequences.Sequence{running(bob, 0, now.Add(-10*24*time.Hour), now.Add(-10*24*time.Hour))}

	decided := plan(read)

	assert.Equal(t, rounds.Decisions{}, decided, "bob's audience no longer names it, and its step is overdue: it holds")
}

func TestTheVersionIsTheItemsAndTheSaleWhenItGoes(t *testing.T) {
	sale := sales.New(30, now.Add(5*24*time.Hour))
	for name, round := range map[string]struct {
		items []audiences.Item
		sale  *sales.Sale
		kind  scenarios.Kind
	}{
		"one flag":            {items: []audiences.Item{item("s-1", now.Add(-3*time.Hour))}, kind: scenarios.One},
		"two flags":           {items: []audiences.Item{item("s-2", now), item("s-1", now.Add(-3*time.Hour))}, kind: scenarios.Several},
		"one flag in a sale":  {items: []audiences.Item{item("s-1", now.Add(-3*time.Hour))}, sale: &sale, kind: scenarios.SaleOne},
		"two flags in a sale": {items: []audiences.Item{item("s-2", now), item("s-1", now.Add(-3*time.Hour))}, sale: &sale, kind: scenarios.SaleSeveral},
	} {
		t.Run(name, func(t *testing.T) {
			read := facts()
			read.Sale = round.sale
			waiting(read, ada, round.items...)
			read.Running = []sequences.Sequence{running(ada, 0, now.Add(-3*time.Hour), now.Add(-3*time.Hour))}

			decided := plan(read)

			require.Len(t, decided.Sends, 1)
			assert.Equal(t, round.kind, decided.Sends[0].Kind)
			assert.Len(t, decided.Sends[0].Items, len(round.items), "every item the audience names when it goes")
		})
	}
}

func itemIDs(items []audiences.Item) []audiences.ItemID {
	read := make([]audiences.ItemID, 0, len(items))
	for _, item := range items {
		read = append(read, item.ID())
	}
	return read
}
