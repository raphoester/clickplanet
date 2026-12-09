package rooms_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

func heardSetup(t *testing.T) (*rooms.Rooms, *milestones, *clock) {
	t.Helper()
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	c := &clock{at: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	heard := &milestones{}
	return rooms.New([]*ground.Ground{g}, 10, c.now, heard, rooms.Observer{}, rooms.NewMemoryStore()), heard, c
}

func TestPlayNeverSendsANewcomerToAStoppedRoom(t *testing.T) {
	r, _, c := setup(t, 10)
	stopped, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	require.NoError(t, r.Stop(stopped, guest(1).Guest))

	other, err := r.Play(guest(2), "jp", twelveSeats)
	require.NoError(t, err)
	assert.NotEqual(t, stopped, other, "Play opens a new room")

	_, err = r.Join(stopped, guest(3), "jp")
	require.NoError(t, err, "the list and the link still reach it")
	c.pass(time.Hour)
	r.Tick()
	assert.Equal(t, match.Countdown, stateOf(t, r, stopped).Phase)
}

func TestARestartedRoomIsAPlayTargetAgain(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	require.NoError(t, r.Stop(id, guest(1).Guest))
	require.NoError(t, r.Restart(id, guest(1).Guest))

	again, err := r.Play(guest(2), "jp", twelveSeats)

	require.NoError(t, err)
	assert.Equal(t, id, again)
}

func TestTheListShowsAStoppedRoomWithItsSettings(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	require.NoError(t, r.Stop(id, guest(1).Guest))

	listed := r.List()

	require.Len(t, listed, 1)
	assert.True(t, listed[0].Stopped)
	assert.Equal(t, twelveSeats.Settings(), listed[0].Settings)
}

func TestOnlyTheOwnerUsesTheControls(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	settings := twelveSeats.Settings()
	settings.Bots = rules.Easy

	require.ErrorIs(t, r.Stop(id, guest(2).Guest), rooms.ErrNotOwner)
	require.ErrorIs(t, r.Restart(id, guest(2).Guest), rooms.ErrNotOwner)
	require.ErrorIs(t, r.StartNow(id, guest(2).Guest, 0), rooms.ErrNotOwner)
	require.ErrorIs(t, r.Configure(id, guest(2).Guest, settings), rooms.ErrNotOwner)
}

func TestTheOwnerStartsNowWithTheBotsItPicks(t *testing.T) {
	r, heard, _ := heardSetup(t)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)

	require.NoError(t, r.StartNow(id, guest(1).Guest, 2))

	state := stateOf(t, r, id)
	assert.Equal(t, match.Playing, state.Phase)
	assert.Len(t, state.Seats, 4)
	assert.Contains(t, heard.seen, reached{guest(1).Guest, rooms.StartedNow})
	assert.Contains(t, heard.seen, reached{guest(2).Guest, rooms.MatchStarted})
}

func TestTheOwnersSettingsShowInTheLobbyAndPlayInItsMatchAndRematch(t *testing.T) {
	r, heard, c := heardSetup(t)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	settings := rules.Settings{
		Length: 3 * time.Minute, Seats: 6, SeatsPerNation: 2, Bots: rules.Easy, Size: rules.Medium, KnockOut: rules.ToTaker,
	}

	require.NoError(t, r.Configure(id, guest(1).Guest, settings))
	assert.Equal(t, settings, stateOf(t, r, id).Settings)

	require.NoError(t, r.StartNow(id, guest(1).Guest, 5))
	assert.Len(t, stateOf(t, r, id).Seats, 6)
	c.pass(3 * time.Minute)
	r.Tick()
	_, err = r.Rematch(id, guest(1))
	require.NoError(t, err)

	assert.Equal(t, settings, stateOf(t, r, id).Settings, "a rematch keeps the room's settings")
	assert.Contains(t, heard.seen, reached{guest(1).Guest, rooms.ChangedSettings})
}

func TestSettingsOutsideTheOfferOrThatUnseatAGuestAreRefused(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "fr")
	require.NoError(t, err)

	offTheOffer := twelveSeats.Settings()
	offTheOffer.Length = 7 * time.Minute
	require.ErrorIs(t, r.Configure(id, guest(1).Guest, offTheOffer), rules.ErrNotOffered)

	oneANation := rules.Settings{Length: 10 * time.Minute, Seats: 4, SeatsPerNation: 1, Bots: rules.Normal, Size: rules.Medium, KnockOut: rules.Blank}
	require.ErrorIs(t, r.Configure(id, guest(1).Guest, oneANation), match.ErrUnseated)
	assert.Len(t, stateOf(t, r, id).Seats, 2)
}

func TestAStoppedRoomResumesStoppedAfterARestart(t *testing.T) {
	r, store, g, c := keeping(t)
	id, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	require.NoError(t, r.Stop(id, guest(1).Guest))
	require.NoError(t, r.Keep(t.Context()))

	again := resumed(t, store, g, c)

	assert.True(t, stateOf(t, again, id).Stopped)
	other, err := again.Play(guest(2), "jp", twelveSeats)
	require.NoError(t, err)
	assert.NotEqual(t, id, other)
}
