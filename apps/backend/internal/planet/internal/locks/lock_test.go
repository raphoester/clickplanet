package locks_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/locks"
)

var (
	at     = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	lockID = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e31"))
	other  = locks.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e32"))
	ana    = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e31"))
	bob    = locks.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e32"))
)

func TestALockHoldsOneToAThousandTiles(t *testing.T) {
	require.NoError(t, locks.CheckTiles([]uint32{1}))
	require.NoError(t, locks.CheckTiles(make([]uint32, locks.MostTiles)))
	require.ErrorIs(t, locks.CheckTiles(nil), locks.ErrInvalid)
	require.ErrorIs(t, locks.CheckTiles(make([]uint32, locks.MostTiles+1)), locks.ErrInvalid)
}

func TestALockIsTakenAgainByItsHolderAloneAndNeverOnceFreed(t *testing.T) {
	lock := locks.Taken(lockID, ana, at)

	require.NoError(t, lock.CheckTake(ana))
	require.ErrorIs(t, lock.CheckTake(bob), locks.ErrOtherHolder)
	require.ErrorIs(t, lock.Freed(at).CheckTake(ana), locks.ErrFreed)
	require.ErrorIs(t, locks.FreedUnseen(lockID, at).CheckTake(ana), locks.ErrFreed, "an unlock that came first")
}

func TestAFreeIsKeptOnce(t *testing.T) {
	freed := locks.Taken(lockID, ana, at).Freed(at)

	assert.Equal(t, freed, freed.Freed(at.Add(time.Hour)))
	require.ErrorIs(t, freed.CheckOpen(), locks.ErrFreed)
	require.NoError(t, locks.Taken(lockID, ana, at).CheckOpen())
}

func TestATransferNamesEachLockOnceAndGivesEachTileToSomeone(t *testing.T) {
	item := clicks.Handover{Tile: 1, To: bob, Country: "de"}

	require.NoError(t, locks.CheckTransfer([]locks.ID{lockID, other}, []clicks.Handover{item}))
	require.NoError(t, locks.CheckTransfer([]locks.ID{lockID}, nil), "a transfer may only free its locks")
	require.ErrorIs(t, locks.CheckTransfer(nil, []clicks.Handover{item}), locks.ErrInvalid)
	require.ErrorIs(t, locks.CheckTransfer([]locks.ID{lockID, lockID}, []clicks.Handover{item}), locks.ErrInvalid)
	require.ErrorIs(t, locks.CheckTransfer([]locks.ID{lockID}, []clicks.Handover{{Tile: 1, Country: "de"}}), locks.ErrInvalid)
	require.ErrorIs(t, locks.CheckTransfer([]locks.ID{lockID}, []clicks.Handover{{Tile: 1, To: bob}}), locks.ErrInvalid)
}

func TestASnapshotThatBreaksALocksRuleIsNotRestored(t *testing.T) {
	for name, snapshot := range map[string]locks.Snapshot{
		"no id":              {Holder: ana},
		"open with no one":   {ID: lockID},
		"freed with no time": {ID: lockID, Holder: ana, Freed: true},
		"open with a time":   {ID: lockID, Holder: ana, FreedAt: at},
	} {
		_, err := snapshot.Restore()
		require.ErrorIs(t, err, locks.ErrInvalid, name)
	}
}
