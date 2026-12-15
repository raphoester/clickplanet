package practice_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/practice"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada  = minigame.AccountID{15: 1}
	bob  = minigame.AccountID{15: 2}
	cleo = minigame.AccountID{15: 3}
	ohio = minigame.Province{Board: "earth-2", ID: 173}
)

type game struct {
	played  chan minigame.Setup
	endless bool
	panics  bool
}

func (g game) Play(ctx context.Context, setup minigame.Setup) (minigame.Ranking, error) {
	g.played <- setup
	if g.panics {
		panic("index out of range [-1]")
	}
	if g.endless {
		<-ctx.Done()
		return nil, fmt.Errorf("the match stopped: %w", ctx.Err())
	}
	ranking := make(minigame.Ranking, 0, len(setup.Teams))
	for _, team := range setup.Teams {
		ranking = append(ranking, minigame.Standing{Country: team.Country})
	}
	return ranking, nil
}

type book struct {
	mu   sync.Mutex
	kept []records.Record
}

func (b *book) Record(_ context.Context, record records.Record) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.kept = append(b.kept, record)
	return nil
}

func (b *book) records() []records.Record {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]records.Record(nil), b.kept...)
}

type idle struct{}

func (idle) Playing(minigame.AccountID) bool { return false }

type playing struct{ account minigame.AccountID }

func (p playing) Playing(account minigame.AccountID) bool { return account == p.account }

type flags struct{}

func (flags) Playable(_ context.Context, country minigame.Country) (bool, error) {
	return country != "zz", nil
}

type hub struct{}

func (hub) Tell(minigame.AccountID, live.Event) {}

type fixture struct {
	practice *practice.Practice
	played   chan minigame.Setup
	book     *book
	clock    *cptime.FixedClock
	failed   chan error
}

func newFixture(enabled bool) fixture {
	return newFixtureOf(enabled, false)
}

func newFixtureOf(enabled, endless bool) fixture {
	return newFixtureWith(enabled, game{endless: endless})
}

func newFixtureWith(enabled bool, played game) fixture {
	played.played = make(chan minigame.Setup, 4)
	clock := cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	shelf := &book{}
	config := practice.Config{Enabled: enabled, Province: ohio, StartDelay: 5 * time.Second}
	return fixture{
		practice: practice.New(config, played, records.Planes, shelf, flags{}, idle{}, hub{}, clock),
		played:   played.played, book: shelf, clock: clock, failed: make(chan error, 4),
	}
}

func (f fixture) run(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		f.practice.Runner(func(err error) { f.failed <- err }).Run(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
}

func TestTwoCountriesSeatedStartFiveSecondsLater(t *testing.T) {
	f := newFixture(true)
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))
	require.Nil(t, f.practice.State(ada).StartsAt)
	require.NoError(t, f.practice.Join(t.Context(), bob, "de"))

	startsAt := f.practice.State(ada).StartsAt
	require.NotNil(t, startsAt)
	assert.Equal(t, f.clock.Now().Add(5*time.Second), *startsAt)
	f.run(t)
	time.Sleep(300 * time.Millisecond)
	assert.Empty(t, f.played)
	f.clock.Advance(5 * time.Second)

	setup := <-f.played
	assert.Equal(t, ohio, setup.Province)
	assert.Equal(t, []minigame.Team{
		{Country: "fr", Players: []minigame.AccountID{ada}},
		{Country: "de", Players: []minigame.AccountID{bob}},
	}, setup.Teams)
	assert.Eventually(t, func() bool { return len(f.book.records()) == 1 }, time.Second, 10*time.Millisecond)
	assert.Equal(t, setup.Match, f.book.records()[0].Match)
	assert.Equal(t, records.Planes, f.book.records()[0].Kind)
	assert.False(t, f.practice.State(ada).Seated)
}

func TestOneCountryAloneWaits(t *testing.T) {
	f := newFixture(true)
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))

	assert.Nil(t, f.practice.State(ada).StartsAt)
}

func TestACountryFliesOnePilot(t *testing.T) {
	f := newFixture(true)
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))

	assert.ErrorIs(t, f.practice.Join(t.Context(), bob, "fr"), practice.ErrCountryTaken)
	assert.False(t, f.practice.State(bob).Seated)
}

