package ban_history_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/antibotv1controller/list_bans_handler/bans_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/ban_history"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

const (
	account = "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"
	other   = "1c2d3e4f-0000-4000-8000-000000000001"
	scope   = "2001:db8:1:2::/64"
)

var now = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

func jury() *antibotv1.BanCause {
	return &antibotv1.BanCause{By: &antibotv1.BanCause_Jury{Jury: &antibotv1.JuryVerdict{
		ClickedBy: account, Ring: []string{account, other}, WarnedBefore: true, Clicks: 1541,
		Readings: []*antibotv1.WatchdogReading{{Watchdog: "rotator", Level: "suspect", Evidence: "rotation accounts=2"}},
	}}}
}

func operator(reason string) *antibotv1.BanCause {
	return &antibotv1.BanCause{By: &antibotv1.BanCause_Operator{Operator: &antibotv1.OperatorAct{
		OperatorAccountId: other, Client: "Claude", Reason: reason,
	}}}
}

func TestTheHistoryListsAScopeAndAnAccountTogetherNewestFirst(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	history := ban_history.NewPostgresProjection(db)
	ban := bans.Sentence{Offence: 1, Until: now.Add(24 * time.Hour)}

	require.NoError(t, history.Keep(t.Context(), bans.Entry{Caller: bans.Caller{Account: account}, At: now, Sentence: ban, Cause: jury()}))
	require.NoError(t, history.Keep(t.Context(), bans.Entry{Caller: bans.Caller{Scope: scope}, At: now, Sentence: ban, Cause: jury()}))
	require.NoError(t, history.Keep(t.Context(), bans.Entry{
		Caller: bans.Caller{Account: account}, At: now.Add(time.Hour), Lifted: true, Sentence: ban, Cause: operator("false positive"),
	}))
	require.NoError(t, history.Keep(t.Context(), bans.Entry{Caller: bans.Caller{Account: other}, At: now, Sentence: ban, Cause: jury()}))

	entries, err := bans_query.NewPostgresQuery(db).Bans(t.Context(), bans.Caller{Scope: scope, Account: account})
	require.NoError(t, err)

	require.Len(t, entries, 3)
	assert.Equal(t, antibotv1.BanChange_BAN_CHANGE_LIFTED, entries[0].GetChange())
	assert.Equal(t, account, entries[0].GetAccountId())
	assert.Equal(t, "false positive", entries[0].GetCause().GetOperator().GetReason())
	assert.Equal(t, "Claude", entries[0].GetCause().GetOperator().GetClient())
	assert.Equal(t, scope, entries[1].GetScope())
	assert.Equal(t, account, entries[2].GetAccountId())
	assert.Equal(t, uint32(1), entries[2].GetOffence())
	assert.Equal(t, now.Add(24*time.Hour), entries[2].GetUntil().AsTime())
	assert.Equal(t, []string{account, other}, entries[2].GetCause().GetJury().GetRing())
	assert.True(t, entries[2].GetCause().GetJury().GetWarnedBefore())
	assert.Equal(t, "rotation accounts=2", entries[2].GetCause().GetJury().GetReadings()[0].GetEvidence())
	assert.False(t, entries[2].GetImported())
}

func TestABanIsKeptWhileItRunsAndNinetyDaysAfterItEnds(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	history := ban_history.NewPostgresProjection(db)
	cutoff := now.Add(-90 * 24 * time.Hour)
	keep := func(key string, at time.Time, until time.Time, lifted bool) {
		require.NoError(t, history.Keep(t.Context(), bans.Entry{
			Caller: bans.Caller{Account: key}, At: at, Lifted: lifted, Sentence: bans.Sentence{Offence: 1, Until: until}, Cause: operator(""),
		}))
	}
	ended := "00000000-0000-4000-8000-0000000000e1"
	running := "00000000-0000-4000-8000-0000000000e2"
	lifted := "00000000-0000-4000-8000-0000000000e3"
	recent := "00000000-0000-4000-8000-0000000000e4"

	keep(ended, cutoff.Add(-48*time.Hour), cutoff.Add(-24*time.Hour), false)
	keep(running, cutoff.Add(-48*time.Hour), now.Add(100*365*24*time.Hour), false)
	keep(lifted, cutoff.Add(-48*time.Hour), now.Add(100*365*24*time.Hour), false)
	keep(lifted, cutoff.Add(-24*time.Hour), now.Add(100*365*24*time.Hour), true)
	keep(recent, now.Add(-48*time.Hour), now.Add(-24*time.Hour), false)

	deleted, err := history.DeleteBefore(t.Context(), cutoff)
	require.NoError(t, err)

	assert.Equal(t, int64(3), deleted)
	query := bans_query.NewPostgresQuery(db)
	for key, want := range map[string]int{ended: 0, running: 1, lifted: 0, recent: 1} {
		entries, err := query.Bans(t.Context(), bans.Caller{Account: key})
		require.NoError(t, err)
		assert.Len(t, entries, want, key)
	}
}

func TestADeletedAccountIsBlankedFromTheHistoryAndItsBansAreNoLongerListed(t *testing.T) {
	db := cppgtest.StartServer(t).OpenNewSchema(t, "antibot", migrations.FS)
	history := ban_history.NewPostgresProjection(db)
	ban := bans.Sentence{Offence: 1, Until: now.Add(24 * time.Hour)}
	require.NoError(t, history.Keep(t.Context(), bans.Entry{Caller: bans.Caller{Account: account}, At: now, Sentence: ban, Cause: jury()}))
	require.NoError(t, history.Keep(t.Context(), bans.Entry{Caller: bans.Caller{Scope: scope}, At: now, Sentence: ban, Cause: jury()}))
	require.NoError(t, history.Keep(t.Context(), bans.Entry{Caller: bans.Caller{Account: other}, At: now, Sentence: ban, Cause: jury()}))
	require.NoError(t, history.Keep(t.Context(), bans.Entry{
		Caller: bans.Caller{Scope: scope}, At: now.Add(time.Hour), Lifted: true, Sentence: ban, Cause: operator("false positive"),
	}))
	id, err := ban_history.AccountIDOf(account)
	require.NoError(t, err)

	require.NoError(t, history.Forget(t.Context(), id))
	operatorID, err := ban_history.AccountIDOf(other)
	require.NoError(t, err)
	require.NoError(t, history.Forget(t.Context(), operatorID))

	query := bans_query.NewPostgresQuery(db)
	own, err := query.Bans(t.Context(), bans.Caller{Account: account})
	require.NoError(t, err)
	assert.Empty(t, own)
	theirs, err := query.Bans(t.Context(), bans.Caller{Scope: scope})
	require.NoError(t, err)
	require.Len(t, theirs, 2)
	assert.Empty(t, theirs[0].GetCause().GetOperator().GetOperatorAccountId())
	assert.Equal(t, "false positive", theirs[0].GetCause().GetOperator().GetReason())
	verdict := theirs[1].GetCause().GetJury()
	assert.Empty(t, verdict.GetClickedBy())
	assert.Equal(t, []string{"", ""}, verdict.GetRing())
	assert.Equal(t, uint32(1541), verdict.GetClicks())
	assert.Equal(t, "rotation accounts=2", verdict.GetReadings()[0].GetEvidence())
	var rows int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT count(*) FROM ban_history`).Scan(&rows))
	assert.Equal(t, 4, rows)
}
