package cheating_cases_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func frozenCase(id string, capture cheating_cases.Capture, frozenAt time.Time) cheating_cases.Case {
	reportID, err := cheating_cases.ReportIDOf(id)
	if err != nil {
		panic(err)
	}
	return cheating_cases.Case{
		Report:   cheating_cases.Report{ID: reportID, Reporter: neighbor, Reported: reported, Text: "a bot", At: at},
		FrozenAt: frozenAt, Capture: capture, Since: at.Add(-72 * time.Hour), Until: at,
		Accounts: []cheating_cases.Account{
			{Label: "A1", Account: reported, Reported: true, Takes: []cheating_cases.Take{{At: at, Tile: 1, Flag: "fr", Scope: "S1"}}},
			{Label: "A2", Account: sibling, MadeAt: at.Add(-time.Hour)},
		},
	}
}

func TestTheProjectionKeepsACaseOnce(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	projection := cheating_cases.NewPostgresProjection(db)
	first := frozenCase("00000000-0000-4000-8000-0000000000f1", cheating_cases.AtReport, at)

	require.NoError(t, projection.Keep(t.Context(), first))
	again := first
	again.Report.Text = "something else"
	again.Accounts = nil
	require.NoError(t, projection.Keep(t.Context(), again))

	frozen, err := projection.Frozen(t.Context(), first.Report.ID)
	require.NoError(t, err)
	assert.True(t, frozen)
	var text string
	var accounts int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT text, (SELECT count(*) FROM cheating_case_accounts) FROM cheating_cases`).Scan(&text, &accounts))
	assert.Equal(t, "a bot", text)
	assert.Equal(t, 2, accounts)
}

func TestTheCapCountsOnlyTheRecentCapturesAtReport(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	projection := cheating_cases.NewPostgresProjection(db)
	require.NoError(t, projection.Keep(t.Context(), frozenCase("00000000-0000-4000-8000-0000000000f1", cheating_cases.AtReport, at)))
	require.NoError(t, projection.Keep(t.Context(),
		frozenCase("00000000-0000-4000-8000-0000000000f2", cheating_cases.AtReport, at.Add(-2*time.Hour))))
	require.NoError(t, projection.Keep(t.Context(), frozenCase("00000000-0000-4000-8000-0000000000f3", cheating_cases.Backfill, at)))

	captured, err := projection.FrozenAtReportSince(t.Context(), at.Add(-time.Hour))

	require.NoError(t, err)
	assert.Equal(t, 1, captured)
}

func TestAForgottenAccountLeavesTheCaseButNotItsID(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	projection := cheating_cases.NewPostgresProjection(db)
	require.NoError(t, projection.Keep(t.Context(), frozenCase("00000000-0000-4000-8000-0000000000f1", cheating_cases.AtReport, at)))

	require.NoError(t, projection.Forget(t.Context(), neighbor))
	require.NoError(t, projection.Forget(t.Context(), sibling))

	var reporters, named, rows int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `
		SELECT (SELECT count(reporter) FROM cheating_cases), (SELECT count(account) FROM cheating_case_accounts),
			(SELECT count(*) FROM cheating_case_accounts)`).Scan(&reporters, &named, &rows))
	assert.Zero(t, reporters)
	assert.Equal(t, 1, named)
	assert.Equal(t, 2, rows)
}
