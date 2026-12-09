package rooms_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func TestEveryEventCountsOneWhateverItsKind(t *testing.T) {
	r, g, c := setup(t, 10)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()

	c.pass(10 * time.Second)
	r.Tick()
	paris, _ := g.Capital("fr")
	tile := g.Touching(paris)[0]
	r.PutBox(id, tile)
	require.NoError(t, click(r, id, host.Guest, tile, match.Use{}))
	r.Give(id, 0, match.Charges{Refills: 1})
	_, err = r.UseRefill(id, host.Guest)
	require.NoError(t, err)
	heard := drain(subscription.Events)
	for range 60 {
		c.pass(time.Second)
		r.Tick()
		heard = append(heard, drain(subscription.Events)...)
	}

	var states, takes, loots, drops, refills, ends int
	for i, event := range heard {
		require.Equal(t, subscription.Seq+uint64(i)+1, event.Seq, "event %d", i)
		switch {
		case event.State != nil:
			states++
		case event.Take != nil:
			takes++
		case event.Loot != nil:
			loots++
		case event.Dropped != nil:
			drops++
		case event.Refill != nil:
			refills++
		case event.End != nil:
			ends++
		}
	}
	assert.Positive(t, states)
	assert.Positive(t, takes)
	assert.Positive(t, loots)
	assert.Positive(t, drops)
	assert.Equal(t, 1, refills)
	assert.Equal(t, 1, ends)

	late, err := r.Listen(id)
	require.NoError(t, err)
	defer late.Close()
	assert.Equal(t, heard[len(heard)-1].Seq, late.Seq, "a stream that opens carries the count as it opened")
}

func TestTheClockIsTheTimeThePhaseHasLeft(t *testing.T) {
	r, _, c := setup(t, 10)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	subscription, err := r.Listen(id)
	require.NoError(t, err)
	defer subscription.Close()
	assert.Equal(t, rooms.Clock{Runs: true, Left: 10 * time.Second}, subscription.State.Clock)

	c.pass(4 * time.Second)
	assert.Equal(t, rooms.Clock{Runs: true, Left: 6 * time.Second}, subscription.Clock())

	require.NoError(t, r.Stop(id, host.Guest))
	assert.Equal(t, rooms.Clock{}, subscription.Clock(), "a countdown its owner holds has no time left to tell")
	require.NoError(t, r.Restart(id, host.Guest))
	c.pass(10 * time.Second)
	r.Tick()
	c.pass(15 * time.Second)
	assert.Equal(t, rooms.Clock{Runs: true, Left: 45 * time.Second}, subscription.Clock())
	var last rooms.State
	for _, event := range drain(subscription.Events) {
		if event.State != nil {
			last = *event.State
		}
	}
	assert.Equal(t, match.Playing, last.Phase)
	assert.Equal(t, rooms.Clock{Runs: true, Left: time.Minute}, last.Clock)

	c.pass(45 * time.Second)
	r.Tick()
	assert.Equal(t, rooms.Clock{}, subscription.Clock())
}

func TestAListenerCutForFallingBehindIsToldOnce(t *testing.T) {
	_, g, c := setup(t, 10)
	var cuts []int64
	var backlogs []int
	observer := rooms.Observer{OnCut: func(listeners int64, backlog int) {
		cuts, backlogs = append(cuts, listeners), append(backlogs, backlog)
	}}
	r := rooms.New([]*ground.Ground{g}, 10, c.now, &milestones{}, observer, rooms.NewMemoryStore())
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	slow, err := r.Listen(id)
	require.NoError(t, err)
	defer slow.Close()
	reading, err := r.Listen(id)
	require.NoError(t, err)
	defer reading.Close()

	for i := range 513 {
		r.Rename(host.Guest, fmt.Sprintf("Guest %d", i))
		drain(reading.Events)
	}

	got := 0
	for range slow.Events {
		got++
	}
	assert.Equal(t, 512, got, "the listener behind is closed, not skipped")
	r.ReportCut()
	r.ReportCut()
	assert.Equal(t, []int64{1}, cuts, "nothing cut, nothing told")
	assert.Equal(t, []int{512}, backlogs)
}

type stuckStore struct {
	*rooms.MemoryStore
	entered chan struct{}
	release chan struct{}
}

func (s *stuckStore) Keep(ctx context.Context, batch rooms.Batch) error {
	select {
	case s.entered <- struct{}{}:
	default:
	}
	<-s.release
	return s.MemoryStore.Keep(ctx, batch) //nolint:wrapcheck // a test's pass-through.
}

func TestAKeepThatHangsStopsNoCountdown(t *testing.T) {
	_, g, c := setup(t, 10)
	store := &stuckStore{MemoryStore: rooms.NewMemoryStore(), entered: make(chan struct{}, 1), release: make(chan struct{})}
	r := rooms.New([]*ground.Ground{g}, 10, c.now, &milestones{}, rooms.Observer{}, store)
	id, err := r.Play(host, "fr", shortRules)
	require.NoError(t, err)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Runner().Run(ctx)
	}()
	select {
	case <-store.entered:
	case <-time.After(10 * time.Second):
		require.Fail(t, "no keep ran")
	}

	c.pass(10 * time.Second)

	assert.Eventually(t, func() bool { return stateOf(t, r, id).Phase == match.Playing }, 5*time.Second,
		20*time.Millisecond, "the match starts while the store hangs")
	close(store.release)
	stop()
	<-done
}

func TestARoomThatDoesNotRestoreIsSkippedLoggedAndDeleted(t *testing.T) {
	grounds := everyBoard(t)
	c := &clock{at: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}
	store := rooms.NewMemoryStore()
	r := rooms.New(listOf(grounds), 10, c.now, &milestones{}, rooms.Observer{}, store)
	huge, err := r.Play(guest(1), "fr", twelveSeats)
	require.NoError(t, err)
	require.NoError(t, r.Configure(huge, guest(1).Guest, sized(rules.Huge)))
	require.NoError(t, r.Stop(huge, guest(1).Guest))
	medium, err := r.Play(guest(2), "jp", twelveSeats)
	require.NoError(t, err)
	require.NotEqual(t, huge, medium)
	require.NoError(t, r.Keep(t.Context()))

	var logs bytes.Buffer
	onlyD100 := rooms.New([]*ground.Ground{grounds["d100"]}, 10, c.now, &milestones{}, rooms.Observer{}, store)
	require.NoError(t, onlyD100.Load(t.Context(), slog.New(slog.NewTextHandler(&logs, nil))),
		"one room that does not restore stops no boot")

	assert.Contains(t, logs.String(), "level=ERROR")
	assert.Contains(t, logs.String(), huge.String())
	assert.Equal(t, "d100", stateOf(t, onlyD100, medium).Board)
	_, err = onlyD100.Listen(huge)
	require.ErrorIs(t, err, rooms.ErrNoRoom)
	store.Fail()
	require.ErrorIs(t, onlyD100.Keep(t.Context()), rooms.ErrStoreDown)
	store.Heal()
	require.NoError(t, onlyD100.Keep(t.Context()))
	kept, err := store.Kept(t.Context())
	require.NoError(t, err)
	require.Len(t, kept, 1)
	assert.Equal(t, medium, kept[0].ID)
}
