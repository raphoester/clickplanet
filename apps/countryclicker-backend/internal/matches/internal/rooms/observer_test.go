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
)

type observed struct {
	opened  []rooms.Opening
	started []rooms.Start
	ended   []rooms.End
	closed  []match.ID
}

func (o *observed) observer() rooms.Observer {
	return rooms.Observer{
		OnOpened:  func(opening rooms.Opening) { o.opened = append(o.opened, opening) },
		OnStarted: func(start rooms.Start) { o.started = append(o.started, start) },
		OnEnded:   func(end rooms.End) { o.ended = append(o.ended, end) },
		OnClosed:  func(room match.ID) { o.closed = append(o.closed, room) },
	}
}

func observedSetup(t *testing.T) (*rooms.Rooms, *observed, *clock) {
	t.Helper()
	_, g, c := setup(t, 10)
	heard := &observed{}
	return rooms.New([]*ground.Ground{g}, 10, c.now, &milestones{}, heard.observer(), rooms.NewMemoryStore()), heard, c
}

func TestTheObserverHearsARoomFromItsOpeningToItsClose(t *testing.T) {
	r, heard, c := observedSetup(t)

	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	again, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	require.Equal(t, id, again)
	assert.Equal(t, []rooms.Opening{{Room: id, Guest: host.Guest, Board: "d100", Size: rules.Medium}}, heard.opened,
		"a guest sent back to its room opens none")

	c.pass(shortRules.Countdown)
	r.Tick()
	require.Len(t, heard.started, 1)
	start := heard.started[0]
	assert.Equal(t, rooms.Start{
		Room: id, Match: id, Board: "d100", Humans: 1, Bots: shortRules.Seats - 1,
	}, start)
	assert.Empty(t, heard.ended)

	c.pass(shortRules.Length)
	r.Tick()
	assert.Equal(t, []rooms.End{{
		Room: id, Match: id, Reason: match.TimeUp, Played: shortRules.Length, Humans: 1,
	}}, heard.ended)
	assert.Empty(t, heard.closed)

	c.pass(2 * time.Minute)
	r.Tick()
	require.NoError(t, r.Keep(t.Context()))
	r.Tick()
	assert.Equal(t, []match.ID{id}, heard.closed, "a result nobody reads for a while closes its room")
}

func TestTheCensusCountsTheRoomsByPhaseAndTheirListeners(t *testing.T) {
	r, _, c := observedSetup(t)
	assert.Equal(t, rooms.Census{}, r.Census())

	playing, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(shortRules.Countdown)
	r.Tick()
	_, err = r.Play(guest(2), "jp", shortRules)
	require.NoError(t, err)
	listening, err := r.Listen(playing)
	require.NoError(t, err)

	assert.Equal(t, rooms.Census{Countdown: 1, Playing: 1, Listeners: 1}, r.Census())

	listening.Close()
	c.pass(shortRules.Length)
	r.Tick()
	assert.Equal(t, 1, r.Census().Ended)
	assert.Zero(t, r.Census().Listeners)
}
