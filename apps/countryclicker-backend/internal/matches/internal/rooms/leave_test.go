package rooms_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func TestALeaveFreesTheSeatAndPassesTheCrown(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	_, err = r.Join(id, guest(3), "jp")
	require.NoError(t, err)
	listener, err := r.Listen(id)
	require.NoError(t, err)
	defer listener.Close()

	require.NoError(t, r.Leave(id, guest(1).Guest))

	events := drain(listener.Events)
	require.NotEmpty(t, events)
	told := events[len(events)-1].State
	require.NotNil(t, told, "every leave sends the state again")
	assert.Len(t, told.Seats, 2)
	assert.Equal(t, guest(2).Guest, told.Owner, "the next oldest owns the room")
	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
	_, err = r.Join(id, guest(1), "fr")
	require.NoError(t, err, "a guest who left may come back")
	assert.Equal(t, guest(2).Guest, roomStateOf(t, r, id).Owner, "and comes back last")
}

func TestARoomItsLastGuestLeavesGoesWithoutPlaying(t *testing.T) {
	r, _, c := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)

	require.NoError(t, r.Leave(id, guest(1).Guest))

	assert.Empty(t, r.List())
	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
	_, err = r.Join(id, guest(2), "jp")
	require.ErrorIs(t, err, rooms.ErrNoRoom)
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Second)
	r.Tick()
	_, err = r.Listen(id)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
}

func TestALeaveIsRefusedOnceTheMatchPlays(t *testing.T) {
	r, _, c := setup(t, 10)
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	require.Equal(t, match.Playing, stateOf(t, r, id).Phase)

	require.ErrorIs(t, r.Leave(id, guest(1).Guest), match.ErrStarted)

	current, ok := r.Current(guest(1).Guest)
	require.True(t, ok)
	assert.Equal(t, id, current)
	assert.Equal(t, guest(1).Guest, roomStateOf(t, r, id).Owner)
}

func TestALeaveFromARoomTheGuestHasNoSeatInIsRefused(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	require.NoError(t, r.Kick(id, guest(1).Guest, guest(2).Guest))

	require.ErrorIs(t, r.Leave(id, guest(3).Guest), match.ErrNotSeated)
	require.ErrorIs(t, r.Leave(id, guest(2).Guest), rooms.ErrKicked)
	require.ErrorIs(t, r.Leave(match.ID(uuid.New()), guest(1).Guest), rooms.ErrNoRoom)
	assert.Len(t, stateOf(t, r, id).Seats, 1)
}

func TestAGuestWhoLeftARematchLobbyGetsNoResultBackNotEvenAfterARestart(t *testing.T) {
	r, store, g, c := keeping(t)
	id := finished(t, r, c)
	_, err := r.Rematch(id, guest(1))
	require.NoError(t, err)

	require.NoError(t, r.Leave(id, guest(1).Guest))

	state := roomStateOf(t, r, id)
	assert.Equal(t, match.Ended, state.Phase, "the lobby went, the result shows again")
	assert.Equal(t, guest(2).Guest, state.Owner)
	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
	current, ok := r.Current(guest(2).Guest)
	require.True(t, ok)
	assert.Equal(t, id, current, "who stayed still reads the result")

	require.NoError(t, r.Keep(t.Context()))
	again := resumed(t, store, g, c)
	_, ok = again.Current(guest(1).Guest)
	assert.False(t, ok)
	assert.Equal(t, guest(2).Guest, roomStateOf(t, again, id).Owner)
}

func TestAGuestWhoLeftAfterPlayAgainGetsNoOlderResultBack(t *testing.T) {
	r, _, c := setup(t, 10)
	ended := finished(t, r, c)
	next, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	require.NotEqual(t, ended, next)

	require.NoError(t, r.Leave(next, guest(1).Guest))

	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
	current, ok := r.Current(guest(2).Guest)
	require.True(t, ok)
	assert.Equal(t, ended, current)
}

func knockedOut(t *testing.T, r *rooms.Rooms, g *ground.Ground, c *clock) match.ID {
	t.Helper()
	in := shortRules
	in.Seats, in.SeatsPerNation, in.Length = 3, 1, 10*time.Minute
	id, err := r.Play(guest(1), "de", in)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "fr")
	require.NoError(t, err)
	_, err = r.Join(id, guest(3), "jp")
	require.NoError(t, err)
	r.Tick()
	require.Equal(t, match.Playing, stateOf(t, r, id).Phase)
	berlin, _ := g.Capital("de")
	for range 500 {
		owners := stateOf(t, r, id).Owners
		if owners[berlin-1] == 2 {
			break
		}
		path := way(g, owners, 2, berlin)
		require.NotEmpty(t, path)
		c.pass(300 * time.Millisecond)
		require.NoError(t, click(r, id, guest(2).Guest, path[0], match.Use{}))
	}
	require.Equal(t, match.Playing, stateOf(t, r, id).Phase)
	return id
}

