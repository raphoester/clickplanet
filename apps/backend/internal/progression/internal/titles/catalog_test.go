package titles_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var member = accounts.AccountOf(true, time.Time{})

func careerOf(stats stats.StatsSnapshot) titles.Career {
	return titles.CareerOf(stats.Restore(), member, nil)
}

func tiles(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{TilesTaken: n}) }

func streak(days uint32) titles.Career { return careerOf(stats.StatsSnapshot{StreakBest: days}) }

func messages(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{MessagesSent: n}) }

func fortified(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{TilesFortified: n}) }

func bombs(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{BombsDropped: n}) }

func bonuses(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{BonusesClaimed: n}) }

func answers(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{RightAnswers: n}) }

func missions(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{MissionsDone: n}) }

func fish(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{FishFried: n}) }

func voidStrikes(n uint64) titles.Career { return careerOf(stats.StatsSnapshot{VoidStrikes: n}) }

func TestEachTitleIsEarnedAtItsThresholdAndNotBefore(t *testing.T) {
	for _, c := range []struct {
		title         titles.Title
		before, after titles.Career
	}{
		{titles.Settler{}, tiles(99), tiles(100)},
		{titles.Raider{}, tiles(999), tiles(1_000)},
		{titles.Warlord{}, tiles(9_999), tiles(10_000)},
		{titles.Conqueror{}, tiles(99_999), tiles(100_000)},
		{titles.Warmaster{}, tiles(999_999), tiles(1_000_000)},
		{titles.Loyal{}, streak(6), streak(7)},
		{titles.Devoted{}, streak(29), streak(30)},
		{titles.Unbroken{}, streak(99), streak(100)},
		{titles.Talker{}, messages(9), messages(10)},
		{titles.Chatterbox{}, messages(29), messages(30)},
		{titles.Socialite{}, messages(99), messages(100)},
		{titles.Icon{}, messages(999), messages(1_000)},
		{titles.Guard{}, fortified(99), fortified(100)},
		{titles.Defender{}, fortified(999), fortified(1_000)},
		{titles.Protector{}, fortified(9_999), fortified(10_000)},
		{titles.Warden{}, fortified(99_999), fortified(100_000)},
		{titles.Bomber{}, bombs(0), bombs(1)},
		{titles.Blaster{}, bombs(9), bombs(10)},
		{titles.Wrecker{}, bombs(49), bombs(50)},
		{titles.Destroyer{}, bombs(249), bombs(250)},
		{titles.Looter{}, bonuses(9), bonuses(10)},
		{titles.Hunter{}, bonuses(99), bonuses(100)},
		{titles.Pirate{}, bonuses(499), bonuses(500)},
		{titles.Captain{}, bonuses(2_499), bonuses(2_500)},
		{titles.Student{}, answers(9), answers(10)},
		{titles.Expert{}, answers(49), answers(50)},
		{titles.Professor{}, answers(249), answers(250)},
		{titles.Genius{}, answers(999), answers(1_000)},
		{titles.Rookie{}, missions(0), missions(1)},
		{titles.Agent{}, missions(24), missions(25)},
		{titles.Operative{}, missions(99), missions(100)},
		{titles.Spymaster{}, missions(499), missions(500)},
		{titles.Fisherman{}, fish(999_999_999), fish(1_000_000_000)},
		{titles.FishKiller{}, fish(99_999_999_999), fish(100_000_000_000)},
		{titles.FishTerminator{}, fish(999_999_999_999), fish(1_000_000_000_000)},
		{titles.SushiBoss{}, fish(9_999_999_999_999), fish(10_000_000_000_000)},
		{titles.VoidScout{}, voidStrikes(499), voidStrikes(500)},
		{titles.VoidStriker{}, voidStrikes(4_999), voidStrikes(5_000)},
		{titles.VoidHunter{}, voidStrikes(49_999), voidStrikes(50_000)},
		{titles.VoidSlayer{}, voidStrikes(249_999), voidStrikes(250_000)},
		{titles.VoidReaper{}, voidStrikes(1_499_999), voidStrikes(1_500_000)},
	} {
		assert.False(t, c.title.EarnedBy(c.before), "%s at %+v", c.title.ID(), c.before)
		assert.True(t, c.title.EarnedBy(c.after), "%s at %+v", c.title.ID(), c.after)
	}
}

func TestAStreakTitleCountsTheBestStreakNotTheCurrentOne(t *testing.T) {
	assert.False(t, titles.Devoted{}.EarnedBy(careerOf(stats.StatsSnapshot{Streak: stats.StreakOf(30, stats.Day{}), StreakBest: 1})))
	assert.True(t, titles.Devoted{}.EarnedBy(careerOf(stats.StatsSnapshot{StreakBest: 30})))
}

