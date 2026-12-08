package match_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
)

func TestAKeptMatchRestoresAsItWasWithItsClockPaused(t *testing.T) {
	g := smallGround(t)
	m, random := started(t, g)
	paris, _ := g.Capital("fr")
	_, err := m.Click(host.Guest, g.Touching(paris)[0], start.Add(time.Minute+time.Second))
	require.NoError(t, err)
	at := start.Add(time.Minute + 30*time.Second)
	m.Tick(at, random)
	kept := m.Kept(at)
	require.NotEmpty(t, kept.Bots)
	require.Len(t, kept.Players, 1)
	assert.Equal(t, 9*time.Minute+30*time.Second, kept.Left)

	later := at.Add(3 * time.Hour)
	restored, err := kept.Restore(g, later)

	require.NoError(t, err)
	assert.Equal(t, kept, restored.Kept(later))
	before, after := m.Snapshot(), restored.Snapshot()
	assert.Equal(t, before.Owners, after.Owners)
	assert.Equal(t, before.Nations, after.Nations)
	assert.Equal(t, before.Seats, after.Seats)
	assert.Equal(t, later.Add(kept.Left), after.EndsAt)
	assert.Equal(t, m.TilesOf(0), restored.TilesOf(0))
}

func TestARoomCountingDownRestoresWithTheCountdownLeft(t *testing.T) {
	g := smallGround(t)
	kept := newMatch(t, g).Kept(start.Add(15 * time.Second))
	later := start.Add(time.Hour)

	restored, err := kept.Restore(g, later)

	require.NoError(t, err)
	assert.Equal(t, match.Countdown, restored.Phase())
	assert.Equal(t, later.Add(45*time.Second), restored.Snapshot().CountdownEnds)
	moment := restored.Tick(later.Add(45*time.Second), seeded())
	assert.True(t, moment.Started)
}

func TestAKeptMatchOfAnotherBoardDoesNotRestore(t *testing.T) {
	g := smallGround(t)
	kept := newMatch(t, g).Kept(start)
	kept.Board = "huge"

	_, err := kept.Restore(g, start)

	require.ErrorIs(t, err, match.ErrNotRestorable)
}