func TestTheRoomSeatsTwoPilots(t *testing.T) {
	f := newFixture(true)
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))
	require.NoError(t, f.practice.Join(t.Context(), bob, "de"))

	assert.ErrorIs(t, f.practice.Join(t.Context(), cleo, "it"), practice.ErrFull)
	require.NoError(t, f.practice.Join(t.Context(), ada, "es"))
}

func TestALeaveBelowTwoCountriesStopsTheCountdown(t *testing.T) {
	f := newFixture(true)
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))
	require.NoError(t, f.practice.Join(t.Context(), bob, "de"))

	f.practice.Leave(bob)

	assert.Nil(t, f.practice.State(ada).StartsAt)
	assert.False(t, f.practice.State(bob).Seated)
}

func TestTheSwitchOffRefusesEverySeat(t *testing.T) {
	f := newFixture(false)

	assert.ErrorIs(t, f.practice.Join(t.Context(), ada, "fr"), practice.ErrClosed)
	assert.False(t, f.practice.State(ada).Open)
}

func TestASeatNamesItsCountry(t *testing.T) {
	f := newFixture(true)

	assert.ErrorIs(t, f.practice.Join(t.Context(), ada, ""), practice.ErrNoCountry)
}

func TestACountryNoPlayerMayPlayForIsRefused(t *testing.T) {
	f := newFixture(true)

	assert.ErrorIs(t, f.practice.Join(t.Context(), ada, "zz"), practice.ErrNotPlayable)
	assert.False(t, f.practice.State(ada).Seated)
}

func TestAWithdrawnPilotLeavesItsSeat(t *testing.T) {
	f := newFixture(true)
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))
	require.NoError(t, f.practice.Join(t.Context(), bob, "de"))

	f.practice.Withdraw(bob, cleo)

	assert.False(t, f.practice.State(bob).Seated)
	assert.True(t, f.practice.State(ada).Seated)
	assert.Nil(t, f.practice.State(ada).StartsAt)
}

func TestAWithdrawnPilotsMatchEndsUnrecorded(t *testing.T) {
	f := newFixtureOf(true, true)
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))
	require.NoError(t, f.practice.Join(t.Context(), bob, "de"))
	f.clock.Advance(5 * time.Second)
	f.run(t)
	<-f.played

	f.practice.Withdraw(bob)

	assert.Eventually(t, func() bool { return f.practice.Join(t.Context(), ada, "fr") == nil }, time.Second, 10*time.Millisecond,
		"the match stopped: ada may sit again")
	assert.Empty(t, f.book.records())
	assert.Empty(t, f.failed, "a withdrawal is no failure")
}

func TestAPanicInAPracticeMatchFailsItAndFreesItsPilots(t *testing.T) {
	f := newFixtureWith(true, game{panics: true})
	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"))
	require.NoError(t, f.practice.Join(t.Context(), bob, "de"))
	f.clock.Advance(5 * time.Second)
	f.run(t)
	<-f.played

	require.ErrorIs(t, <-f.failed, practice.ErrPanicked)

	require.NoError(t, f.practice.Join(t.Context(), ada, "fr"), "ada may sit again")
	assert.Empty(t, f.book.records())
}

func TestAPilotInAMatchOfAnyGameIsNotSeated(t *testing.T) {
	config := practice.Config{Enabled: true, Province: ohio, StartDelay: 5 * time.Second}
	room := practice.New(config, game{played: make(chan minigame.Setup, 1)}, records.Loops, &book{}, flags{},
		practice.AnyOf{idle{}, playing{account: ada}}, hub{}, cptime.NewFixedClock(time.Now()))

	err := room.Join(t.Context(), ada, "fr")

	require.ErrorIs(t, err, practice.ErrInMatch)
	assert.Empty(t, room.State(ada).Seats)
	require.NoError(t, room.Join(t.Context(), bob, "de"))
}

func TestARoomTellsItsGame(t *testing.T) {
	f := newFixture(true)

	assert.Equal(t, records.Planes, f.practice.State(ada).Kind)
}
