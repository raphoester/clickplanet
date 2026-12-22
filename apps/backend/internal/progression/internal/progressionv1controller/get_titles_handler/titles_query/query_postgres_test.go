package titles_query_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_titles_handler/titles_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/inprocess_title_catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/postgres_stats_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/postgres_title_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/wearing/postgres_worn_title_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db     *cppg.Postgres
	stats  *postgres_stats_store.Store
	titles *postgres_title_store.Store
	worn   *postgres_worn_title_store.Store
}

var (
	ada    = accounts.AccountID{15: 1}
	monday = time.Date(2026, 9, 14, 20, 0, 0, 0, time.UTC)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "progression", migrations.FS)
	s.stats = postgres_stats_store.New(s.db)
	s.titles = postgres_title_store.New(s.db)
	s.worn = postgres_worn_title_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) dashboard(clock cptime.Clock) *progressionv1.GetTitlesResponse {
	answer, err := titles_query.NewPostgresQuery(s.db, inprocess_title_catalog.New(titles.NewCatalog()), clock).Titles(s.T().Context(), ada)
	s.Require().NoError(err)
	return answer
}

func progress(dashboard *progressionv1.GetTitlesResponse) map[string]uint64 {
	by := make(map[string]uint64, len(dashboard.GetTracks()))
	for _, track := range dashboard.GetTracks() {
		by[track.GetId()] = track.GetProgress()
	}
	return by
}

func (s *testSuite) TestTheDashboardMeasuresTheStreakAsOfToday() {
	s.Require().NoError(s.stats.Record(s.T().Context(), ada, stats.TakeAt(0, 0, monday)))
	s.Require().NoError(s.stats.Record(s.T().Context(), ada, stats.TakeAt(1, 0, monday.Add(24*time.Hour))))
	s.Require().NoError(s.titles.Grant(s.T().Context(), titles.Holdings{ada: {"settler"}}, monday))
	clock := cptime.NewFixedClock(monday.Add(24 * time.Hour))

	dashboard := s.dashboard(clock)
	s.Equal("settler", dashboard.GetWorn().GetId())
	s.Equal(map[string]uint64{
		"conquest": 2, "devotion": 2, "chatter": 0, "defense": 0, "bombs": 0, "loot": 0, "quiz": 0, "missions": 0, "fish": 0, "void": 0,
	}, progress(dashboard), "the streak on its second day")

	clock.Advance(72 * time.Hour)
	s.Equal(uint64(0), progress(s.dashboard(clock))["devotion"], "a streak broken since reads zero")
}

func (s *testSuite) TestTheChatterTrackCountsTheMessagesSent() {
	for i := range 3 {
		s.Require().NoError(s.stats.Record(s.T().Context(), ada, stats.MessageAt(monday.Add(time.Duration(i)*time.Second))))
	}

	s.Equal(uint64(3), progress(s.dashboard(cptime.NewFixedClock(monday)))["chatter"])
}

func (s *testSuite) TestVoidStrikesShowFiveRanksWithoutCountingAsConquests() {
	ctx := s.T().Context()
	s.Require().NoError(s.stats.Record(ctx, ada, stats.VoidStrikes(50_000)))
	s.Require().NoError(s.titles.Grant(ctx, titles.Holdings{ada: {"void_scout", "void_striker", "void_hunter"}}, monday))
	s.Require().NoError(s.worn.Wear(ctx, ada, "void_scout", monday))

	dashboard := s.dashboard(cptime.NewFixedClock(monday))
	s.Zero(progress(dashboard)["conquest"])
	s.Equal("void_hunter", dashboard.GetWorn().GetId())
	s.Require().Len(dashboard.GetWearable(), 1)
	tracks := dashboard.GetTracks()
	index := slices.IndexFunc(tracks, func(track *progressionv1.Track) bool { return track.GetId() == "void" })
	s.Require().NotEqual(-1, index)
	void := tracks[index]
	s.Equal("The Void", void.GetName())
	s.Equal(uint64(50_000), void.GetProgress())
	s.Require().Len(void.GetSteps(), 5)
	for i, id := range []string{"void_scout", "void_striker", "void_hunter", "void_slayer", "void_reaper"} {
		step := void.GetSteps()[i]
		s.Equal(id, step.GetTitle().GetId())
		s.Equal(i < 3, step.GetEarned())
	}
}

