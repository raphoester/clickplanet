package rooms_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func guest(n int) match.Player {
	return match.Player{Guest: fmt.Sprintf("guest-%d", n), Name: fmt.Sprintf("Guest %d", n)}
}

var twelveSeats = rules.Rules{
	Seats: 12, SeatsPerNation: 3, Length: time.Minute, Countdown: time.Minute, RematchCountdown: 20 * time.Second,
	ClicksPerSec: 100, ClickBurst: 1000, EnemyClickCost: 1, Bots: rules.Hard, NearKm: 1500, CapitalsApart: 6, CapitalShields: 10,
	Loot: rules.TheLoot(), Size: rules.Medium, KnockOut: rules.Blank,
}

func TestPlaySendsANewcomerToTheRoomCountingDown(t *testing.T) {
	r, _, c := setup(t, 10)
	first, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	c.pass(20 * time.Second)

	second, err := r.Play(guest(2), "jp", twelveSeats)
	require.NoError(t, err)

	assert.Equal(t, first, second)
	state := stateOf(t, r, first)
	assert.Len(t, state.Seats, 2)
	assert.Len(t, state.Nations, 2)
	assert.Equal(t, c.now().Add(40*time.Second), state.CountdownEnds, "a join never resets the countdown")
}

func TestPlayPrefersTheRoomWithTheMostGuests(t *testing.T) {
	r, _, _ := setup(t, 10)
	small, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Play(guest(2), "fr", twelveSeats)
	require.NoError(t, err)
	_, err = r.Play(guest(3), "fr", twelveSeats)
	require.NoError(t, err)
	other, err := r.Play(guest(4), "fr", twelveSeats)
	require.NoError(t, err)
	require.NotEqual(t, small, other, "France is full in the first room")
	_, err = r.Join(other, guest(5), "jp")
	require.NoError(t, err)
	_, err = r.Join(other, guest(6), "br")
	require.NoError(t, err)
	_, err = r.Join(other, guest(7), "au")
	require.NoError(t, err)

	got, err := r.Play(guest(8), "jp", twelveSeats)
	require.NoError(t, err)

	assert.Equal(t, other, got)
}

func TestPlayPrefersARoomNearTheFlagToOneWithMoreGuests(t *testing.T) {
	r, _, _ := setup(t, 10)
	var far match.ID
	for n := 1; n <= 3; n++ {
		id, err := r.Play(guest(n), "jp", twelveSeats)
		require.NoError(t, err)
		far = id
	}
	near, err := r.Play(guest(4), "jp", twelveSeats)
	require.NoError(t, err)
	require.NotEqual(t, far, near, "Japan is full in the first room")
	require.NoError(t, r.ChangeFlag(near, guest(4).Guest, "pl"))

	got, err := r.Play(guest(5), "de", twelveSeats)

	require.NoError(t, err)
	assert.Equal(t, near, got, "Poland is near Germany, Japan is not")
}

func TestPlayLooksForARoomWithASeatForTheFlag(t *testing.T) {
	r, _, _ := setup(t, 10)
	full, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Play(guest(2), "fr", shortRules)
	require.NoError(t, err)

	got, err := r.Play(guest(3), "fr", shortRules)
	require.NoError(t, err)

	assert.NotEqual(t, full, got)
}

func TestNobodyJoinsAPlayingRoom(t *testing.T) {
	r, _, c := setup(t, 10)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()

	_, err = r.Join(id, guest(2), "jp")
	require.ErrorIs(t, err, match.ErrStarted)
	other, err := r.Play(guest(2), "fr", shortRules)
	require.NoError(t, err)
	assert.NotEqual(t, id, other)
}

func TestAFullFlagIsRefusedAndAnotherFits(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "fr")
	require.NoError(t, err)

	_, err = r.Join(id, guest(3), "fr")
	require.ErrorIs(t, err, match.ErrFlagFull)
	got, err := r.Join(id, guest(3), "jp")
	require.NoError(t, err)
	assert.Equal(t, id, got)
}

