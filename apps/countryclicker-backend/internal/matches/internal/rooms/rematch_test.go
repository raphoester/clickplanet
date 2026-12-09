package rooms_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

// finished is a room two guests played to its end: guest 1 for France, guest 2 for Japan.
func finished(t *testing.T, r *rooms.Rooms, c *clock) match.ID {
	t.Helper()
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	c.pass(time.Minute)
	r.Tick()
	require.Equal(t, match.Ended, stateOf(t, r, id).Phase)
	return id
}

func flagsIn(snapshot match.Snapshot) []ground.Flag {
	flags := make([]ground.Flag, len(snapshot.Seats))
	for i, seat := range snapshot.Seats {
		flags[i] = snapshot.Nations[seat.Nation].Flag
	}
	return flags
}

func TestTheFirstRematchPressOpensALobbyInTheSameRoomWhoseCountdownNeverResets(t *testing.T) {
	heard := &milestones{}
	_, g, c := setup(t, 10)
	r := rooms.New([]*ground.Ground{g}, 10, c.now, heard, rooms.Observer{}, rooms.NewMemoryStore())
	id := finished(t, r, c)
	pressed := c.now()

	got, err := r.Rematch(id, guest(1))
	require.NoError(t, err)
	assert.Equal(t, id, got)
	lobby, err := r.Listen(id)
	require.NoError(t, err)
	defer lobby.Close()
	assert.Equal(t, match.Countdown, lobby.State.Phase)
	assert.Equal(t, id, lobby.State.Room)
	assert.NotEqual(t, id, lobby.State.ID)
	assert.Equal(t, pressed.Add(5*time.Second), lobby.State.CountdownEnds)
	assert.Equal(t, []ground.Flag{"fr"}, flagsIn(lobby.State.Snapshot))
	require.NotNil(t, lobby.Ended, "the result shows to who has not pressed yet")
	assert.Len(t, lobby.Ended.Seats, 4)
	assert.NotContains(t, lobby.State.Owners, match.Owner(1), "a fresh map")

	c.pass(3 * time.Second)
	_, err = r.Rematch(id, guest(2))
	require.NoError(t, err)
	assert.Equal(t, pressed.Add(5*time.Second), stateOf(t, r, id).CountdownEnds)
	assert.Equal(t, []ground.Flag{"fr", "jp"}, flagsIn(stateOf(t, r, id)))

	c.pass(2 * time.Second)
	r.Tick()
	started, err := r.Listen(id)
	require.NoError(t, err)
	defer started.Close()
	assert.Equal(t, match.Playing, started.State.Phase)
	assert.Len(t, started.State.Seats, 4)
	assert.Nil(t, started.Ended, "the result goes once the rematch starts")
	assert.Subset(t, heard.seen, []reached{
		{guest(1).Guest, rooms.Rematched},
		{guest(2).Guest, rooms.Rematched},
		{guest(1).Guest, rooms.RematchStarted},
		{guest(2).Guest, rooms.RematchStarted},
	})
}

func TestARematchStartsOnlyForTheGuestsOfTheMatchBeforeIt(t *testing.T) {
	heard := &milestones{}
	_, g, c := setup(t, 10)
	r := rooms.New([]*ground.Ground{g}, 10, c.now, heard, rooms.Observer{}, rooms.NewMemoryStore())
	id := finished(t, r, c)
	_, err := r.Rematch(id, guest(1))
	require.NoError(t, err)
	_, err = r.Play(guest(3), "jp", shortRules)
	require.NoError(t, err)

	c.pass(5 * time.Second)
	r.Tick()

	assert.Contains(t, heard.seen, reached{guest(3).Guest, rooms.MatchStarted})
	assert.Contains(t, heard.seen, reached{guest(1).Guest, rooms.RematchStarted})
	assert.NotContains(t, heard.seen, reached{guest(3).Guest, rooms.RematchStarted})
}

func TestARematchLobbyTakesPlayArrivalsAndShowsInTheList(t *testing.T) {
	r, _, c := setup(t, 10)
	id := finished(t, r, c)
	_, err := r.Rematch(id, guest(1))
	require.NoError(t, err)

	got, err := r.Play(guest(3), "jp", shortRules)

	require.NoError(t, err)
	assert.Equal(t, id, got)
	listed := r.List()
	require.Len(t, listed, 1)
	assert.Equal(t, id, listed[0].ID)
	assert.Equal(t, 2, listed[0].Humans)
}