func (s *testSuite) TestTheBonusTracksCountWhatTheStatsKept() {
	for _, change := range []func(stats.Stats) stats.Stats{
		stats.BombAt(0, 14_300_000_000), stats.BonusAt(monday), stats.BonusAt(monday.Add(time.Second)), stats.RightAnswerAt(monday),
		stats.FortifyAt(1, 137), stats.MissionsPaid(6),
	} {
		s.Require().NoError(s.stats.Record(s.T().Context(), ada, change))
	}

	by := progress(s.dashboard(cptime.NewFixedClock(monday)))
	s.Equal(uint64(137), by["defense"])
	s.Equal(uint64(1), by["bombs"])
	s.Equal(uint64(2), by["loot"])
	s.Equal(uint64(1), by["quiz"])
	s.Equal(uint64(6), by["missions"])
	s.Equal(uint64(14_300_000_000), by["fish"])
}

func (s *testSuite) TestAnAccountWithNoStatsStartsEveryTrackAtZero() {
	dashboard := s.dashboard(cptime.NewFixedClock(monday))

	s.Nil(dashboard.GetWorn())
	s.Empty(dashboard.GetWearable())
	s.Equal(map[string]uint64{
		"conquest": 0, "devotion": 0, "chatter": 0, "defense": 0, "bombs": 0, "loot": 0, "quiz": 0, "missions": 0, "fish": 0, "void": 0,
	}, progress(dashboard))
}

func (s *testSuite) TestTheDashboardWearsTheChoiceAndOffersWhatIsShown() {
	s.Require().NoError(s.titles.Grant(s.T().Context(), titles.Holdings{ada: {"og", "settler", "raider", "loyal"}}, monday))
	s.Require().NoError(s.worn.Wear(s.T().Context(), ada, "loyal", monday))

	dashboard := s.dashboard(cptime.NewFixedClock(monday))

	s.Equal("loyal", dashboard.GetWorn().GetId())
	wearable := make([]string, 0, len(dashboard.GetWearable()))
	for _, title := range dashboard.GetWearable() {
		wearable = append(wearable, title.GetId())
	}
	s.Equal([]string{"og", "raider", "loyal"}, wearable, "the highest rank of each track, not the ones below it")
}

func (s *testSuite) TestEachStepSaysItsThresholdAndWhetherItIsEarned() {
	s.Require().NoError(s.titles.Grant(s.T().Context(), titles.Holdings{ada: {"settler"}}, monday))

	conquest := s.dashboard(cptime.NewFixedClock(monday)).GetTracks()[0]

	s.Equal("conquest", conquest.GetId())
	s.Equal("Conquest", conquest.GetName())
	s.Require().Len(conquest.GetSteps(), 5)
	s.Equal("settler", conquest.GetSteps()[0].GetTitle().GetId())
	s.Equal(uint64(100), conquest.GetSteps()[0].GetThreshold())
	s.True(conquest.GetSteps()[0].GetEarned())
	s.False(conquest.GetSteps()[1].GetEarned())
}

func (s *testSuite) TestTheBombsTracksFirstStepIsEarnedOnceBomberIsHeld() {
	s.Require().NoError(s.stats.Record(s.T().Context(), ada, stats.BombAt(0, 0)))
	s.Require().NoError(s.titles.Grant(s.T().Context(), titles.Holdings{ada: {"bomber"}}, monday))

	tracks := s.dashboard(cptime.NewFixedClock(monday)).GetTracks()

	index := slices.IndexFunc(tracks, func(track *progressionv1.Track) bool { return track.GetId() == "bombs" })
	s.Require().NotEqual(-1, index)
	bombs := tracks[index]
	s.Require().Len(bombs.GetSteps(), 4)
	s.Equal("bomber", bombs.GetSteps()[0].GetTitle().GetId())
	s.Equal(uint64(1), bombs.GetSteps()[0].GetThreshold())
	s.True(bombs.GetSteps()[0].GetEarned())
	s.False(bombs.GetSteps()[1].GetEarned())
}