func TestGuestsInEverySeatStartTheMatchAtOnce(t *testing.T) {
	r, _, _ := setup(t, 10)
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()

	for n, flag := range []ground.Flag{"fr", "jp", "jp"} {
		_, err := r.Join(id, guest(n+2), flag)
		require.NoError(t, err)
	}

	state := stateOf(t, r, id)
	assert.Equal(t, match.Playing, state.Phase)
	for _, seat := range state.Seats {
		assert.False(t, seat.Bot)
	}
	events := drain(subscription.Events)
	require.NotEmpty(t, events)
	assert.Equal(t, match.Playing, events[len(events)-1].State.Phase)
}

func TestAJoinFromALinkLeavesTheRoomTheGuestWaitedIn(t *testing.T) {
	r, _, c := setup(t, 10)
	friends, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Play(guest(2), "fr", shortRules)
	require.NoError(t, err)
	alone, err := r.Play(guest(3), "fr", shortRules)
	require.NoError(t, err)
	require.NotEqual(t, friends, alone)

	got, err := r.Join(friends, guest(3), "jp")
	require.NoError(t, err)

	assert.Equal(t, friends, got)
	joined, ok := r.Current(guest(3).Guest)
	require.True(t, ok)
	assert.Equal(t, friends, joined)
	assert.Len(t, r.List(), 1, "the room its last guest left goes")
	require.NoError(t, r.Keep(t.Context()))
	c.pass(time.Second)
	r.Tick()
	_, err = r.Listen(alone)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
}

func TestAJoinWhilePlayingElsewhereGivesThatMatchBack(t *testing.T) {
	r, _, c := setup(t, 10)
	playing, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	waiting, err := r.Play(guest(2), "fr", shortRules)
	require.NoError(t, err)

	got, err := r.Join(waiting, host, "jp")
	require.NoError(t, err)

	assert.Equal(t, playing, got)
}

func TestAFlagChangesInTheRoomOnly(t *testing.T) {
	r, _, c := setup(t, 10)
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	_, err = r.Join(id, guest(3), "jp")
	require.NoError(t, err)

	require.ErrorIs(t, r.ChangeFlag(id, guest(1).Guest, "jp"), match.ErrFlagFull)
	require.NoError(t, r.ChangeFlag(id, guest(2).Guest, "fr"))
	state := stateOf(t, r, id)
	assert.Equal(t, []string{"fr", "jp"}, flagsOf(state))

	c.pass(10 * time.Second)
	r.Tick()
	require.ErrorIs(t, r.ChangeFlag(id, guest(2).Guest, "jp"), match.ErrStarted)
}

func TestTheListShowsTheRoomsCountingDownFirst(t *testing.T) {
	r, _, c := setup(t, 10)
	playing, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	waiting, err := r.Play(guest(2), "jp", shortRules)
	require.NoError(t, err)
	_, err = r.Join(waiting, guest(3), "br")
	require.NoError(t, err)

	listed := r.List()

	require.Len(t, listed, 2)
	assert.Equal(t, waiting, listed[0].ID)
	assert.Equal(t, match.Countdown, listed[0].Phase)
	assert.Equal(t, 2, listed[0].Humans)
	assert.Equal(t, []match.NationGuests{{Flag: "jp", Humans: 1}, {Flag: "br", Humans: 1}}, listed[0].Nations)
	assert.Equal(t, playing, listed[1].ID)
	assert.Equal(t, match.Playing, listed[1].Phase)
}

func TestAStepCountsTheGuestsInTheMatch(t *testing.T) {
	_, g, c := setup(t, 10)
	heard := &humansHeard{}
	r := rooms.New([]*ground.Ground{g}, 10, c.now, heard, rooms.Observer{}, rooms.NewMemoryStore())
	id, err := r.Play(guest(1), "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Join(id, guest(2), "jp")
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()

	assert.Equal(t, []int{2, 2}, heard.humans)
}

type humansHeard struct {
	humans []int
}

func (*humansHeard) Played(match.ID, string, time.Time) {}

func (h *humansHeard) Reached(_ string, _ rooms.Milestone, _ match.ID, humans int, _ time.Time) {
	h.humans = append(h.humans, humans)
}

func flagsOf(state match.Snapshot) []string {
	flags := make([]string, len(state.Nations))
	for i, nation := range state.Nations {
		flags[i] = string(nation.Flag)
	}
	return flags
}

func click(r *rooms.Rooms, id match.ID, guest string, tile ground.Tile, use match.Use) error {
	_, err := r.Click(id, guest, tile, use)
	return err
}
