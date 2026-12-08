package match_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
)

var (
	second = match.Player{Guest: "guest-2", Name: "Guest 2"}
	third  = match.Player{Guest: "guest-3", Name: "Guest 3"}
)

func TestAGuestJoinsItsFlagsNationOrANewOne(t *testing.T) {
	m := newMatch(t, smallGround(t))

	require.NoError(t, m.Join(second, "fr", start.Add(time.Second)))
	require.NoError(t, m.Join(third, "jp", start.Add(2*time.Second)))

	snapshot := m.Snapshot()
	require.Len(t, snapshot.Nations, 2)
	assert.Equal(t, []int{0, 0, 1}, nationsOf(snapshot))
	assert.Equal(t, 3, m.Humans())
	assert.Equal(t, start.Add(time.Minute), snapshot.CountdownEnds)
}

func TestAFullNationTakesNoMoreGuests(t *testing.T) {
	m := newMatch(t, smallGround(t))
	require.NoError(t, m.Join(second, "fr", start))
	require.NoError(t, m.Join(third, "fr", start))

	err := m.Join(match.Player{Guest: "guest-4", Name: "Guest 4"}, "fr", start)

	require.ErrorIs(t, err, match.ErrFlagFull)
	assert.False(t, m.Fits("fr"))
	assert.True(t, m.Fits("jp"))
}

func TestAGuestSeatedAlreadyDoesNotJoinAgain(t *testing.T) {
	m := newMatch(t, smallGround(t))

	require.ErrorIs(t, m.Join(host, "jp", start), match.ErrSeated)
}

func TestALeavingGuestTakesItsNationWhenItWasTheLast(t *testing.T) {
	m := newMatch(t, smallGround(t))
	require.NoError(t, m.Join(second, "jp", start))
	require.NoError(t, m.Join(third, "br", start))

	require.NoError(t, m.Leave(second.Guest))

	snapshot := m.Snapshot()
	assert.Equal(t, []string{"fr", "br"}, flagsOf(snapshot))
	assert.Equal(t, []int{0, 1}, nationsOf(snapshot))
	assert.Equal(t, 1, m.SeatOf(third.Guest))
}

func TestAFlagChangeMovesTheSeat(t *testing.T) {
	m := newMatch(t, smallGround(t))
	require.NoError(t, m.Join(second, "jp", start))

	require.NoError(t, m.ChangeFlag(host.Guest, "jp", start))

	snapshot := m.Snapshot()
	assert.Equal(t, []string{"jp"}, flagsOf(snapshot))
	assert.Equal(t, []int{0, 0}, nationsOf(snapshot))
}

func TestARefusedFlagChangeLeavesTheSeatWhereItWas(t *testing.T) {
	m := newMatch(t, smallGround(t))
	require.NoError(t, m.Join(second, "jp", start))
	require.NoError(t, m.Join(third, "jp", start))
	require.NoError(t, m.Join(match.Player{Guest: "guest-4", Name: "Guest 4"}, "jp", start))
	before := m.Snapshot()

	require.ErrorIs(t, m.ChangeFlag(host.Guest, "jp", start), match.ErrFlagFull)

	assert.Equal(t, before, m.Snapshot())
}

func TestNobodyJoinsOnceTheMatchStarted(t *testing.T) {
	m, _ := started(t, smallGround(t))

	require.ErrorIs(t, m.Join(second, "fr", start.Add(2*time.Minute)), match.ErrStarted)
	require.ErrorIs(t, m.ChangeFlag(host.Guest, "jp", start.Add(2*time.Minute)), match.ErrStarted)
}

func TestTheGuestsNationsPlayAndTheBotsFillTheRest(t *testing.T) {
	g := smallGround(t)
	m := newMatch(t, g)
	require.NoError(t, m.Join(second, "jp", start))

	moment := m.Tick(start.Add(time.Minute), seeded())

	require.True(t, moment.Started)
	snapshot := m.Snapshot()
	require.Len(t, snapshot.Nations, 4)
	assert.Equal(t, []string{"fr", "jp"}, flagsOf(snapshot)[:2])
	assert.Len(t, snapshot.Seats, 12)
	assert.Equal(t, 2, m.Humans())
}

func TestALobbyOfSeveralGuestsRestores(t *testing.T) {
	g := smallGround(t)
	m := newMatch(t, g)
	require.NoError(t, m.Join(second, "jp", start))
	require.NoError(t, m.Join(third, "jp", start))
	kept := m.Kept(start.Add(10 * time.Second))

	restored, err := kept.Restore(g, start.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, m.Snapshot().Seats, restored.Snapshot().Seats)
	assert.Equal(t, m.Snapshot().Nations, restored.Snapshot().Nations)
	assert.True(t, restored.Fits("jp"))
}

func nationsOf(snapshot match.Snapshot) []int {
	nations := make([]int, len(snapshot.Seats))
	for i, seat := range snapshot.Seats {
		nations[i] = seat.Nation
	}
	return nations
}

func flagsOf(snapshot match.Snapshot) []string {
	flags := make([]string, len(snapshot.Nations))
	for i, nation := range snapshot.Nations {
		flags[i] = string(nation.Flag)
	}
	return flags
}