func TestAGuestWhoseNationIsOutLeavesTheMatchThatPlays(t *testing.T) {
	r, g, c := setup(t, 10)
	id := knockedOut(t, r, g, c)
	listener, err := r.Listen(id)
	require.NoError(t, err)
	defer listener.Close()

	require.NoError(t, r.Leave(id, guest(1).Guest))

	events := drain(listener.Events)
	require.NotEmpty(t, events)
	told := events[len(events)-1].State
	require.NotNil(t, told)
	assert.Len(t, told.Seats, 3, "its seat stays in the match")
	assert.Equal(t, guest(2).Guest, told.Owner, "the next oldest owns the room")
	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
	next, err := r.Play(guest(1), "de", twelveSeats)
	require.NoError(t, err)
	assert.NotEqual(t, id, next, "Play no longer sends it back")
	require.ErrorIs(t, r.Leave(id, guest(2).Guest), match.ErrStarted, "a nation that lives stays")
	current, ok := r.Current(guest(2).Guest)
	require.True(t, ok)
	assert.Equal(t, id, current)
}

func TestAGuestWhoLeftAMatchItWasOutOfGetsNoResultBackNotEvenAfterARestart(t *testing.T) {
	r, store, g, c := keeping(t)
	id := knockedOut(t, r, g, c)
	require.NoError(t, r.Leave(id, guest(1).Guest))
	c.pass(10 * time.Minute)
	r.Tick()
	require.Equal(t, match.Ended, stateOf(t, r, id).Phase)

	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
	assert.Len(t, stateAndResultOf(t, r, id).Seats, 3, "the result keeps its line")

	require.NoError(t, r.Keep(t.Context()))
	again := resumed(t, store, g, c)
	_, ok = again.Current(guest(1).Guest)
	assert.False(t, ok)
	current, ok := again.Current(guest(2).Guest)
	require.True(t, ok)
	assert.Equal(t, id, current)
}

func TestAMatchItsLastGuestLeavesGoes(t *testing.T) {
	r, g, c := setup(t, 10)
	id := knockedOut(t, r, g, c)
	require.NoError(t, r.Kick(id, guest(1).Guest, guest(2).Guest))
	require.NoError(t, r.Kick(id, guest(1).Guest, guest(3).Guest))

	require.NoError(t, r.Leave(id, guest(1).Guest))

	assert.Empty(t, r.List())
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Second)
	r.Tick()
	_, err := r.Listen(id)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
}

func TestALeaveFromAResultPassesTheCrownAndGivesNoResultBack(t *testing.T) {
	r, store, g, c := keeping(t)
	id := finished(t, r, c)
	listener, err := r.Listen(id)
	require.NoError(t, err)
	defer listener.Close()

	require.NoError(t, r.Leave(id, guest(1).Guest))

	events := drain(listener.Events)
	require.NotEmpty(t, events)
	told := events[len(events)-1].State
	require.NotNil(t, told)
	assert.Equal(t, guest(2).Guest, told.Owner, "the next oldest owns the room")
	assert.Len(t, stateAndResultOf(t, r, id).Seats, len(told.Seats), "the result keeps its line")
	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
	current, ok := r.Current(guest(2).Guest)
	require.True(t, ok)
	assert.Equal(t, id, current)

	require.NoError(t, r.Keep(t.Context()))
	again := resumed(t, store, g, c)
	_, ok = again.Current(guest(1).Guest)
	assert.False(t, ok)
	assert.Equal(t, guest(2).Guest, roomStateOf(t, again, id).Owner)

	_, err = r.Rematch(id, guest(2))
	require.NoError(t, err)
	c.pass(20 * time.Second)
	r.Tick()
	rematch := stateOf(t, r, id)
	require.Equal(t, match.Playing, rematch.Phase)
	for _, seat := range rematch.Seats {
		assert.NotEqual(t, guest(1).Guest, seat.Guest, "who left counts in no rematch")
	}
}

func TestAGuestLeavesAResultWhileItsRematchLobbyCountsDown(t *testing.T) {
	r, _, c := setup(t, 10)
	id := finished(t, r, c)
	_, err := r.Rematch(id, guest(2))
	require.NoError(t, err)

	require.NoError(t, r.Leave(id, guest(1).Guest))

	state := roomStateOf(t, r, id)
	assert.Equal(t, match.Countdown, state.Phase)
	assert.Equal(t, guest(2).Guest, state.Owner)
	_, ok := r.Current(guest(1).Guest)
	assert.False(t, ok)
}

func TestAResultItsLastGuestLeavesGoes(t *testing.T) {
	r, _, c := setup(t, 10)
	id := finished(t, r, c)
	require.NoError(t, r.Leave(id, guest(1).Guest))

	require.NoError(t, r.Leave(id, guest(2).Guest))

	_, ok := r.Current(guest(2).Guest)
	assert.False(t, ok)
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Second)
	r.Tick()
	_, err := r.Listen(id)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
}
