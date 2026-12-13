package stakes_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

var (
	at      = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	stakeID = stakes.ID(uuid.MustParse("6a1b9c2e-1a2b-4c3d-8e9f-0a1b2c3d4e31"))
)

func TestABetIsAtMostAThousandTiles(t *testing.T) {
	open := stakes.Opened(stakeID, at)

	require.NoError(t, open.CheckBet(ana, 1, 0))
	require.NoError(t, open.CheckBet(ana, 1, stakes.MostTiles))
	require.ErrorIs(t, open.CheckBet(ana, 1, stakes.MostTiles+1), stakes.ErrInvalid)
	require.ErrorIs(t, open.CheckBet(ana, 0, 1), stakes.ErrInvalid)
}

func TestAClosedStakeTakesNoBet(t *testing.T) {
	released, err := stakes.Opened(stakeID, at).Released(at)
	require.NoError(t, err)

	require.ErrorIs(t, released.CheckBet(ana, 1, 1), stakes.ErrClosed)
}

func TestAReleaseIsKeptOnceAndASettledStakeIsNotReleased(t *testing.T) {
	released, err := stakes.Opened(stakeID, at).Released(at)
	require.NoError(t, err)
	again, err := released.Released(at.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, released, again)

	settled, err := stakes.Opened(stakeID, at).Settled("fr", 3, at)
	require.NoError(t, err)
	_, err = settled.Released(at)
	require.ErrorIs(t, err, stakes.ErrClosed)
	_, err = released.Settled("fr", 3, at)
	require.ErrorIs(t, err, stakes.ErrClosed)
}

func TestAVoidClosesAnOpenStakeAlone(t *testing.T) {
	voided := stakes.Opened(stakeID, at).Voided(at)
	assert.Equal(t, stakes.Voided, voided.TakeSnapshot().State)

	settled, err := stakes.Opened(stakeID, at).Settled("fr", 3, at)
	require.NoError(t, err)
	assert.Equal(t, stakes.Settled, settled.Voided(at).TakeSnapshot().State)
}

func TestAStakeKeepsTheBetOfEachAccount(t *testing.T) {
	stake := stakes.Opened(stakeID, at).Placed(stakes.Bet{Account: ana, Epicentre: 4, Tiles: []uint32{4, 5}}, at)

	bet, placed := stake.Kept(ana)
	require.True(t, placed)
	assert.Equal(t, []uint32{4, 5}, bet.Tiles)
	_, placed = stake.Kept(bob)
	assert.False(t, placed)
}

func TestASnapshotThatBreaksAStakesRuleIsNotRestored(t *testing.T) {
	for name, snapshot := range map[string]stakes.Snapshot{
		"no id":               {State: stakes.Open},
		"no state":            {ID: stakeID},
		"settled with no one": {ID: stakeID, State: stakes.Settled},
		"open with a winner":  {ID: stakeID, State: stakes.Open, Winner: "fr"},
		"a bet with no one":   {ID: stakeID, State: stakes.Open, Bets: []stakes.Bet{{Epicentre: 1}}},
	} {
		_, err := snapshot.Restore()
		require.ErrorIs(t, err, stakes.ErrInvalid, name)
	}
}
