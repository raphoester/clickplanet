package rooms_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
)

func keeping(t *testing.T) (*rooms.Rooms, *rooms.MemoryStore, *ground.Ground, *clock) {
	t.Helper()
	_, g, c := setup(t, 10)
	store := rooms.NewMemoryStore()
	return rooms.New([]*ground.Ground{g}, 10, c.now, &milestones{}, rooms.Observer{}, store), store, g, c
}

func resumed(t *testing.T, store *rooms.MemoryStore, g *ground.Ground, c *clock) *rooms.Rooms {
	t.Helper()
	r := rooms.New([]*ground.Ground{g}, 10, c.now, &milestones{}, rooms.Observer{}, store)
	require.NoError(t, r.Load(t.Context(), slog.New(slog.DiscardHandler)))
	return r
}

func stateOf(t *testing.T, r *rooms.Rooms, id match.ID) match.Snapshot {
	t.Helper()
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	return subscription.State.Snapshot
}

func TestAMatchResumesWithTheTimeItHadLeft(t *testing.T) {
	r, store, g, c := keeping(t)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	require.NoError(t, click(r, id, host.Guest, tile, match.Use{}))
	c.pass(20 * time.Second)
	r.Tick()
	before := stateOf(t, r, id)
	require.NoError(t, r.Keep(t.Context()))

	c.pass(time.Hour)
	again := resumed(t, store, g, c)

	after := stateOf(t, again, id)
	assert.Equal(t, match.Playing, after.Phase)
	assert.Equal(t, c.now().Add(40*time.Second), after.EndsAt)
	assert.Equal(t, before.Owners, after.Owners)
	assert.Equal(t, before.Version, after.Version)
	assert.Equal(t, before.Seats, after.Seats)
	assert.Equal(t, match.Owner(1), after.Owners[tile-1])
	joined, ok := again.Current(host.Guest)
	require.True(t, ok)
	assert.Equal(t, id, joined)

	c.pass(40 * time.Second)
	again.Tick()
	assert.Equal(t, match.Ended, stateOf(t, again, id).Phase)
}

func TestACountdownResumesWithTheTimeItHadLeft(t *testing.T) {
	r, store, g, c := keeping(t)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(4 * time.Second)
	require.NoError(t, r.Keep(t.Context()))

	c.pass(10 * time.Minute)
	again := resumed(t, store, g, c)

	after := stateOf(t, again, id)
	assert.Equal(t, match.Countdown, after.Phase)
	assert.Equal(t, c.now().Add(6*time.Second), after.CountdownEnds)
}

func TestAStopMidMatchKeepsItsLastTakes(t *testing.T) {
	r, store, g, c := keeping(t)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Runner().Run(ctx)
	}()
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	require.NoError(t, click(r, id, host.Guest, tile, match.Use{}))

	stop()
	<-done

	after := stateOf(t, resumed(t, store, g, c), id)
	assert.Equal(t, match.Playing, after.Phase)
	assert.Equal(t, match.Owner(1), after.Owners[tile-1])
}

func TestATakeAKeepMissedIsKeptByTheNext(t *testing.T) {
	r, store, g, c := keeping(t)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	require.NoError(t, click(r, id, host.Guest, tile, match.Use{}))

	store.Fail()
	require.ErrorIs(t, r.Keep(t.Context()), rooms.ErrStoreDown)
	store.Heal()
	require.NoError(t, r.Keep(t.Context()))

	after := stateOf(t, resumed(t, store, g, c), id)
	assert.Equal(t, match.Owner(1), after.Owners[tile-1])
}

func TestAResultIsResumedAndGoesOnceNobodyReadsIt(t *testing.T) {
	r, store, g, c := keeping(t)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	c.pass(10 * time.Second)
	r.Tick()
	paris, _ := g.Capital("fr")
	require.NoError(t, click(r, id, host.Guest, g.Touching(paris)[0], match.Use{}))
	c.pass(time.Minute)
	r.Tick()
	before, err := r.Listen(id)
	require.NoError(t, err)
	require.NoError(t, r.Keep(t.Context()))

	c.pass(time.Hour)
	again := resumed(t, store, g, c)

	after, err := again.Listen(id)
	require.NoError(t, err)
	assert.Equal(t, match.Ended, after.State.Phase)
	assert.Equal(t, before.State.Owners, after.State.Owners)
	require.NotNil(t, after.Ended)
	assert.Equal(t, *before.Ended, *after.Ended)
	current, ok := again.Current(host.Guest)
	require.True(t, ok)
	assert.Equal(t, id, current)
	after.Close()

	c.pass(2 * time.Minute)
	again.Tick()
	store.Fail()
	require.Error(t, again.Keep(t.Context()))
	again.Tick()
	_, err = again.Listen(id)
	require.NoError(t, err, "a room the store still keeps went")

	store.Heal()
	require.NoError(t, again.Keep(t.Context()))
	kept, err := store.Kept(t.Context())
	require.NoError(t, err)
	assert.Empty(t, kept)
	again.Tick()
	_, err = again.Listen(id)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
}