func TestVoidRanksSurviveReconciliationAtTheirOriginalThresholds(t *testing.T) {
	catalog := titles.CatalogOf(nil, titles.Void{})
	original := []uint64{100, 1_000, 10_000, 50_000, 300_000}
	ranks := titles.Void{}.Ranks()
	held := make(titles.IDs, 0, len(original))
	for i, hits := range original {
		rank := ranks[i]
		held = append(held, rank.ID())
		career := voidStrikes(hits)
		assert.NotContains(t, catalog.EarnedBy(career), rank.ID())
		reconciliation := catalog.ReconciliationOf([]titles.Career{career}, titles.Holdings{career.Stats().Account(): held})
		assert.Empty(t, reconciliation.Grants())
		assert.Empty(t, reconciliation.Revocations())

		track := catalog.Progress(career, held)[0]
		assert.True(t, track.Steps()[i].Earned())
		assert.Equal(t, hits, track.Progress())
		assert.Equal(t, rank.ID(), catalog.Shown(held)[0].Title().ID())
	}
}

func TestAnAccountMadeBeforeNovemberIsOG(t *testing.T) {
	november := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	assert.True(t, titles.OG{}.EarnedBy(titles.CareerOf(stats.Stats{}, accounts.AccountOf(true, november.Add(-time.Millisecond)), nil)))
	assert.False(t, titles.OG{}.EarnedBy(titles.CareerOf(stats.Stats{}, accounts.AccountOf(true, november), nil)))
	assert.False(t, titles.OG{}.EarnedBy(titles.Career{}), "an account player knows no date of has none")
}

func fought(t *testing.T, season finales.Season, rank uint32) titles.Career {
	t.Helper()

	fight, err := finales.FightSnapshot{Season: season, Country: "fr", Rank: rank}.Restore()
	require.NoError(t, err)
	return titles.CareerOf(stats.Stats{}, member, finales.Fights{fight})
}

func TestEachSeasonsTitlesGoToWhoFoughtItsFinaleForAFlagThatPlacedSo(t *testing.T) {
	for _, c := range []struct {
		career titles.Career
		earned titles.IDs
	}{
		{fought(t, 0, 1), titles.IDs{"season_0_gold", "season_0_veteran"}},
		{fought(t, 0, 2), titles.IDs{"season_0_silver", "season_0_veteran"}},
		{fought(t, 0, 3), titles.IDs{"season_0_bronze", "season_0_veteran"}},
		{fought(t, 0, 4), titles.IDs{"season_0_veteran"}},
		{fought(t, 0, 0), titles.IDs{"season_0_veteran"}},
		{fought(t, 1, 1), titles.IDs{"season_1_gold", "season_1_veteran"}},
		{fought(t, 1, 3), titles.IDs{"season_1_bronze", "season_1_veteran"}},
		{fought(t, 12, 2), titles.IDs{"season_12_silver", "season_12_veteran"}},
		{careerOf(stats.StatsSnapshot{}), nil},
	} {
		assert.Equal(t, c.earned, titles.NewCatalog().EarnedBy(c.career), "%+v", c.career)
	}
}

func TestEachSeasonsBattleTopTitleGoesToWhoTookThatManyTilesInItsFinale(t *testing.T) {
	ranked := func(season finales.Season, tilesRank uint32) titles.Career {
		fight, err := finales.FightSnapshot{Season: season, Country: "fr", Rank: 7, TilesRank: tilesRank}.Restore()
		require.NoError(t, err)
		return titles.CareerOf(stats.Stats{}, member, finales.Fights{fight})
	}

	for _, c := range []struct {
		career titles.Career
		earned titles.IDs
	}{
		{ranked(0, 1), titles.IDs{"season_0_battle_top_1", "season_0_veteran"}},
		{ranked(0, 2), titles.IDs{"season_0_battle_top_2", "season_0_veteran"}},
		{ranked(0, 3), titles.IDs{"season_0_battle_top_3", "season_0_veteran"}},
		{ranked(0, 4), titles.IDs{"season_0_veteran"}},
		{ranked(0, 0), titles.IDs{"season_0_veteran"}},
		{ranked(1, 1), titles.IDs{"season_1_battle_top_1", "season_1_veteran"}},
		{ranked(2, 3), titles.IDs{"season_2_battle_top_3", "season_2_veteran"}},
	} {
		assert.Equal(t, c.earned, titles.NewCatalog().EarnedBy(c.career), "%+v", c.career)
	}
}

