package rooms_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func roomStateOf(t *testing.T, r *rooms.Rooms, id match.ID) rooms.State {
	t.Helper()
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	return subscription.State
}

func TestTheFirstArrivalOwnsTheRoomAndTheNextOldestWhenItLeaves(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	_, err = r.Join(id, guest(3), "jp")
	require.NoError(t, err)
	assert.Equal(t, guest(1).Guest, roomStateOf(t, r, id).Owner)

	other, err := r.Play(guest(4), "de", shortRules)
	require.NoError(t, err)
	require.NotEqual(t, id, other)
	_, err = r.Join(other, guest(1), "fr")
	require.NoError(t, err)

	assert.Equal(t, guest(2).Guest, roomStateOf(t, r, id).Owner, "the first arrival left: the next oldest owns it")
}

func TestOnlyTheOwnerKicks(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)

	require.ErrorIs(t, r.Kick(id, guest(2).Guest, guest(1).Guest), rooms.ErrNotOwner)
	require.ErrorIs(t, r.Kick(id, guest(1).Guest, guest(1).Guest), rooms.ErrSelf)
	require.ErrorIs(t, r.Kick(id, guest(1).Guest, guest(9).Guest), match.ErrNotSeated)
}

func TestAGuestKickedFromALobbyLosesItsSeatAndNeverComesBack(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)

	require.NoError(t, r.Kick(id, guest(1).Guest, guest(2).Guest))

	state := roomStateOf(t, r, id)
	assert.Len(t, state.Seats, 1)
	assert.Equal(t, []string{guest(2).Guest}, state.Kicked)
	_, err = r.Join(id, guest(2), "jp")
	require.ErrorIs(t, err, rooms.ErrKicked)
	elsewhere, err := r.Play(guest(2), "jp", twelveSeats)
	require.NoError(t, err)
	assert.NotEqual(t, id, elsewhere, "Play never sends it back")
	_, _, err = r.Member(id, guest(2).Guest)
	require.ErrorIs(t, err, rooms.ErrKicked)
}

func TestAGuestKickedFromAMatchKeepsItsSeatButPlaysNoMore(t *testing.T) {
	r, g, c := setup(t, 10)
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()

	require.NoError(t, r.Kick(id, guest(1).Guest, guest(2).Guest))

	tokyo, _ := g.Capital("jp")
	err = click(r, id, guest(2).Guest, g.Touching(tokyo)[0], match.Use{})
	require.ErrorIs(t, err, rooms.ErrKicked)
	_, ok := r.Current(guest(2).Guest)
	assert.False(t, ok)
	assert.Len(t, roomStateOf(t, r, id).Seats, 4)
}

func TestAGuestKickedFromAResultCannotPressRematch(t *testing.T) {
	r, _, c := setup(t, 10)
	id := finished(t, r, c)

	require.NoError(t, r.Kick(id, guest(1).Guest, guest(2).Guest))

	_, err := r.Rematch(id, guest(2))
	require.ErrorIs(t, err, rooms.ErrKicked)
}

func TestTheMemberOfARoomIsInItsMatchOrItsResult(t *testing.T) {
	r, _, c := setup(t, 10)
	id := finished(t, r, c)
	ended := roomStateOf(t, r, id).ID
	_, err := r.Rematch(id, guest(1))
	require.NoError(t, err)

	lobby, humans, err := r.Member(id, guest(1).Guest)
	require.NoError(t, err)
	assert.NotEqual(t, ended, lobby, "the lobby's match")
	assert.Equal(t, 1, humans)
	result, _, err := r.Member(id, guest(2).Guest)
	require.NoError(t, err)
	assert.Equal(t, ended, result, "the result it shows")
	_, _, err = r.Member(id, guest(3).Guest)
	require.ErrorIs(t, err, match.ErrNotSeated)
}

func TestTheOwnerAndTheKickedSurviveARestart(t *testing.T) {
	r, store, g, _ := keeping(t)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	_, err = r.Join(id, guest(3), "br")
	require.NoError(t, err)
	require.NoError(t, r.Kick(id, guest(1).Guest, guest(2).Guest))
	require.NoError(t, r.Keep(t.Context()))

	again := resumed(t, store, g, &clock{})

	state := roomStateOf(t, again, id)
	assert.Equal(t, guest(1).Guest, state.Owner)
	assert.Equal(t, []string{guest(2).Guest}, state.Kicked)
	_, err = again.Join(id, guest(2), "jp")
	require.ErrorIs(t, err, rooms.ErrKicked)
}
