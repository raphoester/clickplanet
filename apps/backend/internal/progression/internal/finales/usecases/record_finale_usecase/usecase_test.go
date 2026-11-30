package record_finale_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales/inmemory_fight_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales/usecases/record_finale_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/inmemory_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/inmemory_title_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/award_titles_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	end       = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)
	november  = time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	ada       = accounts.AccountID{15: 1}
	bob       = accounts.AccountID{15: 2}
	carol     = accounts.AccountID{15: 3}
	guest     = accounts.AccountID{15: 4}
	seasonEnd = record_finale_usecase.In{Season: 0, Book: "season-0", Finale: "season-0/finale"}
)

type stubScoring struct {
	table    []finales.Place
	fighters []finales.Fighter
}

func (s stubScoring) Table(context.Context, finales.BookID) ([]finales.Place, error) {
	return s.table, nil
}

func (s stubScoring) Fighters(context.Context, finales.RoundID) ([]finales.Fighter, error) {
	return s.fighters, nil
}

type fixture struct {
	stats    *inmemory_stats_store.Store
	titles   *inmemory_title_store.Store
	accounts *accounts.FakeAccounts
	fights   *inmemory_fight_store.Store
}

func setUp(t *testing.T) fixture {
	t.Helper()

	f := fixture{
		stats: inmemory_stats_store.New(), titles: inmemory_title_store.New(),
		accounts: accounts.NewFakeAccounts(), fights: inmemory_fight_store.New(),
	}
	for i, account := range []accounts.AccountID{ada, bob, carol, guest} {
		require.NoError(t, f.stats.Record(t.Context(), account, stats.TakeAt(uint64(i), 0, november)))
		f.accounts.Create(account, accounts.AccountOf(account != guest, november))
	}
	return f
}

func (f fixture) record(t *testing.T, scoring stubScoring) error {
	t.Helper()

	return f.recordSeason(t, scoring, seasonEnd)
}

func (f fixture) recordSeason(t *testing.T, scoring stubScoring, in record_finale_usecase.In) error {
	t.Helper()

	award := award_titles_usecase.New(
		f.stats, titles.NewCareers(f.accounts, f.fights), titles.NewBook(f.titles, titles.NewCatalog()), cptime.NewFixedClock(end),
	)
	return record_finale_usecase.New(scoring, f.fights, award).Execute(t.Context(), in) //nolint:wrapcheck // the tests read the use case's error.
}

func (f fixture) held(t *testing.T, account accounts.AccountID) titles.IDs {
	t.Helper()

	held, err := f.titles.Held(t.Context(), account)
	require.NoError(t, err)
	return held
}

var finalNight = stubScoring{
	table: []finales.Place{{Country: "fr", Rank: 1}, {Country: "de", Rank: 2}, {Country: "it", Rank: 3}, {Country: "es", Rank: 4}},
	fighters: []finales.Fighter{
		{Account: ada, Country: "fr", Tiles: 50},
		{Account: bob, Country: "es", Tiles: 80},
		{Account: carol, Country: "tv", Tiles: 50},
		{Account: guest, Country: "fr", Tiles: 200},
	},
}

func TestEveryFighterIsRecordedUnderItsFlagsPlace(t *testing.T) {
	f := setUp(t)

	require.NoError(t, f.record(t, finalNight))

	found, err := f.fights.Fights(t.Context(), []accounts.AccountID{ada, bob, carol, guest})
	require.NoError(t, err)
	snapshots := map[accounts.AccountID]finales.FightSnapshot{}
	for account, fights := range found {
		require.Len(t, fights, 1)
		snapshots[account] = fights[0].TakeSnapshot()
	}
	assert.Equal(t, map[accounts.AccountID]finales.FightSnapshot{
		ada:   {Account: ada, Season: 0, Country: "fr", Rank: 1, TilesRank: 3},
		bob:   {Account: bob, Season: 0, Country: "es", Rank: 4, TilesRank: 2},
		carol: {Account: carol, Season: 0, Country: "tv", Rank: 0, TilesRank: 3},
		guest: {Account: guest, Season: 0, Country: "fr", Rank: 1, TilesRank: 1},
	}, snapshots, "a flag off the table has no place, and a guest's fight is kept for when it signs in")
}

func TestEachSignedInFighterIsAwardedItsTitlesAndAGuestNone(t *testing.T) {
	f := setUp(t)

	require.NoError(t, f.record(t, finalNight))

	assert.Equal(t, titles.IDs{"season_0_gold", "season_0_battle_top_3", "season_0_veteran"}, f.held(t, ada))
	assert.Equal(t, titles.IDs{"season_0_battle_top_2", "season_0_veteran"}, f.held(t, bob))
	assert.Equal(t, titles.IDs{"season_0_battle_top_3", "season_0_veteran"}, f.held(t, carol))
	assert.Empty(t, f.held(t, guest), "first by tiles, but a guest earns nothing yet")
}

func TestALaterSeasonsFinaleGivesThatSeasonsTitlesBesideTheOnesHeld(t *testing.T) {
	f := setUp(t)
	require.NoError(t, f.record(t, finalNight))

	require.NoError(t, f.recordSeason(t, finalNight, record_finale_usecase.In{
		Season: 1, Book: "season-1", Finale: "season-1/finale",
	}))

	assert.Equal(t, titles.IDs{
		"season_0_gold", "season_0_battle_top_3", "season_0_veteran",
		"season_1_gold", "season_1_battle_top_3", "season_1_veteran",
	}, f.held(t, ada))
	assert.Equal(t, titles.IDs{
		"season_0_battle_top_2", "season_0_veteran", "season_1_battle_top_2", "season_1_veteran",
	}, f.held(t, bob))
}

func TestTheSeasonToldAgainChangesNothing(t *testing.T) {
	f := setUp(t)
	require.NoError(t, f.record(t, finalNight))

	require.NoError(t, f.record(t, finalNight))

	assert.Equal(t, titles.IDs{"season_0_gold", "season_0_battle_top_3", "season_0_veteran"}, f.held(t, ada))
	assert.Equal(t, titles.IDs{"season_0_battle_top_2", "season_0_veteran"}, f.held(t, bob))
}

func TestTheSeasonToldAgainRanksTheFightsRecordedBeforeTheRankWasKept(t *testing.T) {
	f := setUp(t)
	before, err := finales.FightSnapshot{Account: bob, Season: 0, Country: "es", Rank: 4}.Restore()
	require.NoError(t, err)
	require.NoError(t, f.fights.Record(t.Context(), []finales.Fight{before}))

	require.NoError(t, f.record(t, finalNight))

	found, err := f.fights.Fights(t.Context(), []accounts.AccountID{bob})
	require.NoError(t, err)
	assert.Equal(t, uint32(2), found[bob][0].TakeSnapshot().TilesRank)
	assert.Equal(t, titles.IDs{"season_0_battle_top_2", "season_0_veteran"}, f.held(t, bob))
}

func TestAFighterWithNoFlagIsAnErrorAndRecordsNothing(t *testing.T) {
	f := setUp(t)

	err := f.record(t, stubScoring{fighters: []finales.Fighter{{Account: ada, Country: "fr"}, {Account: bob}}})

	require.ErrorIs(t, err, finales.ErrNoCountry)
	assert.Empty(t, f.held(t, ada))
}
