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

func running(t *testing.T) reverts.Revert {
	t.Helper()
	row := asked().TakeSnapshot()
	row.State = reverts.Running
	revert, err := row.Restore()
	require.NoError(t, err)
	return revert
}

func TestARevertWaitsThenRunsThenEndsWithItsCounts(t *testing.T) {
	counts := reverts.Counts{Touched: 40, Held: 31, Restored: 30, Shields: 12}

	done, err := running(t).Done(counts, at.Add(time.Minute))
	require.NoError(t, err)

	assert.Equal(t, reverts.Snapshot{
		ID: reverts.ID{15: 1}, Caller: ledger.Caller{Scope: "9.9.9.9"}, DryRun: true,
		By: reverts.OperatorOf(reverts.AccountID{15: 9}, "Claude"), State: reverts.Done,
		AskedAt: at, ChangedAt: at.Add(time.Minute), Counts: counts,
	}, done.TakeSnapshot())
}

func TestARevertTheServerStoppedWaitsAgainWithNothingCounted(t *testing.T) {
	taken := running(t)

	interrupted, err := taken.Interrupted(at.Add(time.Minute))
	require.NoError(t, err)

	assert.Equal(t, reverts.Waiting, interrupted.TakeSnapshot().State)
	assert.Equal(t, reverts.Counts{}, interrupted.TakeSnapshot().Counts)
}

func TestOnlyARevertThatRunsEnds(t *testing.T) {
	_, err := asked().Done(reverts.Counts{}, at)
	require.ErrorIs(t, err, reverts.ErrNotRunning)

	taken := running(t)
	failed, err := taken.Failed(reverts.Counts{Restored: 256}, at)
	require.NoError(t, err)
	assert.Equal(t, reverts.Counts{Restored: 256}, failed.TakeSnapshot().Counts, "what it gave back before the error")

	_, err = failed.Interrupted(at)
	require.ErrorIs(t, err, reverts.ErrNotRunning)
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
