package reverts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
)

var at = time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)

func asked() reverts.Revert {
	return reverts.Asked(reverts.ID{15: 1}, ledger.Caller{Scope: "9.9.9.9"}, true,
		reverts.OperatorOf(reverts.AccountID{15: 9}, "Claude"), at)
}

func TestARevertWaitsThenRunsThenEndsWithItsCounts(t *testing.T) {
	counts := reverts.Counts{Touched: 40, Held: 31, Restored: 30, Shields: 12}

	taken, err := asked().Taken(at.Add(time.Second))
	require.NoError(t, err)
	assert.True(t, taken.Running())
	done, err := taken.Done(counts, at.Add(time.Minute))
	require.NoError(t, err)

	assert.Equal(t, reverts.Snapshot{
		ID: reverts.ID{15: 1}, Caller: ledger.Caller{Scope: "9.9.9.9"}, DryRun: true,
		By: reverts.OperatorOf(reverts.AccountID{15: 9}, "Claude"), State: reverts.Done,
		AskedAt: at, ChangedAt: at.Add(time.Minute), Counts: counts,
	}, done.TakeSnapshot())
}

func TestARevertTakenAgainWhileItRanIsStoppedForGood(t *testing.T) {
	taken, err := asked().Taken(at)
	require.NoError(t, err)

	again, err := taken.Taken(at.Add(time.Hour))
	require.NoError(t, err)

	assert.False(t, again.Running(), "the server that ran it died: it may be what killed it")
	assert.Equal(t, reverts.Stopped, again.TakeSnapshot().State)
	_, err = again.Taken(at.Add(2 * time.Hour))
	require.ErrorIs(t, err, reverts.ErrNotWaiting)
}

func TestARevertTheServerStoppedWaitsAgainWithNothingCounted(t *testing.T) {
	taken, err := asked().Taken(at)
	require.NoError(t, err)

	interrupted, err := taken.Interrupted(at.Add(time.Minute))
	require.NoError(t, err)

	assert.Equal(t, reverts.Waiting, interrupted.TakeSnapshot().State)
	assert.Equal(t, reverts.Counts{}, interrupted.TakeSnapshot().Counts)
	_, err = interrupted.Taken(at.Add(time.Hour))
	require.NoError(t, err, "the next boot runs it from the start")
}

func TestOnlyARevertThatRunsEnds(t *testing.T) {
	_, err := asked().Done(reverts.Counts{}, at)
	require.ErrorIs(t, err, reverts.ErrNotRunning)

	taken, err := asked().Taken(at)
	require.NoError(t, err)
	failed, err := taken.Failed(reverts.Counts{Restored: 256}, at)
	require.NoError(t, err)
	assert.Equal(t, reverts.Counts{Restored: 256}, failed.TakeSnapshot().Counts, "what it gave back before the error")

	_, err = failed.Interrupted(at)
	require.ErrorIs(t, err, reverts.ErrNotRunning)
	_, err = failed.Taken(at)
	require.ErrorIs(t, err, reverts.ErrNotWaiting)
}

func TestASnapshotRestoresOnlyAKeptRevert(t *testing.T) {
	kept := asked().TakeSnapshot()
	restored, err := kept.Restore()
	require.NoError(t, err)
	assert.Equal(t, kept, restored.TakeSnapshot())

	nobody := kept
	nobody.Caller = ledger.Caller{}
	_, err = nobody.Restore()
	require.NoError(t, err, "a revert names nobody once its account is deleted")

	both := kept
	both.Caller.Account = "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"
	_, err = both.Restore()
	require.Error(t, err)

	unknown := kept
	unknown.State = "lost"
	_, err = unknown.Restore()
	require.Error(t, err)
}
