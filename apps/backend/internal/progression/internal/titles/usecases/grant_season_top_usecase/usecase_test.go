package grant_season_top_usecase_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/inmemory_title_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ada    = accounts.AccountID{15: 1}
	bob    = accounts.AccountID{15: 2}
	guest  = accounts.AccountID{15: 3}
	nobody = accounts.AccountID{15: 4}
	now    = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
)

type recordingFeed struct {
	mu        sync.Mutex
	published map[accounts.AccountID][]titles.IDs
}

func (r *recordingFeed) Publish(account accounts.AccountID, earned titles.IDs) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.published[account] = append(r.published[account], earned)
}

type fixture struct {
	titles  *inmemory_title_store.Store
	feed    *recordingFeed
	useCase *grant_season_top_usecase.UseCase
}

func setUp() fixture {
	known := accounts.NewFakeAccounts()
	known.Create(ada, accounts.AccountOf(true, now))
	known.Create(bob, accounts.AccountOf(true, now))
	known.Create(guest, accounts.AccountOf(false, now))

	store := inmemory_title_store.New()
	feed := &recordingFeed{published: map[accounts.AccountID][]titles.IDs{}}
	return fixture{
		titles: store, feed: feed,
		useCase: grant_season_top_usecase.New(known, store, feed, cptime.NewFixedClock(now)),
	}
}

func (f fixture) held(t *testing.T, account accounts.AccountID) titles.IDs {
	t.Helper()

	held, err := f.titles.Held(t.Context(), account)
	require.NoError(t, err)
	return held
}

func TestAPlayerIsGivenTheSeasonsTopAndItsStreamsAreTold(t *testing.T) {
	f := setUp()

	granted, err := f.useCase.Execute(t.Context(), grant_season_top_usecase.In{Season: 1, Place: 2, Account: ada})

	require.NoError(t, err)
	assert.True(t, granted.Granted)
	assert.Equal(t, titles.ID("season_1_top_2"), granted.Title.Title().ID())
	assert.Equal(t, "Season 1 Top 2", granted.Title.Title().Name())
	assert.Equal(t, "Ranked 2nd of all players in Season 1", granted.Title.Feat())
	assert.Equal(t, titles.IDs{"season_1_top_2"}, f.held(t, ada))
	assert.Equal(t, map[accounts.AccountID][]titles.IDs{ada: {{"season_1_top_2"}}}, f.feed.published)
}

func TestTwoPlayersLevelOnTheBoardEachGetTheSamePlace(t *testing.T) {
	f := setUp()

	for _, account := range []accounts.AccountID{ada, bob} {
		_, err := f.useCase.Execute(t.Context(), grant_season_top_usecase.In{Season: 1, Place: 1, Account: account})
		require.NoError(t, err)
	}

	assert.Equal(t, titles.IDs{"season_1_top_1"}, f.held(t, ada))
	assert.Equal(t, titles.IDs{"season_1_top_1"}, f.held(t, bob))
}

func TestATitleHeldAlreadyIsAnsweredNotGrantedAndTellsNobody(t *testing.T) {
	f := setUp()
	in := grant_season_top_usecase.In{Season: 0, Place: 3, Account: ada}
	_, err := f.useCase.Execute(t.Context(), in)
	require.NoError(t, err)

	granted, err := f.useCase.Execute(t.Context(), in)

	require.NoError(t, err)
	assert.False(t, granted.Granted)
	assert.Equal(t, titles.ID("season_0_top_3"), granted.Title.Title().ID())
	assert.Equal(t, titles.IDs{"season_0_top_3"}, f.held(t, ada))
	assert.Len(t, f.feed.published[ada], 1, "told once, by the first call")
}

func TestADryRunAnswersTheGrantAndWritesNothing(t *testing.T) {
	f := setUp()

	granted, err := f.useCase.Execute(t.Context(), grant_season_top_usecase.In{Season: 1, Place: 1, Account: ada, DryRun: true})

	require.NoError(t, err)
	assert.True(t, granted.Granted)
	assert.Equal(t, titles.ID("season_1_top_1"), granted.Title.Title().ID())
	assert.Empty(t, f.held(t, ada))
	assert.Empty(t, f.feed.published)
}

func TestAGuestOrAnAccountPlayerDoesNotKnowIsRefused(t *testing.T) {
	f := setUp()

	for _, account := range []accounts.AccountID{guest, nobody} {
		_, err := f.useCase.Execute(t.Context(), grant_season_top_usecase.In{Season: 1, Place: 1, Account: account})

		require.ErrorIs(t, err, grant_season_top_usecase.ErrNotAPlayer)
		assert.Empty(t, f.held(t, account))
	}
	assert.Empty(t, f.feed.published)
}

func TestAPlaceOutsideTheTopThreeIsRefused(t *testing.T) {
	f := setUp()

	for _, place := range []uint32{0, 4} {
		_, err := f.useCase.Execute(t.Context(), grant_season_top_usecase.In{Season: 1, Place: place, Account: ada})

		require.ErrorIs(t, err, titles.ErrNoTopPlace)
	}
	assert.Empty(t, f.held(t, ada))
}