func TestAFighterOfTwoFinalesHoldsEachSeasonsTitlesTheFirstSeasonFirst(t *testing.T) {
	snapshots := []finales.FightSnapshot{
		{Season: 1, Country: "fr", Rank: 2, TilesRank: 1},
		{Season: 0, Country: "de", Rank: 3, TilesRank: 9},
	}
	fights := make(finales.Fights, 0, len(snapshots))
	for _, snapshot := range snapshots {
		fight, err := snapshot.Restore()
		require.NoError(t, err)
		fights = append(fights, fight)
	}
	career := titles.CareerOf(stats.Stats{}, member, fights)

	assert.Equal(t, titles.IDs{
		"season_0_bronze", "season_0_veteran", "season_1_silver", "season_1_battle_top_1", "season_1_veteran",
	}, titles.NewCatalog().EarnedBy(career))
}

func TestTheSeasonsTopsAreGivenByHandAndNoCareerEarnsOrLosesThem(t *testing.T) {
	best := careerOf(stats.StatsSnapshot{TilesTaken: 1_000_000, StreakBest: 100})
	catalog := titles.NewCatalog()

	for _, id := range []titles.ID{"season_0_top_1", "season_0_top_2", "season_0_top_3", "season_1_top_1", "season_7_top_3"} {
		standing, ok := catalog.StandingOf(id)
		require.True(t, ok, id)
		assert.False(t, standing.Title().EarnedBy(best), id)
		assert.Implements(t, (*titles.Keepsake)(nil), standing.Title(), id)
	}
}

func TestOnlyASeasonTitleTheCatalogWouldGiveIsOne(t *testing.T) {
	catalog := titles.NewCatalog()
	for _, id := range []titles.ID{
		"season_1_gold", "season_1_silver", "season_1_bronze", "season_1_top_1", "season_1_top_2", "season_1_top_3",
		"season_1_battle_top_1", "season_1_battle_top_2", "season_1_battle_top_3", "season_1_veteran",
		"season_4294967295_veteran",
	} {
		standing, ok := catalog.StandingOf(id)
		require.True(t, ok, id)
		assert.Equal(t, id, standing.Title().ID())
	}
	for _, id := range []titles.ID{
		"season_01_gold", "season_1_top_4", "season_1_battle_top_0", "season_1_platinum", "season_-1_gold",
		"season__gold", "season_4294967296_veteran", "season_1_gold_", "xseason_1_gold",
	} {
		_, ok := catalog.StandingOf(id)
		assert.False(t, ok, id)
	}
}

func TestHalloween2026GoesToWhoTookATileOnOctober31UTC(t *testing.T) {
	played := func(days uint32, lastDay time.Time) titles.Career {
		return careerOf(stats.StatsSnapshot{TilesTaken: 1, Streak: stats.StreakOf(days, stats.DayOf(lastDay))})
	}

	assert.True(t, titles.Halloween2026{}.EarnedBy(played(1, time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC))))
	assert.True(t, titles.Halloween2026{}.EarnedBy(played(1, time.Date(2026, 10, 31, 23, 59, 59, 0, time.UTC))))
	assert.True(t, titles.Halloween2026{}.EarnedBy(played(3, time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC))),
		"a streak still running since Halloween")
	assert.False(t, titles.Halloween2026{}.EarnedBy(played(5, time.Date(2026, 10, 30, 23, 0, 0, 0, time.UTC))))
	assert.False(t, titles.Halloween2026{}.EarnedBy(played(1, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))))
	assert.False(t, titles.Halloween2026{}.EarnedBy(careerOf(stats.StatsSnapshot{})))
}

