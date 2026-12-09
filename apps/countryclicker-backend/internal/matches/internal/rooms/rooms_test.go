package rooms_test

import (
	"slices"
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
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	c := &clock{at: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	return rooms.New([]*ground.Ground{g}, maxRooms, c.now, &milestones{}, rooms.Observer{}, rooms.NewMemoryStore()), g, c
}

type reached struct {
	guest     string
	milestone rooms.Milestone
}

type milestones struct {
	mu     sync.Mutex
	seen   []reached
	played []string
}

func (m *milestones) Played(_ match.ID, board string, _ time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.played = append(m.played, board)
}

func (m *milestones) Reached(guest string, milestone rooms.Milestone, _ match.ID, _ int, _ time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seen = append(m.seen, reached{guest: guest, milestone: milestone})
}

var (
	shortRules = rules.Rules{
		Seats: 4, SeatsPerNation: 2, Length: time.Minute, Countdown: 10 * time.Second, RematchCountdown: 5 * time.Second,
		ClicksPerSec: 100, ClickBurst: 1000, EnemyClickCost: 1, Bots: rules.Hard, NearKm: 1500, CapitalsApart: 6, CapitalShields: 10,
		Loot: rules.TheLoot(), Size: rules.Medium, KnockOut: rules.Blank,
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

	first, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	second, err := r.Play(host, "de", shortRules)
	require.NoError(t, err)

	assert.Equal(t, first, second)
}

func TestAFullServerOpensNoRoom(t *testing.T) {
	r, _, _ := setup(t, 1)
	_, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	_, err = r.Play(match.Player{Guest: "guest-2", Name: "Guest 2000"}, "jp", shortRules)
	require.NoError(t, err)

	_, err = r.Play(match.Player{Guest: "guest-3", Name: "Guest 3000"}, "br", shortRules)

	require.ErrorIs(t, err, rooms.ErrFull)
}

func TestAListenerHearsTheStartTheTakesAndTheEnd(t *testing.T) {
	r, g, c := setup(t, 10)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	assert.Equal(t, match.Countdown, subscription.State.Phase)

	c.pass(10 * time.Second)
	r.Tick()
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	require.NoError(t, click(r, id, host.Guest, tile, match.Use{}))

	events := drain(subscription.Events)
	require.NotEmpty(t, events)
	require.NotNil(t, events[0].State)
	assert.Equal(t, match.Playing, events[0].State.Phase)
	require.NotNil(t, events[1].Take)
	assert.Equal(t, tile, events[1].Take.Tile)

	c.pass(time.Minute)
	r.Tick()
	events = drain(subscription.Events)
	require.NotEmpty(t, events)
	last := events[len(events)-1]
	require.NotNil(t, last.End)
	assert.Equal(t, 1, last.End.Seats[0].Taken)
	assert.Equal(t, host.Guest, last.End.Seats[0].Guest)
	assert.Len(t, last.End.Ranking, 2)
}

func TestAResultStaysWhileAPageShowsItAndGoesAWhileAfter(t *testing.T) {
	r, _, c := setup(t, 10)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	c.pass(time.Minute)
	r.Tick()

	late, err := r.Listen(id)
	require.NoError(t, err)
	require.NotNil(t, late.Ended)
	assert.Equal(t, match.Ended, late.State.Phase)
	c.pass(time.Hour)
	r.Tick()
	require.NoError(t, r.Keep(t.Context()))
	still, err := r.Listen(id)
	require.NoError(t, err, "a page still shows the result")
	still.Close()

	late.Close()
	c.pass(2*time.Minute - time.Second)
	r.Tick()
	current, ok := r.Current(host.Guest)
	require.True(t, ok, "a page that reconnects finds its result")
	assert.Equal(t, id, current)

	c.pass(time.Second)
	r.Tick()
	require.NoError(t, r.Keep(t.Context()))
	r.Tick()
	_, err = r.Listen(id)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
	_, ok = r.Current(host.Guest)
	assert.False(t, ok)
}

func TestAGuestsStepsAreHeardOnceEach(t *testing.T) {
	board, err := cpboards.Named(cpboards.Files(), "d100")
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	c := &clock{at: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	heard := &milestones{}
	r := rooms.New([]*ground.Ground{g}, 10, c.now, heard, rooms.Observer{}, rooms.NewMemoryStore())
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()

	paris, _ := g.Capital("fr")
	owned := []ground.Tile{paris}
	for len(owned) <= 12 {
		c.pass(time.Second)
		owned = append(owned, clickNext(r, g, id, owned))
	}
	c.pass(time.Minute)
	r.Tick()

	assert.Equal(t, []reached{
		{host.Guest, rooms.MatchStarted},
		{host.Guest, rooms.FirstClick},
		{host.Guest, rooms.TenClicks},
		{host.Guest, rooms.MatchFinished},
	}, heard.seen)
}

func TestAPlayerTheServerIsFullOfResultsStillOpensARoom(t *testing.T) {
	r, _, c := setup(t, 1)
	_, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	c.pass(time.Minute)
	r.Tick()

	_, err = r.Play(match.Player{Guest: "guest-2", Name: "Guest 2000"}, "jp", shortRules)

	require.NoError(t, err)
}

func clickNext(r *rooms.Rooms, g *ground.Ground, id match.ID, owned []ground.Tile) ground.Tile {
	for _, tile := range owned {
		for _, next := range g.Touching(tile) {
			if slices.Contains(owned, next) {
				continue
			}
			if err := click(r, id, host.Guest, next, match.Use{}); err == nil {
				return next
			}
		}
	}
	return 0
}
