package postgres_clash_store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/postgres_clash_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada  = clash.AccountID{15: 1}
	bob  = clash.AccountID{15: 2}
	cleo = clash.AccountID{15: 3}
	now  = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	ohio = clash.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: 250, Centre: 77}
)

func rules(t *testing.T) clash.Rules {
	t.Helper()
	kept, err := clash.RulesOf(clash.RulesSnapshot{
		OrganiserLevel: 12, RegionSharePercent: 50, LeastRegionTiles: 200, MostBet: 1000, MostTeamSize: 5,
		MostCountries: 3, FreeOrganised: 3, FreeJoined: 10, StartDelay: 5 * time.Second,
		Games: []clash.Game{clash.GamePlane, clash.GameLoop},
	})
	require.NoError(t, err)
	return kept
}

type fixture struct {
	db    *cppg.Postgres
	store *postgres_clash_store.Store
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := cppgtest.StartServer(t).OpenNewSchema(t, "clashes", migrations.FS)
	return fixture{db: db, store: postgres_clash_store.New(db)}
}

func (f fixture) save(t *testing.T, l *clash.Clash) {
	t.Helper()
	require.NoError(t, f.store.Save(t.Context(), l))
}

func (f fixture) read(t *testing.T, id clash.ID) *clash.Clash {
	t.Helper()
	l, err := f.store.Clash(t.Context(), id)
	require.NoError(t, err)
	return l
}

type equator struct{}

func (equator) Position(tile clash.TileID) (clash.Vec3, bool) {
	return clash.Vec3{X: 1, Y: float64(tile) / 1000}, true
}

func TestAClashReadsAsItWasKeptInEveryPhase(t *testing.T) {
	f := newFixture(t)
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{Count: 2}, []clash.TileID{77, 78}, rules(t), now)
	require.NoError(t, err)
	f.save(t, l)
	assert.Equal(t, l.Snapshot(), f.read(t, l.Snapshot().ID).Snapshot())

	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.Join(cleo, "it", 0, nil, rules(t)))
	require.NoError(t, l.Kick(ada, cleo))
	require.NoError(t, l.SetBet(bob, clash.Bet{Epicentre: 9, Count: 1}, "earth-2", []clash.TileID{9}, rules(t)))
	require.NoError(t, l.MarkReady(ada))
	require.NoError(t, l.MarkReady(bob))
	require.NoError(t, l.Lock(ada))
	f.save(t, l)
	assert.Equal(t, l.Snapshot(), f.read(t, l.Snapshot().ID).Snapshot())

	for _, player := range l.Unheld() {
		lock := clash.NewLockID()
		tiles := []clash.TileID{player.Bet.Epicentre, player.Bet.Epicentre + 1}[:player.Bet.Count]
		require.NoError(t, l.Hold(player.Account, lock, tiles))
		require.NoError(t, l.Confirm(lock, now, rules(t)))
	}
	require.NoError(t, l.Start())
	require.NoError(t, l.Plan([]clash.Country{"de", "fr"}, equator{}))
	f.save(t, l)
	assert.Equal(t, l.Snapshot(), f.read(t, l.Snapshot().ID).Snapshot())

	require.NoError(t, l.Finish(now.Add(time.Minute)))
	f.save(t, l)
	kept := f.read(t, l.Snapshot().ID).Snapshot()
	assert.Equal(t, l.Snapshot(), kept)
	assert.Equal(t, []clash.Gift{{From: ada, To: bob, Tiles: 2}}, kept.Gifts)

	require.NoError(t, l.SeeResult(bob))
	f.save(t, l)
	assert.Equal(t, l.Snapshot(), f.read(t, l.Snapshot().ID).Snapshot())
	assert.True(t, l.Snapshot().Players[1].ResultSeen)
}

func TestAnUnknownClashIsNotFound(t *testing.T) {
	_, err := newFixture(t).store.Clash(t.Context(), clash.NewID())
	require.ErrorIs(t, err, clash.ErrNotFound)
}

func TestAnAccountWaitsInOneClashAtATime(t *testing.T) {
	f := newFixture(t)
	first, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	f.save(t, first)

	waiting, ok, err := f.store.Waiting(t.Context(), ada)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, first.Snapshot().ID, waiting)

	second, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	require.Error(t, f.store.Save(t.Context(), second), "the table refuses a second clash")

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