func TestEachTrackClimbsItsRanksByItsOwnMeasure(t *testing.T) {
	for _, track := range []titles.Track{
		titles.Conquest{},
		titles.Devotion{},
		titles.Chatter{},
		titles.Defense{},
		titles.Bombs{},
		titles.Loot{},
		titles.Quiz{},
		titles.Missions{},
		titles.Fish{},
		titles.Void{},
	} {
		var previous uint64
		for _, rank := range track.Ranks() {
			assert.Greater(t, rank.Threshold(), previous, "%s: %s", track.ID(), rank.ID())
			n := rank.Threshold()
			reached := stats.StatsSnapshot{
				TilesTaken: n, StreakBest: uint32(n), MessagesSent: n,
				BombsDropped: n, TilesFortified: n, BonusesClaimed: n, RightAnswers: n, MissionsDone: n, FishFried: n, VoidStrikes: n,
			}.Restore()
			assert.True(t, rank.EarnedBy(titles.CareerOf(reached, accounts.Account{}, nil)),
				"%s: %s is earned at its threshold", track.ID(), rank.ID())
			previous = rank.Threshold()
		}
	}

	career := titles.CareerOf(stats.StatsSnapshot{
		TilesTaken: 14_468, Streak: stats.StreakOf(4, stats.Day{}), StreakBest: 7, MessagesSent: 312,
		TilesFortified: 2_046, BombsDropped: 9, BonusesClaimed: 61, RightAnswers: 23, MissionsDone: 17,
		FishFried: 127_400_000_000, VoidStrikes: 86,
	}.Restore(), accounts.Account{}, nil)
	assert.Equal(t, uint64(14_468), titles.Conquest{}.Progress(career))
	assert.Equal(t, uint64(4), titles.Devotion{}.Progress(career), "the streak a player is on now, not its best")
	assert.Equal(t, uint64(312), titles.Chatter{}.Progress(career))
	assert.Equal(t, uint64(2_046), titles.Defense{}.Progress(career))
	assert.Equal(t, uint64(9), titles.Bombs{}.Progress(career))
	assert.Equal(t, uint64(61), titles.Loot{}.Progress(career))
	assert.Equal(t, uint64(23), titles.Quiz{}.Progress(career))
	assert.Equal(t, uint64(17), titles.Missions{}.Progress(career))
	assert.Equal(t, uint64(127_400_000_000), titles.Fish{}.Progress(career))
	assert.Equal(t, uint64(86), titles.Void{}.Progress(career))
}

func TestEveryTitleHasItsOwnIDTheStoreTakesAndAName(t *testing.T) {
	pattern := regexp.MustCompile(`^[a-z0-9_]+$`)
	seen := cpcolls.NewSet[titles.ID]()

	for _, title := range titles.NewCatalog().TitlesOf([]finales.Season{0, 1, 12}) {
		assert.Regexp(t, pattern, string(title.ID()))
		assert.NotEmpty(t, title.Name(), title.ID())
		assert.False(t, seen.Contains(title.ID()), "%s is listed twice", title.ID())
		seen.Add(title.ID())
	}
}

func TestEachTitleSaysHowItWasEarned(t *testing.T) {
	catalog := titles.NewCatalog()
	for id, feat := range map[titles.ID]string{
		"og":                    "Joined before November 2026",
		"season_0_gold":         "Fought the Final Battle for the flag in 1st place",
		"season_0_silver":       "Fought the Final Battle for the flag in 2nd place",
		"season_0_bronze":       "Fought the Final Battle for the flag in 3rd place",
		"season_0_top_1":        "Ranked 1st of all players in Season 0",
		"season_0_top_2":        "Ranked 2nd of all players in Season 0",
		"season_0_top_3":        "Ranked 3rd of all players in Season 0",
		"season_0_battle_top_1": "Took the most tiles in the Final Battle",
		"season_0_battle_top_2": "Took the 2nd most tiles in the Final Battle",
		"season_0_battle_top_3": "Took the 3rd most tiles in the Final Battle",
		"season_0_veteran":      "Fought the Final Battle",
		"season_1_gold":         "Fought the Final Battle for the flag in 1st place",
		"season_1_top_2":        "Ranked 2nd of all players in Season 1",
		"season_1_battle_top_3": "Took the 3rd most tiles in the Final Battle",
		"season_1_veteran":      "Fought the Final Battle",
		"halloween_2026":        "Played on Halloween 2026",
		"warmaster":             "Took 1,000,000 tiles",
		"loyal":                 "Played 7 days in a row",
		"talker":                "Sent 10 messages",
		"guard":                 "Fortified 100 tiles",
		"bomber":                "Dropped 1 bomb",
		"blaster":               "Dropped 10 bombs",
		"looter":                "Caught 10 bonus boxes",
		"student":               "Answered 10 quizzes right",
		"rookie":                "Completed 1 mission",
		"agent":                 "Completed 25 missions",
		"fisherman":             "Fried 1 billion fish",
		"fish_killer":           "Fried 100 billion fish",
		"fish_terminator":       "Fried 1 trillion fish",
		"sushi_boss":            "Fried 10 trillion fish",
		"void_scout":            "Unlocks at 500 direct hits on the Void",
		"void_reaper":           "Unlocks at 1,500,000 direct hits on the Void",
	} {
		standing, ok := catalog.StandingOf(id)
		require.True(t, ok, id)
		assert.Equal(t, feat, standing.Feat(), id)
	}

	for _, title := range catalog.TitlesOf([]finales.Season{0, 1}) {
		standing, _ := catalog.StandingOf(title.ID())
		assert.NotEmpty(t, standing.Feat(), title.ID())
	}
}
