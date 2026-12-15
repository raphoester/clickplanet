package moves_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/moves"
)

func TestAnAvailableDecisionSpendsAMoveThatLandsByAMinuteAfterTheClose(t *testing.T) {
	account := moves.AccountID{15: 1}
	decided := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	closes := decided.Add(4 * time.Hour)
	decision := moves.Status{
		State: moves.Available, DecidedAt: decided, ClosesAt: closes, Window: moves.Window{Season: "s2", DayEndsAt: closes.Add(time.Hour)},
	}

	move, err := decision.Spent(account, "pl", "203.0.113.7")

	require.NoError(t, err)
	until := closes.Add(time.Minute)
	assert.Equal(t, moves.Snapshot{
		Account: account, Season: "s2", Flag: "pl", Scope: "203.0.113.7", At: decided, Until: until, Progress: moves.Pending,
	}, move.TakeSnapshot())
	assert.False(t, move.Overdue(until.Add(-time.Nanosecond)))
	assert.True(t, move.Overdue(until))
	assert.Equal(t, decided.Add(moves.AnswerTime+time.Second), move.StalePlaysBefore(), "the answer commits within its time, or just after")
	assert.Equal(t, allegiances.Snapshot{Flag: "pl", ChangedAt: decided},
		move.Pledged(allegiances.Snapshot{Flag: "se"}.Restore()).TakeSnapshot())
	for _, ended := range []moves.Move{move.Applied(), move.Dropped()} {
		assert.Empty(t, ended.TakeSnapshot().Scope, "the address goes with the wait")
	}
	assert.Equal(t, moves.Applied, move.Applied().TakeSnapshot().Progress)
	assert.Equal(t, moves.Dropped, move.Dropped().TakeSnapshot().Progress)
}

func TestOnlyAnAvailableDecisionWithAClosingTimeSpends(t *testing.T) {
	at := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	for _, decision := range []moves.Status{
		{State: moves.Paused, ClosesAt: at},
		{State: moves.Used, ClosesAt: at},
		{State: moves.Empty, ClosesAt: at},
		{State: moves.Available},
	} {
		decision.DecidedAt, decision.Window = at, moves.Window{Season: "s", DayEndsAt: at.Add(time.Hour)}

		_, err := decision.Spent(moves.AccountID{15: 1}, "pl", "")

		require.ErrorIs(t, err, moves.ErrUnavailable)
	}
}

func TestAMoveIsRestoredOnlyWhole(t *testing.T) {
	at := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	whole := moves.Snapshot{Account: moves.AccountID{15: 1}, Season: "s", Flag: "pl", At: at, Until: at.Add(time.Hour), Progress: moves.Pending}
	_, err := whole.Restore()
	require.NoError(t, err)
	for name, broken := range map[string]func(*moves.Snapshot){
		"no account":          func(s *moves.Snapshot) { s.Account = moves.AccountID{} },
		"no season":           func(s *moves.Snapshot) { s.Season = "" },
		"no flag":             func(s *moves.Snapshot) { s.Flag = "" },
		"no time":             func(s *moves.Snapshot) { s.At = time.Time{} },
		"waits with no end":   func(s *moves.Snapshot) { s.Until = time.Time{} },
		"an unknown progress": func(s *moves.Snapshot) { s.Progress = "lost" },
	} {
		snapshot := whole
		broken(&snapshot)

		_, err := snapshot.Restore()

		require.ErrorIs(t, err, moves.ErrInvalidMove, name)
	}
	applied := whole
	applied.Until, applied.Progress = time.Time{}, moves.Applied
	_, err = applied.Restore()
	require.NoError(t, err, "a move applied before moves waited has no day end")
}
