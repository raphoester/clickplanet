package cheating_cases_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
)

var (
	at       = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	reported = account("00000000-0000-4000-8000-00000000000a")
	sibling  = account("00000000-0000-4000-8000-00000000000b")
	neighbor = account("00000000-0000-4000-8000-00000000000c")
)

func account(id string) cheating_cases.AccountID {
	parsed, err := cheating_cases.AccountIDOf(id)
	if err != nil {
		panic(err)
	}
	return parsed
}

func report() cheating_cases.Report {
	id, err := cheating_cases.ReportIDOf("00000000-0000-4000-8000-0000000000f1")
	if err != nil {
		panic(err)
	}
	return cheating_cases.Report{ID: id, Reporter: neighbor, Reported: reported, Text: "a bot", At: at}
}

func TestFreezeNamesTheReportedAccountAndItsScopesFirst(t *testing.T) {
	ledger := cheating_cases.Ledger{Since: at.Add(-72 * time.Hour), Until: at, Takes: []cheating_cases.LedgerTake{
		{Account: sibling, At: at.Add(-3 * time.Minute), Tile: 1, Flag: "fr", Scope: "198.51.100.7", Board: "earth"},
		{Account: reported, At: at.Add(-2 * time.Minute), Tile: 2, Flag: "fr", Scope: "203.0.113.9"},
		{Account: reported, At: at.Add(-time.Minute), Tile: 3, Flag: "de", Scope: "198.51.100.7"},
	}}

	frozen := cheating_cases.Freeze(report(), ledger, map[cheating_cases.AccountID]time.Time{sibling: at.Add(-time.Hour)},
		cheating_cases.AtReport, at)

	require.Len(t, frozen.Accounts, 2)
	assert.Equal(t, cheating_cases.Account{Label: "A1", Account: reported, Reported: true, Takes: []cheating_cases.Take{
		{At: at.Add(-2 * time.Minute), Tile: 2, Flag: "fr", Scope: "S1"},
		{At: at.Add(-time.Minute), Tile: 3, Flag: "de", Scope: "S2"},
	}}, frozen.Accounts[0])
	assert.Equal(t, cheating_cases.Account{Label: "A2", Account: sibling, MadeAt: at.Add(-time.Hour), Takes: []cheating_cases.Take{
		{At: at.Add(-3 * time.Minute), Tile: 1, Flag: "fr", Scope: "S2", Board: "earth"},
	}}, frozen.Accounts[1])
	assert.Equal(t, 3, frozen.Takes())
	assert.Equal(t, at, frozen.FrozenAt)
	assert.Equal(t, cheating_cases.AtReport, frozen.Capture)
}

func TestFreezeKeepsTheReportedAccountWithNoTakes(t *testing.T) {
	frozen := cheating_cases.Freeze(report(), cheating_cases.Ledger{Since: at.Add(-time.Hour), Until: at}, nil,
		cheating_cases.Backfill, at)

	assert.Equal(t, []cheating_cases.Account{{Label: "A1", Account: reported, Reported: true}}, frozen.Accounts)
}

func TestFreezeOrdersTenAccountsByNumber(t *testing.T) {
	ledger := cheating_cases.Ledger{Until: at}
	for i := range 11 {
		ledger.Takes = append(ledger.Takes, cheating_cases.LedgerTake{
			Account: account(fmt.Sprintf("00000000-0000-4000-8000-0000000001%02d", i)), At: at.Add(time.Duration(i) * time.Second),
			Scope: "2001:db8::/64",
		})
	}

	frozen := cheating_cases.Freeze(report(), ledger, nil, cheating_cases.AtReport, at)

	labels := make([]string, 0, len(frozen.Accounts))
	for _, account := range frozen.Accounts {
		labels = append(labels, account.Label)
	}
	assert.Equal(t, []string{"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9", "A10", "A11", "A12"}, labels)
}

func TestTheKeptTakesReadBackToTheSecond(t *testing.T) {
	takes := []cheating_cases.Take{
		{At: at.Add(1500 * time.Millisecond), Tile: 7, Flag: "fr", Scope: "S1", Board: "earth"},
		{At: at.Add(time.Minute), Tile: 4_000_000, Flag: "", Scope: "S2"},
	}

	encoded, err := cheating_cases.EncodedTakes(takes)
	require.NoError(t, err)
	decoded, err := cheating_cases.DecodedTakes(encoded)
	require.NoError(t, err)

	assert.Equal(t, []cheating_cases.Take{
		{At: at.Add(time.Second), Tile: 7, Flag: "fr", Scope: "S1", Board: "earth"},
		{At: at.Add(time.Minute), Tile: 4_000_000, Scope: "S2"},
	}, decoded)
}

func TestNoTakesReadBackAsNone(t *testing.T) {
	encoded, err := cheating_cases.EncodedTakes(nil)
	require.NoError(t, err)
	decoded, err := cheating_cases.DecodedTakes(encoded)
	require.NoError(t, err)

	assert.Empty(t, decoded)
}

func TestReportOfRefusesAMissingPart(t *testing.T) {
	id, by, about := "00000000-0000-4000-8000-0000000000f1", reported.String(), sibling.String()
	when := timestamppb.New(at)

	_, err := cheating_cases.ReportOf("", by, about, "", when)
	require.ErrorIs(t, err, cheating_cases.ErrInvalidReport)
	_, err = cheating_cases.ReportOf(id, "", about, "", when)
	require.ErrorIs(t, err, cheating_cases.ErrInvalidAccount)
	_, err = cheating_cases.ReportOf(id, by, "00000000-0000-0000-0000-000000000000", "", when)
	require.ErrorIs(t, err, cheating_cases.ErrInvalidAccount)
	_, err = cheating_cases.ReportOf(id, by, about, "", nil)
	require.ErrorIs(t, err, cheating_cases.ErrNoTime)

	got, err := cheating_cases.ReportOf(id, by, about, "a bot", when)
	require.NoError(t, err)
	assert.Equal(t, cheating_cases.Report{ID: got.ID, Reporter: reported, Reported: sibling, Text: "a bot", At: at}, got)
}

func TestTheCapCountsSixAnHourByDefault(t *testing.T) {
	assert.False(t, cheating_cases.Config{}.Full(5))
	assert.True(t, cheating_cases.Config{}.Full(6))
	assert.False(t, cheating_cases.Config{CapturesPerHour: 10}.Full(9))
	require.NoError(t, cheating_cases.Config{}.Validate())
	require.ErrorIs(t, cheating_cases.Config{CapturesPerHour: -1}.Validate(), cheating_cases.ErrNegativeCap)
}

func TestAReportToldAfterAnHourIsLate(t *testing.T) {
	assert.False(t, cheating_cases.Late(report(), at.Add(time.Hour)))
	assert.True(t, cheating_cases.Late(report(), at.Add(time.Hour+time.Second)))
}
