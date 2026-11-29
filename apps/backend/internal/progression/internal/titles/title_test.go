package titles_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
)

var (
	first   = titles.FakeTitle{Key: "first", Tiles: 1}
	third   = titles.FakeTitle{Key: "third", Tiles: 3}
	catalog = titles.CatalogOf([]titles.Standalone{first, third})

	badge  = titles.FakeTitle{Key: "badge", Tiles: 0}
	low    = titles.FakeTitle{Key: "low", Tiles: 2}
	mid    = titles.FakeTitle{Key: "mid", Tiles: 5}
	high   = titles.FakeTitle{Key: "high", Tiles: 9}
	other  = titles.FakeTitle{Key: "other", Tiles: 4}
	ladder = titles.FakeTrack{Key: "ladder", Steps: []titles.Rank{low, mid, high}}
	side   = titles.FakeTrack{Key: "side", Steps: []titles.Rank{other}}
	tracks = titles.CatalogOf([]titles.Standalone{badge}, ladder, side)
)

type standingView struct {
	ID        titles.ID
	Track     titles.TrackID
	TrackName string
	Number    int
	Count     int
	Feat      string
}

func alone(title titles.FakeTitle) standingView {
	return standingView{ID: title.Key, Feat: title.Feat()}
}

func ranked(title titles.FakeTitle, track titles.FakeTrack, number int) standingView {
	return standingView{
		ID: title.Key, Track: track.Key, TrackName: track.Name(), Number: number, Count: len(track.Steps),
		Feat: track.Feat(title.Tiles),
	}
}

func viewOf(standing titles.Standing) standingView {
	place := standing.Place()
	view := standingView{
		Track: place.Track(), TrackName: place.TrackName(), Number: place.Number(), Count: place.Count(),
		Feat: standing.Feat(),
	}
	if !standing.Empty() {
		view.ID = standing.Title().ID()
	}
	return view
}

func viewsOf(standings []titles.Standing) []standingView {
	views := make([]standingView, 0, len(standings))
	for _, standing := range standings {
		views = append(views, viewOf(standing))
	}
	return views
}

type stepView struct {
	Standing  standingView
	Threshold uint64
	Earned    bool
}

type trackView struct {
	ID       titles.TrackID
	Name     string
	Progress uint64
	Steps    []stepView
}

func tracksOf(progress []titles.TrackProgress) []trackView {
	views := make([]trackView, 0, len(progress))
	for _, track := range progress {
		steps := make([]stepView, 0, len(track.Steps()))
		for _, step := range track.Steps() {
			steps = append(steps, stepView{Standing: viewOf(step.Standing()), Threshold: step.Threshold(), Earned: step.Earned()})
		}
		views = append(views, trackView{ID: track.ID(), Name: track.Name(), Progress: track.Progress(), Steps: steps})
	}
	return views
}

func TestTheCatalogNamesTheTitlesStatsEarnInItsOrder(t *testing.T) {
	assert.Empty(t, catalog.EarnedBy(titles.Career{}))
	assert.Equal(t, titles.IDs{"first"}, catalog.EarnedBy(tiles(2)))
	assert.Equal(t, titles.IDs{"third", "first"}, titles.CatalogOf([]titles.Standalone{third, first}).EarnedBy(tiles(3)))
	assert.Equal(t, titles.IDs{"badge", "low", "mid", "other"}, tracks.EarnedBy(tiles(5)), "standalone first, then each track in order")
}

func TestTheReconciliationNeverRevokesAKeepsake(t *testing.T) {
	halloween := time.Date(2026, 10, 31, 20, 0, 0, 0, time.UTC)
	career := func(account byte, days uint32, lastDay time.Time) titles.Career {
		return titles.CareerOf(stats.StatsSnapshot{
			Account: accounts.AccountID{15: account}, TilesTaken: 1, Streak: stats.StreakOf(days, stats.DayOf(lastDay)),
		}.Restore(), accounts.AccountOf(true, time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)), nil)
	}
	catalog := titles.CatalogOf([]titles.Standalone{titles.Halloween2026{}})

	reconciliation := catalog.ReconciliationOf([]titles.Career{
		career(1, 1, halloween),
		career(2, 1, halloween.AddDate(0, 0, 3)),
	}, titles.Holdings{
		{15: 2}: {"halloween_2026", "retired"},
	})

	assert.Equal(t, titles.Holdings{{15: 1}: {"halloween_2026"}}, reconciliation.Grants())
	assert.Equal(t, titles.Holdings{{15: 2}: {"retired"}}, reconciliation.Revocations(),
		"a streak broken since Halloween no longer shows it, and the title stays")
}

