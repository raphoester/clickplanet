package booked_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada  = minigame.AccountID{15: 1}
	bob  = minigame.AccountID{15: 2}
	cleo = minigame.AccountID{15: 3}
	ohio = minigame.Province{Board: "earth-2", ID: 173}
)

var (
	errCrashed = errors.New("the match crashed")
	errDown    = errors.New("postgres is down")
)

type game struct {
	release chan struct{}
	fail    bool
	panics  bool
}

func (g game) Play(ctx context.Context, setup minigame.Setup) (minigame.Ranking, error) {
	select {
	case <-g.release:
	case <-ctx.Done():
		return nil, fmt.Errorf("the game stopped: %w", ctx.Err())
	}
	if g.fail {
		return nil, errCrashed
	}
	if g.panics {
		panic("index out of range [-1]")
	}
	ranking := make(minigame.Ranking, 0, len(setup.Teams))
	for i, team := range setup.Teams {
		ranking = append(ranking, minigame.Standing{Country: team.Country, Tiles: 10 - i})
	}
	return ranking, nil
}

type book struct {
	mu   sync.Mutex
	kept map[minigame.MatchID]minigame.Ranking
	// The next writes that fail.
	failures int
}

func (b *book) Record(_ context.Context, record records.Record) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures > 0 {
		b.failures--
		return errDown
	}
	b.kept[record.Match] = record.Ranking
	return nil
}

func (b *book) written(match minigame.MatchID) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.kept[match]
	return ok
}

func (b *book) Ranking(_ context.Context, match minigame.MatchID) (minigame.Ranking, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.kept[match], nil
}

type pilots struct {
	mu        sync.Mutex
	flying    *cpcolls.Set[minigame.AccountID]
	withdrawn []minigame.AccountID
}

func (p *pilots) Playing(account minigame.AccountID) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.flying.Contains(account)
}

func (p *pilots) Withdraw(accounts ...minigame.AccountID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.withdrawn = append(p.withdrawn, accounts...)
	for _, account := range accounts {
		p.flying.Delete(account)
	}
}

func (p *pilots) withdrawals() []minigame.AccountID {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.withdrawn)
}

type fixture struct {
	booked  *booked.Booked
	pilots  *pilots
	shelf   *book
	release chan struct{}
	failed  chan error
}

func newFixture(t *testing.T, fail bool, flying ...minigame.AccountID) fixture {
	t.Helper()
	return newFixtureOf(t, game{fail: fail}, &book{kept: map[minigame.MatchID]minigame.Ranking{}}, flying...)
}

func newFixtureOf(t *testing.T, played game, shelf *book, flying ...minigame.AccountID) fixture {
	t.Helper()
	release := make(chan struct{})
	played.release = release
	clock := cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	practising := &pilots{flying: cpcolls.NewSet(flying...)}
	f := fixture{
		booked: booked.New(played, records.Planes, shelf,
			booked.Pilots{Matches: practising, Practice: practising}, clock),
		pilots: practising, shelf: shelf, release: release, failed: make(chan error, 16),
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		f.booked.Runner(func(err error) { f.failed <- err }).Run(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return f
}

func setupOf(match minigame.MatchID) minigame.Setup {
	return minigame.Setup{Match: match, Province: ohio, Teams: []minigame.Team{
		{Country: "fr", Players: []minigame.AccountID{ada}},
		{Country: "de", Players: []minigame.AccountID{bob}},
	}}
}

func TestABookedMatchRunsThenAnswersItsRanking(t *testing.T) {
	f := newFixture(t, false)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))

	_, ended, err := f.booked.Where(t.Context(), match)
	require.NoError(t, err)
	assert.False(t, ended)

	close(f.release)
	assert.Eventually(t, func() bool {
		_, ended, err := f.booked.Where(t.Context(), match)
		return err == nil && ended
	}, time.Second, 10*time.Millisecond)
	ranking, _, err := f.booked.Where(t.Context(), match)
	require.NoError(t, err)
	assert.Equal(t, minigame.Ranking{{Country: "fr", Tiles: 10}, {Country: "de", Tiles: 9}}, ranking)
}

func TestBookingTwiceRunsOneMatch(t *testing.T) {
	f := newFixture(t, false)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	close(f.release)
	assert.Eventually(t, func() bool {
		_, ended, err := f.booked.Where(t.Context(), match)
		return err == nil && ended
	}, time.Second, 10*time.Millisecond)

	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	_, ended, err := f.booked.Where(t.Context(), match)
	require.NoError(t, err)
	assert.True(t, ended)
}

