package match_test

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
)

var end = start.Add(11 * time.Minute)

func ended(t *testing.T, g *ground.Ground) *match.Match {
	t.Helper()
	m, random := started(t, g)
	at := start.Add(time.Minute)
	for range 100 {
		at = at.Add(300 * time.Millisecond)
		m.Tick(at, random)
		_, _ = click(m, host.Guest, reachable(g, m.Snapshot().Owners, 1), at)
	}
	require.True(t, m.Tick(end, random).Ended)
	return m
}

func TestTheNextMatchPlaysInTheSameRoomOnAFreshMap(t *testing.T) {
	m := ended(t, boardGround(t))

	next, err := m.Next(match.ID(uuid.New()), host, end)

	require.NoError(t, err)
	assert.False(t, m.IsRematch())
	assert.True(t, next.IsRematch())
	assert.Equal(t, m.ID(), next.Room())
	assert.NotEqual(t, m.ID(), next.ID())
	snapshot := next.Snapshot()
	assert.Equal(t, match.Countdown, snapshot.Phase)
	assert.Equal(t, end.Add(20*time.Second), snapshot.CountdownEnds)
	assert.Equal(t, []string{"fr"}, flagsOf(snapshot))
	assert.Len(t, snapshot.Seats, 1)
	assert.False(t, slices.ContainsFunc(snapshot.Owners, func(owner match.Owner) bool { return owner != 0 }))
	assert.Equal(t, m.Rules().Length, next.Rules().Length)
	assert.Equal(t, m.Room(), next.Summary().ID)
}

func TestOnlyASeatOfAMatchThatEndedOpensItsNext(t *testing.T) {
	g := boardGround(t)
	playing, _ := started(t, g)
	_, err := playing.Next(match.ID(uuid.New()), host, end)
	require.ErrorIs(t, err, match.ErrNotEnded)

	_, err = ended(t, g).Next(match.ID(uuid.New()), match.Player{Guest: "guest-2", Name: "Guest 2000"}, end)
	require.ErrorIs(t, err, match.ErrNotSeated)
}

func TestARenameReachesASeatOnlyWhileTheRoomCountsDown(t *testing.T) {
	g := boardGround(t)
	m := newMatch(t, g)

	assert.True(t, m.Rename(host.Guest, "Ada"))
	assert.False(t, m.Rename(host.Guest, "Ada"), "the same name changes nothing")
	assert.False(t, m.Rename("guest-2", "Bob"))
	assert.Equal(t, "Ada", m.Snapshot().Seats[0].Name)

	playing, _ := started(t, g)
	assert.False(t, playing.Rename(host.Guest, "Ada"))
	assert.Equal(t, host.Name, playing.Snapshot().Seats[0].Name)
}

func TestTheResultRanksEverySeatByTheTilesItTookInItsNationAndTheMatch(t *testing.T) {
	result := ended(t, boardGround(t)).Result()

	require.Len(t, result.Seats, 12)
	assert.True(t, slices.IsSortedFunc(result.Seats, func(a, b match.SeatResult) int { return b.Taken - a.Taken }))
	inNation := map[int]int{}
	for i, seat := range result.Seats {
		assert.Equal(t, i+1, seat.MatchRank)
		inNation[seat.Nation]++
		assert.Equal(t, inNation[seat.Nation], seat.NationRank)
		assert.Equal(t, seat.Guest == "", seat.Bot)
	}
	assert.Equal(t, map[int]int{0: 3, 1: 3, 2: 3, 3: 3}, inNation)
	you := result.Seats[slices.IndexFunc(result.Seats, func(seat match.SeatResult) bool { return seat.Guest == host.Guest })]
	assert.Positive(t, you.Taken)
	assert.Equal(t, host.Name, you.Name)
}

func TestAnEndedMatchRestoresWithItsResult(t *testing.T) {
	g := boardGround(t)
	m := ended(t, g)
	kept := m.Kept(end)
	assert.Zero(t, kept.Left)

	restored, err := kept.Restore(g, end.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, match.Ended, restored.Phase())
	assert.Equal(t, m.Result(), restored.Result())
	assert.Equal(t, m.Snapshot().Owners, restored.Snapshot().Owners)
	_, err = restored.Next(match.ID(uuid.New()), host, end.Add(time.Hour))
	require.NoError(t, err)
}