func (f fixture) clash(t *testing.T, at time.Time, cancelled bool) {
	t.Helper()
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), at)
	require.NoError(t, err)
	require.NoError(t, l.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, l.MarkReady(ada))
	require.NoError(t, l.MarkReady(bob))
	require.NoError(t, l.Lock(ada))
	require.True(t, l.Seal(at, rules(t)))
	require.NoError(t, l.Start())
	if cancelled {
		require.NoError(t, l.Cancel(clash.MatchLost, at))
		l.MatchStopped()
		require.True(t, l.Release(at))
	} else {
		require.NoError(t, l.Plan([]clash.Country{"fr", "de"}, equator{}))
		require.NoError(t, l.Finish(at))
	}
	f.save(t, l)
}

func TestTheDaysClashesCountUnlessCancelled(t *testing.T) {
	f := newFixture(t)
	f.clash(t, now, false)
	f.clash(t, now.Add(-time.Hour), false)
	f.clash(t, now, true)
	f.clash(t, now.Add(-16*time.Hour), false)

	organiser, err := f.store.Allowance(t.Context(), ada, now)
	require.NoError(t, err)
	assert.Equal(t, clash.Allowance{Organised: 2}, organiser, "the one locked before 21:00 yesterday is yesterday's")
	joiner, err := f.store.Allowance(t.Context(), bob, now)
	require.NoError(t, err)
	assert.Equal(t, clash.Allowance{Joined: 2}, joiner)
}

func TestTheReconcilerDrivesTheClashesBetweenTheLockAndTheEnd(t *testing.T) {
	f := newFixture(t)
	open, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	f.save(t, open)
	f.clash(t, now, false)
	locking, err := clash.Open(clash.NewID(), cleo, "it", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now.Add(time.Second))
	require.NoError(t, err)
	require.NoError(t, locking.Join(bob, "de", 0, nil, rules(t)))
	require.NoError(t, locking.MarkReady(cleo))
	require.NoError(t, locking.MarkReady(bob))
	require.NoError(t, locking.Lock(cleo))
	f.save(t, locking)

	driven, err := f.store.Driven(t.Context(), now.Add(-time.Minute))

	require.NoError(t, err)
	assert.Equal(t, []clash.Moving{{Clash: locking.Snapshot().ID, Phase: clash.PhaseLocking}}, driven)
}

func TestAChangedGameAndTeamSizeAreKept(t *testing.T) {
	f := newFixture(t)
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	f.save(t, l)

	require.NoError(t, l.Change(ada, clash.GameLoop, 3, rules(t)))
	f.save(t, l)

	kept := f.read(t, l.Snapshot().ID).Snapshot()
	assert.Equal(t, clash.GameLoop, kept.Game)
	assert.Equal(t, uint32(3), kept.TeamSize)
}

func TestASeatKeepsItsNetworkUntilTheClashIsOver(t *testing.T) {
	f := newFixture(t)
	home, other := clash.NetworkOf("203.0.113.7"), clash.NetworkOf("198.51.100.4")
	l, err := clash.Open(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 1, clash.OpeningBet{}, nil, rules(t), now)
	require.NoError(t, err)
	l.SeatOn(ada, home)
	require.NoError(t, l.JoinFrom(bob, "de", 0, other, nil, rules(t)))
	f.save(t, l)
	kept := f.read(t, l.Snapshot().ID)
	assert.Equal(t, []clash.Network{home, other},
		[]clash.Network{kept.Snapshot().Players[0].Network, kept.Snapshot().Players[1].Network})
	require.ErrorIs(t, kept.JoinFrom(cleo, "it", 0, home, nil, rules(t)), clash.ErrSameNetwork)

	require.NoError(t, l.Cancel(clash.MatchLost, now))
	f.save(t, l)
	ended := f.read(t, l.Snapshot().ID)
	assert.Equal(t, []clash.Network{"", ""},
		[]clash.Network{ended.Snapshot().Players[0].Network, ended.Snapshot().Players[1].Network})
}