func TestOnlyAPlayerOfTheMatchThatEndedPressesRematch(t *testing.T) {
	r, _, c := setup(t, 10)
	id := finished(t, r, c)

	_, err := r.Rematch(id, guest(3))
	require.ErrorIs(t, err, match.ErrNotSeated)
	_, err = r.Rematch(match.ID{}, guest(1))
	require.ErrorIs(t, err, rooms.ErrNoRoom)

	_, err = r.Rematch(id, guest(1))
	require.NoError(t, err)
	c.pass(5 * time.Second)
	r.Tick()
	_, err = r.Rematch(id, guest(2))
	require.ErrorIs(t, err, match.ErrStarted, "nobody joins once the rematch plays")
}

func TestARematchLobbyItsGuestsLeaveGoesAndTheResultShowsAgain(t *testing.T) {
	r, store, _, c := keeping(t)
	id := finished(t, r, c)
	other, err := r.Play(guest(3), "fr", shortRules)
	require.NoError(t, err)
	require.NotEqual(t, id, other, "a result takes no newcomer")
	_, err = r.Rematch(id, guest(1))
	require.NoError(t, err)
	require.NoError(t, r.Keep(t.Context()))

	_, err = r.Join(other, guest(1), "jp")
	require.NoError(t, err)

	back, err := r.Listen(id)
	require.NoError(t, err)
	defer back.Close()
	assert.Equal(t, match.Ended, back.State.Phase)
	assert.Equal(t, id, back.State.ID)
	require.NotNil(t, back.Ended)
	require.NoError(t, r.Keep(t.Context()))
	kept, err := store.Kept(t.Context())
	require.NoError(t, err)
	assert.Len(t, kept, 2, "the result and the other room; the lobby went")
	_, err = r.Rematch(id, guest(2))
	require.NoError(t, err)
	assert.Equal(t, []ground.Flag{"jp"}, flagsIn(stateOf(t, r, id)))
}

func TestARenameReachesTheSeatOfTheRoomCountingDown(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()

	r.Rename(guest(1).Guest, "Ada")

	events := drain(subscription.Events)
	require.Len(t, events, 1)
	require.NotNil(t, events[0].State)
	assert.Equal(t, "Ada", events[0].State.Seats[0].Name)
}

func TestAResultAndTheRematchLobbyThatFollowsItSurviveARestart(t *testing.T) {
	r, store, g, c := keeping(t)
	id := finished(t, r, c)
	result := *stateAndResultOf(t, r, id)
	_, err := r.Rematch(id, guest(1))
	require.NoError(t, err)
	c.pass(2 * time.Second)
	require.NoError(t, r.Keep(t.Context()))

	c.pass(time.Hour)
	again := resumed(t, store, g, c)

	after, err := again.Listen(id)
	require.NoError(t, err)
	defer after.Close()
	assert.Equal(t, match.Countdown, after.State.Phase)
	assert.Equal(t, c.now().Add(3*time.Second), after.State.CountdownEnds)
	assert.Equal(t, []ground.Flag{"fr"}, flagsIn(after.State.Snapshot))
	require.NotNil(t, after.Ended)
	assert.Equal(t, result, *after.Ended)
	current, ok := again.Current(guest(2).Guest)
	require.True(t, ok, "a guest who has not pressed finds its result")
	assert.Equal(t, id, current)
	_, err = again.Rematch(id, guest(2))
	require.NoError(t, err)

	c.pass(3 * time.Second)
	again.Tick()
	require.NoError(t, again.Keep(t.Context()))
	kept, err := store.Kept(t.Context())
	require.NoError(t, err)
	require.Len(t, kept, 1, "the result goes with the rematch's start")
	assert.Equal(t, match.Playing, kept[0].Phase)
	assert.Equal(t, id, kept[0].Room)
}

func stateAndResultOf(t *testing.T, r *rooms.Rooms, id match.ID) *match.Result {
	t.Helper()
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	require.NotNil(t, subscription.Ended)
	return subscription.Ended
}
