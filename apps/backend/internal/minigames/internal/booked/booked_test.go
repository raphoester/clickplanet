package booked_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada  = minigame.AccountID{15: 1}
	bob  = minigame.AccountID{15: 2}
	cleo = minigame.AccountID{15: 3}
	ohio = minigame.Province{Board: "earth-2", ID: 173}
)

var errCrashed = errors.New("the battle crashed")

type game struct {
	release chan struct{}
	fail    bool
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
	ranking := make(minigame.Ranking, 0, len(setup.Teams))
	for i, team := range setup.Teams {
		ranking = append(ranking, minigame.Standing{Country: team.Country, Tiles: 10 - i})
	}
	return ranking, nil
}

type book struct {
	mu   sync.Mutex
	kept map[minigame.MatchID]minigame.Ranking
}

func (b *book) Record(_ context.Context, record records.Record) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.kept[record.Match] = record.Ranking
	return nil
}

func (b *book) Ranking(_ context.Context, match minigame.MatchID) (minigame.Ranking, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.kept[match], nil
}

type players map[minigame.AccountID]bool

func (p players) Playing(account minigame.AccountID) bool { return p[account] }

type fixture struct {
	booked  *booked.Booked
	release chan struct{}
	failed  chan error
}

func newFixture(t *testing.T, fail bool, playing players) fixture {
	t.Helper()
	release := make(chan struct{})
	shelf := &book{kept: map[minigame.MatchID]minigame.Ranking{}}
	clock := cptime.NewFixedClock(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	f := fixture{
		booked:  booked.New(game{release: release, fail: fail}, records.Planes, shelf, playing, clock),
		release: release, failed: make(chan error, 4),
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
	f := newFixture(t, false, players{})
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
	f := newFixture(t, false, players{})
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
	f := newFixture(t, true, players{})
	match := minigame.NewMatchID()
	require.NoError(t, f.booked.Book(t.Context(), setupOf(match)))
	close(f.release)
	require.ErrorIs(t, <-f.failed, errCrashed)

	_, _, err := f.booked.Where(t.Context(), match)
	require.ErrorIs(t, err, booked.ErrUnknown)
}

func TestAMatchNeverBookedIsUnknown(t *testing.T) {
	f := newFixture(t, false, players{})
	_, _, err := f.booked.Where(t.Context(), minigame.NewMatchID())
	require.ErrorIs(t, err, booked.ErrUnknown)
}

func TestAPlayerInAnotherMatchIsBusy(t *testing.T) {
	f := newFixture(t, false, players{bob: true})
	err := f.booked.Book(t.Context(), setupOf(minigame.NewMatchID()))
	require.ErrorIs(t, err, booked.ErrBusy)
}

func TestAPlayerBookedTwiceIsBusy(t *testing.T) {
	f := newFixture(t, false, players{})
	require.NoError(t, f.booked.Book(t.Context(), setupOf(minigame.NewMatchID())))
	other := minigame.Setup{Match: minigame.NewMatchID(), Province: ohio, Teams: []minigame.Team{
		{Country: "fr", Players: []minigame.AccountID{ada}},
		{Country: "it", Players: []minigame.AccountID{cleo}},
	}}
	require.ErrorIs(t, f.booked.Book(t.Context(), other), booked.ErrBusy)
}

func TestAWrongSetupIsRefused(t *testing.T) {
	f := newFixture(t, false, players{})
	setup := setupOf(minigame.NewMatchID())
	setup.Teams = setup.Teams[:1]
	require.ErrorIs(t, f.booked.Book(t.Context(), setup), minigame.ErrTooFewTeams)
}
