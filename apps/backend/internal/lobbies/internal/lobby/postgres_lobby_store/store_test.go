package postgres_lobby_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/postgres_lobby_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada  = lobby.AccountID{15: 1}
	bob  = lobby.AccountID{15: 2}
	cleo = lobby.AccountID{15: 3}
	now  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ohio = lobby.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: 250, Centre: 77}
)

func rules(t *testing.T) lobby.Rules {
	t.Helper()
	kept, err := lobby.RulesOf(lobby.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 3, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
	})
	require.NoError(t, err)
	return kept
}

type fixture struct {
	db    *cppg.Postgres
	store *postgres_lobby_store.Store
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := cppgtest.StartServer(t).OpenNewSchema(t, "lobbies", migrations.FS)
	return fixture{db: db, store: postgres_lobby_store.New(db)}
}

func (f fixture) save(t *testing.T, l *lobby.Lobby) {
	t.Helper()
	require.NoError(t, f.store.Save(t.Context(), l))
}

func (f fixture) read(t *testing.T, id lobby.ID) *lobby.Lobby {
	t.Helper()
	l, err := f.store.Lobby(t.Context(), id)
	require.NoError(t, err)
	return l
}

type equator struct{}

func (equator) Position(tile lobby.TileID) (lobby.Vec3, bool) {
	return lobby.Vec3{X: 1, Y: float64(tile) / 1000}, true
}

func TestALobbyReadsAsItWasKeptInEveryPhase(t *testing.T) {
	f := newFixture(t)
	l, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 1, 2, rules(t), now)
	require.NoError(t, err)
	f.save(t, l)
	assert.Equal(t, l.Snapshot(), f.read(t, l.Snapshot().ID).Snapshot())

	require.NoError(t, l.Join(bob, "de", rules(t)))
	require.NoError(t, l.Join(cleo, "it", rules(t)))
	require.NoError(t, l.Kick(ada, cleo))
	require.NoError(t, l.SetBet(bob, lobby.Bet{Epicentre: 9, Count: 1}, "earth-2", rules(t)))
	require.NoError(t, l.MarkReady(ada))
	require.NoError(t, l.MarkReady(bob))
	require.NoError(t, l.Lock(ada))
	f.save(t, l)
	assert.Equal(t, l.Snapshot(), f.read(t, l.Snapshot().ID).Snapshot())

	for _, player := range l.Unheld() {
		lock := lobby.NewLockID()
		tiles := []lobby.TileID{player.Bet.Epicentre, player.Bet.Epicentre + 1}[:player.Bet.Count]
		require.NoError(t, l.Hold(player.Account, lock, tiles))
		require.NoError(t, l.Confirm(lock, now, rules(t)))
	}
	require.NoError(t, l.Start())
	require.NoError(t, l.Plan([]lobby.Country{"de", "fr"}, equator{}))
	f.save(t, l)
	assert.Equal(t, l.Snapshot(), f.read(t, l.Snapshot().ID).Snapshot())

	require.NoError(t, l.Finish(now.Add(time.Minute)))
	f.save(t, l)
	kept := f.read(t, l.Snapshot().ID).Snapshot()
	assert.Equal(t, l.Snapshot(), kept)
	assert.Equal(t, []lobby.Gift{{From: ada, To: bob, Tiles: 2}}, kept.Gifts)
}

func TestAnUnknownLobbyIsNotFound(t *testing.T) {
	_, err := newFixture(t).store.Lobby(t.Context(), lobby.NewID())
	require.ErrorIs(t, err, lobby.ErrNotFound)
}

func TestAnAccountWaitsInOneLobbyAtATime(t *testing.T) {
	f := newFixture(t)
	first, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 1, 0, rules(t), now)
	require.NoError(t, err)
	f.save(t, first)

	waiting, ok, err := f.store.Waiting(t.Context(), ada)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, first.Snapshot().ID, waiting)

	second, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 1, 0, rules(t), now)
	require.NoError(t, err)
	require.Error(t, f.store.Save(t.Context(), second), "the table refuses a second lobby")

	require.NoError(t, first.Leave(ada, now))
	f.save(t, first)
	f.save(t, second)
	waiting, _, err = f.store.Waiting(t.Context(), ada)
	require.NoError(t, err)
	assert.Equal(t, second.Snapshot().ID, waiting)
	_, ok, err = f.store.Waiting(t.Context(), bob)
	require.NoError(t, err)
	assert.False(t, ok)
}

// A lobby of ada against bob, locked at at, cancelled or not.
func (f fixture) battle(t *testing.T, at time.Time, cancelled bool) {
	t.Helper()
	l, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 1, 0, rules(t), at)
	require.NoError(t, err)
	require.NoError(t, l.Join(bob, "de", rules(t)))
	require.NoError(t, l.MarkReady(ada))
	require.NoError(t, l.MarkReady(bob))
	require.NoError(t, l.Lock(ada))
	require.True(t, l.Seal(at, rules(t)))
	require.NoError(t, l.Start())
	if cancelled {
		require.NoError(t, l.Cancel(lobby.MatchLost, at))
	} else {
		require.NoError(t, l.Plan([]lobby.Country{"fr", "de"}, equator{}))
		require.NoError(t, l.Finish(at))
	}
	f.save(t, l)
}

func TestTheDaysBattlesCountUnlessCancelled(t *testing.T) {
	f := newFixture(t)
	f.battle(t, now, false)
	f.battle(t, now.Add(-time.Hour), false)
	f.battle(t, now, true)
	f.battle(t, now.Add(-16*time.Hour), false)

	organiser, err := f.store.Allowance(t.Context(), ada, now)
	require.NoError(t, err)
	assert.Equal(t, lobby.Allowance{Organised: 2}, organiser, "the one locked before 21:00 yesterday is yesterday's")
	joiner, err := f.store.Allowance(t.Context(), bob, now)
	require.NoError(t, err)
	assert.Equal(t, lobby.Allowance{Joined: 2}, joiner)
}

func TestTheReconcilerDrivesTheLobbiesBetweenTheLockAndTheEnd(t *testing.T) {
	f := newFixture(t)
	open, err := lobby.Open(lobby.NewID(), ada, "fr", ohio, 1, 0, rules(t), now)
	require.NoError(t, err)
	f.save(t, open)
	f.battle(t, now, false)
	locking, err := lobby.Open(lobby.NewID(), cleo, "it", ohio, 1, 0, rules(t), now.Add(time.Second))
	require.NoError(t, err)
	require.NoError(t, locking.Join(bob, "de", rules(t)))
	require.NoError(t, locking.MarkReady(cleo))
	require.NoError(t, locking.MarkReady(bob))
	require.NoError(t, locking.Lock(cleo))
	f.save(t, locking)

	driven, err := f.store.Driven(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []lobby.ID{locking.Snapshot().ID}, driven)
}