func TestAMatchThatFailedIsUnknown(t *testing.T) {
	f := newFixture(t, true)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	close(f.release)
	require.ErrorIs(t, <-f.failed, errCrashed)

	_, _, err := f.booked.Where(t.Context(), match)
	require.ErrorIs(t, err, booked.ErrUnknown)
}

func TestAMatchNeverBookedIsUnknown(t *testing.T) {
	f := newFixture(t, false)
	_, _, err := f.booked.Where(t.Context(), minigame.NewMatchID())
	require.ErrorIs(t, err, booked.ErrUnknown)
}

func TestBookingTakesThePlayersOutOfPractice(t *testing.T) {
	f := newFixture(t, false, bob)
	match := minigame.NewMatchID()

	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))

	assert.Equal(t, []minigame.AccountID{ada, bob}, f.pilots.withdrawals())
	close(f.release)
	assert.Eventually(t, func() bool {
		_, ended, err := f.booked.Where(t.Context(), match)
		return err == nil && ended
	}, time.Second, 10*time.Millisecond, "bob's practice match stopped: the booked one played")
}

func TestAPlayerBookedTwiceIsBusy(t *testing.T) {
	f := newFixture(t, false)
	require.NoError(t, f.booked.Book(t.Context(), setupOf(minigame.NewMatchID())))
	other := minigame.Setup{Match: minigame.NewMatchID(), Province: ohio, Teams: []minigame.Team{
		{Country: "fr", Players: []minigame.AccountID{ada}},
		{Country: "it", Players: []minigame.AccountID{cleo}},
	}}
	require.ErrorIs(t, f.booked.Book(t.Context(), other), booked.ErrBusy)
}

func TestAWrongSetupIsRefused(t *testing.T) {
	f := newFixture(t, false)
	setup := setupOf(minigame.NewMatchID())
	setup.Teams = setup.Teams[:1]
	require.ErrorIs(t, f.booked.Book(t.Context(), setup), minigame.ErrTooFewTeams)
}

func (f fixture) ended(t *testing.T, match minigame.MatchID) bool {
	t.Helper()
	_, ended, err := f.booked.Where(t.Context(), match)
	return err == nil && ended
}

func TestAStoppedMatchFreesItsPlayersAtOnceAndIsNeverRecorded(t *testing.T) {
	f := newFixture(t, false)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	time.Sleep(300 * time.Millisecond)

	f.booked.Stop(match)

	require.NoError(t, f.booked.Book(t.Context(), setupOf(minigame.NewMatchID())),
		"ada and bob are free for the next clash's match at once")
	_, _, err := f.booked.Where(t.Context(), match)
	require.ErrorIs(t, err, booked.ErrUnknown)
	close(f.release)
	time.Sleep(300 * time.Millisecond)
	assert.False(t, f.shelf.written(match), "a stopped match is never recorded")
	assert.Empty(t, f.failed, "a stop is no failure")
}

func TestAMatchStoppedBeforeItStartedNeverStarts(t *testing.T) {
	f := newFixture(t, false)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))

	f.booked.Stop(match)
	f.booked.Stop(match)

	close(f.release)
	time.Sleep(300 * time.Millisecond)
	assert.False(t, f.shelf.written(match))
	assert.Empty(t, f.failed)
}

func TestAPanicInAMatchFailsItAndFreesItsPlayers(t *testing.T) {
	f := newFixtureOf(t, game{panics: true}, &book{kept: map[minigame.MatchID]minigame.Ranking{}})
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	close(f.release)

	require.ErrorIs(t, <-f.failed, booked.ErrPanicked)

	_, _, err := f.booked.Where(t.Context(), match)
	require.ErrorIs(t, err, booked.ErrUnknown, "the clash learns its match is lost")
	require.NoError(t, f.booked.Book(t.Context(), setupOf(minigame.NewMatchID())), "ada and bob are free")
}

func TestAResultIsWrittenAgainUntilItLands(t *testing.T) {
	shelf := &book{kept: map[minigame.MatchID]minigame.Ranking{}, failures: 3}
	f := newFixtureOf(t, game{}, shelf)
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	close(f.release)

	require.ErrorIs(t, <-f.failed, errDown)
	assert.True(t, f.ended(t, match), "the result answers while its write fails")
	require.NoError(t, f.booked.Book(t.Context(), setupOf(minigame.NewMatchID())), "ada and bob are free")

	assert.Eventually(t, func() bool { return shelf.written(match) }, 3*time.Second, 10*time.Millisecond)
	ranking, ended, err := f.booked.Where(t.Context(), match)
	require.NoError(t, err)
	assert.True(t, ended)
	assert.Equal(t, minigame.Ranking{{Country: "fr", Tiles: 10}, {Country: "de", Tiles: 9}}, ranking)
}
