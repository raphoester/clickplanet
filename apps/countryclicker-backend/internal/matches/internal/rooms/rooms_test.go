package rooms_test

import (
	"sync"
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

type clock struct {
	mu sync.Mutex
	at time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *clock) pass(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

func setup(t *testing.T, maxRooms int) (*rooms.Rooms, *ground.Ground, *clock) {
	t.Helper()
	board, err := cpboards.Named(cpboards.Files(), "small")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	c := &clock{at: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	return rooms.New(g, maxRooms, c.now), g, c
}

var (
	shortRules = rules.Rules{
		Seats: 4, SeatsPerNation: 2, Length: time.Minute, Countdown: 10 * time.Second,
		ClicksPerSec: 4, ClickBurst: 8, Bots: rules.Hard,
	}
	host = match.Player{Guest: "guest-1", Name: "Guest 1000"}
)

func drain(events <-chan rooms.Event) []rooms.Event {
	var got []rooms.Event
	for {
		select {
		case event, open := <-events:
			if !open {
				return got
			}
			got = append(got, event)
		default:
			return got
		}
	}
}

func TestAGuestWaitingInARoomGetsItBack(t *testing.T) {
	r, _, _ := setup(t, 10)

	first, err := r.Open(host, "fr", shortRules)
	require.NoError(t, err)
	second, err := r.Open(host, "de", shortRules)
	require.NoError(t, err)

	assert.Equal(t, first, second)
}

func TestAFullServerOpensNoRoom(t *testing.T) {
	r, _, _ := setup(t, 1)
	_, err := r.Open(host, "fr", shortRules)
	require.NoError(t, err)

	_, err = r.Open(match.Player{Guest: "guest-2", Name: "Guest 2000"}, "fr", shortRules)

	require.ErrorIs(t, err, rooms.ErrFull)
}

func TestAListenerHearsTheStartTheTakesAndTheEnd(t *testing.T) {
	r, g, c := setup(t, 10)
	id, err := r.Open(host, "fr", shortRules)
	require.NoError(t, err)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	assert.Equal(t, match.Countdown, subscription.State.Phase)

	c.pass(10 * time.Second)
	r.Tick()
	paris, _ := g.Capital("fr")
	take, err := r.Click(id, host.Guest, g.Touching(paris)[0])
	require.NoError(t, err)

	events := drain(subscription.Events)
	require.NotEmpty(t, events)
	require.NotNil(t, events[0].State)
	assert.Equal(t, match.Playing, events[0].State.Phase)
	assert.Contains(t, events, rooms.Event{Take: &take})

	c.pass(time.Minute)
	r.Tick()
	events = drain(subscription.Events)
	require.NotEmpty(t, events)
	last := events[len(events)-1]
	require.NotNil(t, last.End)
	assert.Equal(t, 1, last.End.Tiles[0])
	assert.Len(t, last.End.Result.Ranking, 2)
}

func TestAnEndedRoomGoesAfterAWhile(t *testing.T) {
	r, _, c := setup(t, 10)
	id, err := r.Open(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	c.pass(time.Minute)
	r.Tick()

	late, err := r.Listen(id)
	require.NoError(t, err)
	require.NotNil(t, late.Ended)
	assert.Equal(t, match.Ended, late.State.Phase)

	c.pass(2 * time.Minute)
	r.Tick()

	_, open := <-late.Events
	assert.False(t, open)
	_, err = r.Listen(id)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
}
