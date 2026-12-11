package freeze_case_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases/usecases/freeze_case_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now      = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	reported = account("00000000-0000-4000-8000-00000000000a")
	sibling  = account("00000000-0000-4000-8000-00000000000b")
	reporter = account("00000000-0000-4000-8000-00000000000c")
)

func account(id string) cheating_cases.AccountID {
	parsed, err := cheating_cases.AccountIDOf(id)
	if err != nil {
		panic(err)
	}
	return parsed
}

func report(at time.Time) cheating_cases.Report {
	id, err := cheating_cases.ReportIDOf("00000000-0000-4000-8000-0000000000f1")
	if err != nil {
		panic(err)
	}
	return cheating_cases.Report{ID: id, Reporter: reporter, Reported: reported, Text: "a bot", At: at}
}

type fakeCases struct {
	kept       []cheating_cases.Case
	atReport   int
	countSince time.Time
}

func (f *fakeCases) Frozen(_ context.Context, report cheating_cases.ReportID) (bool, error) {
	for _, kept := range f.kept {
		if kept.Report.ID == report {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeCases) FrozenAtReportSince(_ context.Context, since time.Time) (int, error) {
	f.countSince = since
	return f.atReport, nil
}

func (f *fakeCases) Keep(_ context.Context, frozen cheating_cases.Case) error {
	f.kept = append(f.kept, frozen)
	return nil
}

type fakeLedger struct {
	reads int
}

func (f *fakeLedger) SharedScopeTakes(_ context.Context, account cheating_cases.AccountID) (cheating_cases.Ledger, error) {
	f.reads++
	return cheating_cases.Ledger{Since: now.Add(-72 * time.Hour), Until: now, Takes: []cheating_cases.LedgerTake{
		{Account: account, At: now.Add(-2 * time.Minute), Tile: 1, Flag: "fr", Scope: "192.0.2.1"},
		{Account: sibling, At: now.Add(-time.Minute), Tile: 2, Flag: "fr", Scope: "192.0.2.1"},
	}}, nil
}

type fakeAccounts struct {
	asked []cheating_cases.AccountID
}

func (f *fakeAccounts) MadeAt(_ context.Context, accounts []cheating_cases.AccountID) (map[cheating_cases.AccountID]time.Time, error) {
	f.asked = accounts
	return map[cheating_cases.AccountID]time.Time{sibling: now.Add(-time.Hour)}, nil
}

type fixture struct {
	cases    *fakeCases
	ledger   *fakeLedger
	accounts *fakeAccounts
	useCase  *freeze_case_usecase.UseCase
}

func newFixture() fixture {
	f := fixture{cases: &fakeCases{}, ledger: &fakeLedger{}, accounts: &fakeAccounts{}}
	f.useCase = freeze_case_usecase.New(f.cases, f.ledger, f.accounts, cheating_cases.Config{}, cptime.NewFixedClock(now))
	return f
}

func TestAReportFreezesItsRing(t *testing.T) {
	f := newFixture()

	out, err := f.useCase.Execute(t.Context(), freeze_case_usecase.In{Report: report(now), Capture: cheating_cases.AtReport})

	require.NoError(t, err)
	assert.Equal(t, freeze_case_usecase.Out{Outcome: freeze_case_usecase.Frozen, Accounts: 2, Takes: 2}, out)
	assert.Equal(t, []cheating_cases.AccountID{reported, sibling}, f.accounts.asked)
	require.Len(t, f.cases.kept, 1)
	kept := f.cases.kept[0]
	assert.Equal(t, now, kept.FrozenAt)
	assert.Equal(t, cheating_cases.AtReport, kept.Capture)
	assert.Equal(t, now.Add(-time.Hour), kept.Accounts[1].MadeAt)
	assert.Equal(t, now.Add(-time.Hour), f.cases.countSince)
}

func TestAReportFrozenAlreadyReadsNothing(t *testing.T) {
	f := newFixture()
	_, err := f.useCase.Execute(t.Context(), freeze_case_usecase.In{Report: report(now), Capture: cheating_cases.AtReport})
	require.NoError(t, err)

	out, err := f.useCase.Execute(t.Context(), freeze_case_usecase.In{Report: report(now), Capture: cheating_cases.AtReport})

	require.NoError(t, err)
	assert.Equal(t, freeze_case_usecase.Out{Outcome: freeze_case_usecase.AlreadyFrozen}, out)
	assert.Equal(t, 1, f.ledger.reads)
	assert.Len(t, f.cases.kept, 1)
}

func TestAReportOverTheCapReadsNothing(t *testing.T) {
	f := newFixture()
	f.cases.atReport = 6

	out, err := f.useCase.Execute(t.Context(), freeze_case_usecase.In{Report: report(now), Capture: cheating_cases.AtReport})

	require.NoError(t, err)
	assert.Equal(t, freeze_case_usecase.Out{Outcome: freeze_case_usecase.OverCap}, out)
	assert.Zero(t, f.ledger.reads)
	assert.Empty(t, f.cases.kept)
}

func TestAReportToldLateIsLeftToTheBackfill(t *testing.T) {
	f := newFixture()

	out, err := f.useCase.Execute(t.Context(), freeze_case_usecase.In{
		Report: report(now.Add(-2 * time.Hour)), Capture: cheating_cases.AtReport,
	})

	require.NoError(t, err)
	assert.Equal(t, freeze_case_usecase.Out{Outcome: freeze_case_usecase.TooLate}, out)
	assert.Zero(t, f.ledger.reads)
}

func TestTheBackfillIgnoresTheCapAndTheAge(t *testing.T) {
	f := newFixture()
	f.cases.atReport = 6

	out, err := f.useCase.Execute(t.Context(), freeze_case_usecase.In{
		Report: report(now.Add(-48 * time.Hour)), Capture: cheating_cases.Backfill,
	})

	require.NoError(t, err)
	assert.Equal(t, freeze_case_usecase.Frozen, out.Outcome)
	require.Len(t, f.cases.kept, 1)
	assert.Equal(t, cheating_cases.Backfill, f.cases.kept[0].Capture)
}

func TestADryRunKeepsNothing(t *testing.T) {
	f := newFixture()

	out, err := f.useCase.Execute(t.Context(), freeze_case_usecase.In{
		Report: report(now), Capture: cheating_cases.Backfill, DryRun: true,
	})

	require.NoError(t, err)
	assert.Equal(t, freeze_case_usecase.Out{Outcome: freeze_case_usecase.WouldFreeze, Accounts: 2, Takes: 2}, out)
	assert.Empty(t, f.cases.kept)
}