func TestATitleStandsAloneOrAtItsPlaceInItsTrack(t *testing.T) {
	standing, ok := tracks.StandingOf("badge")
	assert.True(t, ok)
	assert.Equal(t, alone(badge), viewOf(standing))
	assert.False(t, standing.Place().Ranked())

	standing, ok = tracks.StandingOf("mid")
	assert.True(t, ok)
	assert.Equal(t, ranked(mid, ladder, 2), viewOf(standing))

	_, ok = tracks.StandingOf("retired")
	assert.False(t, ok)
}

func TestShownIsEveryStandaloneTitleHeldAndTheHighestRankOfEachTrack(t *testing.T) {
	shown := tracks.Shown(titles.IDs{"low", "mid", "badge", "other", "retired"})

	assert.Equal(t, []standingView{alone(badge), ranked(mid, ladder, 2), ranked(other, side, 1)}, viewsOf(shown))
	assert.Empty(t, tracks.Shown(nil))
}

func TestShownPutsEachSeasonsTitlesAfterTheStandaloneOnesTheFirstSeasonFirst(t *testing.T) {
	shown := tracks.Shown(titles.IDs{
		"season_1_veteran", "low", "season_0_top_1", "season_1_gold", "badge", "season_0_bronze", "season_01_gold",
	})

	ids := make(titles.IDs, 0, len(shown))
	for _, standing := range shown {
		ids = append(ids, standing.Title().ID())
	}
	assert.Equal(t, titles.IDs{
		"badge", "season_0_bronze", "season_0_top_1", "season_1_gold", "season_1_veteran", "low",
	}, ids)
	assert.Equal(t, "Season 1 Gold", shown[3].Title().Name())
	assert.Equal(t, "Fought the Final Battle for the flag in 1st place", shown[3].Feat())
	assert.False(t, shown[3].Place().Ranked())
}

func TestTheReconciliationTakesBackASeasonTitleNotEarnedAndKeepsItsTops(t *testing.T) {
	career := titles.CareerOf(stats.StatsSnapshot{Account: accounts.AccountID{15: 1}}.Restore(), member, nil)

	reconciliation := titles.NewCatalog().ReconciliationOf([]titles.Career{career}, titles.Holdings{
		{15: 1}: {"season_1_top_1", "season_1_gold", "season_0_top_3", "season_0_veteran"},
	})

	assert.Empty(t, reconciliation.Grants())
	assert.Equal(t, titles.Holdings{{15: 1}: {"season_1_gold", "season_0_veteran"}}, reconciliation.Revocations())
}

func TestProgressListsEachTracksRanksWhatIsHeldAndHowFarTheCareerIs(t *testing.T) {
	progress := tracks.Progress(tiles(6), titles.IDs{"low", "mid"})

	assert.Equal(t, []trackView{
		{ID: "ladder", Name: "LADDER", Progress: 6, Steps: []stepView{
			{Standing: ranked(low, ladder, 1), Threshold: 2, Earned: true},
			{Standing: ranked(mid, ladder, 2), Threshold: 5, Earned: true},
			{Standing: ranked(high, ladder, 3), Threshold: 9, Earned: false},
		}},
		{ID: "side", Name: "SIDE", Progress: 6, Steps: []stepView{
			{Standing: ranked(other, side, 1), Threshold: 4, Earned: false},
		}},
	}, tracksOf(progress), "a rank is earned only once granted, not because the career has reached it")
}

func TestWithoutLeavesOutTheHeldIDsAndKeepsTheOrder(t *testing.T) {
	earned := titles.IDs{"a", "b", "c"}

	assert.Equal(t, titles.IDs{"a", "c"}, earned.Without(titles.IDs{"b"}))
	assert.Empty(t, earned.Without(earned))
	assert.Equal(t, titles.IDs{"a", "b", "c"}, earned, "the receiver is left as it was")
}
