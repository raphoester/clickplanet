package announce_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players/inmemory_player_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players/usecases/introduce_player_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence/inmemory_visit_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence/usecases/announce_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now   = time.Date(2026, 9, 17, 12, 0, 0, 0, time.UTC)
	ada   = players.AccountID{15: 1}
	guest = players.AccountID{15: 2}
)

type fakeLastSeen struct {
	seen map[players.AccountID]time.Time
	err  error
}

func (f *fakeLastSeen) Seen(_ context.Context, account players.AccountID, at time.Time) error {
	if f.err != nil {
		return f.err
	}
	f.seen[account] = at
	return nil
}

type fixture struct {
	store    *inmemory_player_store.Store
	visits   *inmemory_visit_storage.Storage
	lastSeen *fakeLastSeen
	useCase  *announce_usecase.UseCase
}

func setup(t *testing.T) fixture {
	t.Helper()

	clock := cptime.NewFixedClock(now)
	store := inmemory_player_store.New()
	require.NoError(t, store.SaveProfile(t.Context(), players.NewProfile(ada, "Ada_L", now)))
	visits := inmemory_visit_storage.New(clock)
	introducer := introduce_player_usecase.New(store, players.NewGuestCodes(store, &players.SequentialCodes{}))
	lastSeen := &fakeLastSeen{seen: map[players.AccountID]time.Time{}}

	return fixture{
		store:    store,
		visits:   visits,
		lastSeen: lastSeen,
		useCase:  announce_usecase.New(introducer, visits, lastSeen, cpflags.Codes{}, clock, "pepper"),
	}
}

func TestAnAccountWithAUsernameIsRecordedUnderIt(t *testing.T) {
	f := setup(t)

	err := f.useCase.Execute(t.Context(), announce_usecase.In{Account: ada, Country: "fr", IP: "1.2.3.4"})

	require.NoError(t, err)
	player := players.NamedPlayer(players.ProfileSnapshot{Name: "Ada_L"}.Restore())
	assert.Equal(t, []presence.Visit{
		presence.NewVisit(ada, player, players.TagOf("pepper", "1.2.3.4"), "fr", now).Keyed("1"),
	}, f.visits.Visits())
}

func TestAnAdminIsRecordedAsOne(t *testing.T) {
	f := setup(t)
	f.store.MakeAdmin(ada)

	err := f.useCase.Execute(t.Context(), announce_usecase.In{Account: ada, Country: "fr", IP: "1.2.3.4"})

	require.NoError(t, err)
	require.Len(t, f.visits.Visits(), 1)
	assert.True(t, f.visits.Visits()[0].Player().Admin())
}

func TestAGuestIsRecordedUnderItsCodeWhateverItsAddress(t *testing.T) {
	f := setup(t)

	require.NoError(t, f.useCase.Execute(t.Context(), announce_usecase.In{Account: guest, Country: "de", IP: "1.2.3.4"}))
	require.NoError(t, f.useCase.Execute(t.Context(), announce_usecase.In{Account: guest, Country: "de", IP: "5.6.7.8"}))

	require.Len(t, f.visits.Visits(), 1)
	assert.Equal(t, players.GuestPlayer("000001"), f.visits.Visits()[0].Player(),
		"a new network is not a new name")
}

func TestAnUnknownCountryIsRefusedAndNotRecorded(t *testing.T) {
	f := setup(t)

	err := f.useCase.Execute(t.Context(), announce_usecase.In{Account: ada, Country: "atlantis", IP: "1.2.3.4"})

	require.ErrorIs(t, err, presence.ErrUnknownCountry)
	assert.Empty(t, f.visits.Visits())
}

func TestAStoreFailureIsAnErrorAndNotRecorded(t *testing.T) {
	f := setup(t)
	f.store.FailWith(errors.New("postgres is down"))

	err := f.useCase.Execute(t.Context(), announce_usecase.In{Account: ada, Country: "fr", IP: "1.2.3.4"})

	require.Error(t, err)
	assert.NotErrorIs(t, err, presence.ErrUnknownCountry)
	assert.Empty(t, f.visits.Visits())
}

func TestAPlayerWithAUsernameIsSeenAtTheAnnounce(t *testing.T) {
	f := setup(t)

	require.NoError(t, f.useCase.Execute(t.Context(), announce_usecase.In{Account: ada, Country: "fr", IP: "1.2.3.4"}))

	assert.Equal(t, map[players.AccountID]time.Time{ada: now}, f.lastSeen.seen)
}

func TestAGuestIsNotKeptAsSeen(t *testing.T) {
	f := setup(t)

	require.NoError(t, f.useCase.Execute(t.Context(), announce_usecase.In{Account: guest, Country: "de", IP: "1.2.3.4"}))

	assert.Empty(t, f.lastSeen.seen, "no card of a guest shows it")
}

func TestAFailureToKeepTheSeenTimeIsAnErrorButTheRosterHasTheVisit(t *testing.T) {
	f := setup(t)
	f.lastSeen.err = errors.New("postgres is down")

	err := f.useCase.Execute(t.Context(), announce_usecase.In{Account: ada, Country: "fr", IP: "1.2.3.4"})

	require.Error(t, err)
	assert.Len(t, f.visits.Visits(), 1)
}
