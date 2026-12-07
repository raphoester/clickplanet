package arenas_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

var (
	starts = time.Date(2026, 11, 10, 21, 0, 0, 0, time.UTC)
	ends   = time.Date(2026, 11, 10, 23, 0, 0, 0, time.UTC)
)

func TestAnIDIsOneTo64Characters(t *testing.T) {
	_, err := arenas.ParseID("")
	require.ErrorIs(t, err, arenas.ErrInvalidArena)
	_, err = arenas.ParseID(string(make([]rune, 65)))
	require.ErrorIs(t, err, arenas.ErrInvalidArena)
	id, err := arenas.ParseID("season-1/finale")
	require.NoError(t, err)
	assert.Equal(t, arenas.ID("season-1/finale"), id)
}

func TestTheWorldIsNoArena(t *testing.T) {
	_, err := arenas.ParseID("world")
	require.ErrorIs(t, err, arenas.ErrInvalidArena)
}

func TestTheMapThatPlaysIsTheArenasWhileItIsOpen(t *testing.T) {
	assert.Equal(t, clicks.World, arenas.Arena{}.Played())
	assert.Equal(t, clicks.MapID("battle"), arenas.Arena{ID: "battle", Opened: true}.Played())
	assert.Equal(t, clicks.World, arenas.Arena{ID: "battle", Opened: true, Closed: true}.Played())
}

func TestAnArenaFreezesAfterItsMapPlaysAndBeforeTheBattleEnds(t *testing.T) {
	freeze := 8 * time.Second
	opening := arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts.Add(3 * time.Second), Freeze: freeze}

	assert.True(t, opening.Freezes(opening.OpenedAt))
	assert.True(t, opening.Freezes(opening.OpenedAt.Add(freeze-time.Millisecond)))
	assert.False(t, opening.Freezes(opening.OpenedAt.Add(freeze)))
	assert.False(t, opening.Freezes(ends.Add(-freeze-time.Millisecond)))
	assert.True(t, opening.Freezes(ends.Add(-freeze)))
	assert.True(t, opening.Freezes(ends.Add(time.Minute)), "until the map is back")
	opening.Freeze = 0
	assert.False(t, opening.Freezes(starts.Add(time.Hour)))
}

func TestAnArenaFinishesOnceWhileItPlaysOutsideItsFreezes(t *testing.T) {
	opening := arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second}
	open := arenas.Arena{ID: "battle", Opening: opening, Opened: true}
	now := starts.Add(time.Hour)

	finishing, finishes := open.Finish(now)
	require.True(t, finishes)
	assert.Equal(t, arenas.Finishing{ID: "battle", FinishedAt: now}, finishing)

	for name, arena := range map[string]arenas.Arena{
		"never opened":     {ID: "battle"},
		"finished already": {ID: "battle", Opening: opening, Opened: true, Finished: true},
		"closed":           {ID: "battle", Opening: opening, Opened: true, Closed: true},
	} {
		_, finishes := arena.Finish(now)
		assert.False(t, finishes, name)
	}
	_, finishes = open.Finish(starts.Add(7 * time.Second))
	assert.False(t, finishes, "in the start's freeze")
	_, finishes = open.Finish(ends.Add(-time.Second))
	assert.False(t, finishes, "in the end's freeze")
}

func TestAnArenaOpenMovesItsEndOnlySooner(t *testing.T) {
	opening := arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second}
	open := arenas.Arena{ID: "battle", Opening: opening, Opened: true}
	sooner := ends.Add(-50 * time.Minute)

	moving, moves, err := open.MoveEnd(sooner)
	require.NoError(t, err)
	require.True(t, moves)
	assert.Equal(t, arenas.Moving{ID: "battle", EndsAt: sooner}, moving)

	_, moves, err = open.MoveEnd(starts.Add(-time.Minute))
	require.NoError(t, err)
	assert.True(t, moves, "a time past moves it too")

	_, moves, err = open.MoveEnd(ends)
	require.NoError(t, err)
	assert.False(t, moves, "the same end again changes nothing")

	_, _, err = open.MoveEnd(ends.Add(time.Second))
	require.ErrorIs(t, err, arenas.ErrRefused, "never later")
}

func TestAFinishedArenaMovesItsEnd(t *testing.T) {
	opening := arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second}

	_, moves, err := arenas.Arena{ID: "battle", Opening: opening, Opened: true, Finished: true}.MoveEnd(starts.Add(time.Hour))

	require.NoError(t, err)
	assert.True(t, moves)
}

func TestOnlyAnArenaOpenMovesItsEnd(t *testing.T) {
	opening := arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: starts, Freeze: 8 * time.Second}

	for name, arena := range map[string]arenas.Arena{
		"never opened": {ID: "battle"},
		"closed":       {ID: "battle", Opening: opening, Opened: true, Closed: true},
	} {
		_, _, err := arena.MoveEnd(starts.Add(time.Hour))
		require.ErrorIs(t, err, arenas.ErrRefused, name)
	}
}
