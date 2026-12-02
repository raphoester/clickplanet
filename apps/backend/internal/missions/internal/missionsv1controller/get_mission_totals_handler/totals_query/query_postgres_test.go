package totals_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/postgres_mission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missionsv1controller/get_mission_totals_handler/totals_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db    *cppg.Postgres
	store *postgres_mission_store.Store
}

var (
	ada, bob, cleo = missions.AccountID{15: 1}, missions.AccountID{15: 2}, missions.AccountID{15: 3}
	firstDay       = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now            = firstDay.Add(72 * time.Hour)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "missions", migrations.FS)
	s.store = postgres_mission_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) query() *totals_query.PostgresQuery {
	return totals_query.NewPostgresQuery(s.db, cptime.NewFixedClock(now))
}

// The UTC day n days after the first.
func day(n int) time.Time {
	return firstDay.AddDate(0, 0, n)
}

func protoOf(starts time.Time) *missionsv1.Day {
	return &missionsv1.Day{
		Id: starts.Format(time.DateOnly), StartsAt: timestamppb.New(starts), EndsAt: timestamppb.New(starts.AddDate(0, 0, 1)),
	}
}

var numbers = map[missions.AccountID]int{}

// Keeps a mission drawn to the account at at, through the real store: done once progress reaches the goal.
func (s *testSuite) drawn(account missions.AccountID, at time.Time, order missions.Order, progress uint32, paid bool) missions.DrawnSnapshot {
	numbers[account]++
	kept := missions.DrawnSnapshot{
		Mission:  missions.MissionSnapshot{ID: missions.MissionID{0: account[15], 14: byte(numbers[account] >> 8), 15: byte(numbers[account])}, Order: order}, //nolint:gosec // a few.
		Number:   numbers[account],
		DrawnAt:  at,
		Progress: progress,
		Paid:     paid,
	}
	if progress >= missions.MissionOrderGoal(order) {
		kept.DoneAt = at.Add(time.Minute)
	}
	s.Require().NoError(s.store.Keep(s.T().Context(), account, kept))
	return kept
}

func (s *testSuite) TestEveryKindIsCountedDoneAndPaidAsTheSlateSaysItIs() {
	at := day(0).Add(12 * time.Hour)
	drawn := []struct {
		order    missions.Order
		kind     missionsv1.MissionKind
		goal     uint64
		progress uint32
		paid     bool
	}{
		{missions.TakeFor{Flag: "fr", Goal: 120}, missionsv1.MissionKind_MISSION_KIND_TAKE_FOR, 120, 120, true},
		{missions.TakeFrom{Flag: "ie", Goal: 80}, missionsv1.MissionKind_MISSION_KIND_TAKE_FROM, 80, 10, false},
		{missions.TakeIn{Ground: "ru", Goal: 300}, missionsv1.MissionKind_MISSION_KIND_TAKE_IN, 300, 0, false},
		{missions.TakeFromIn{Flag: "ie", Ground: "ca", Goal: 40}, missionsv1.MissionKind_MISSION_KIND_TAKE_FROM_IN, 40, 40, false},
		{missions.CatchBoxes{Goal: 3}, missionsv1.MissionKind_MISSION_KIND_CATCH_BOXES, 3, 3, true},
		{missions.AnswerQuizzes{Goal: 2}, missionsv1.MissionKind_MISSION_KIND_ANSWER_QUIZZES, 2, 1, false},
		{missions.BombIn{Ground: "aq", Goal: 1}, missionsv1.MissionKind_MISSION_KIND_BOMB_IN, 1, 1, true},
		{missions.ShieldTiles{Shields: 10, Goal: 2}, missionsv1.MissionKind_MISSION_KIND_SHIELD_TILES, 2, 0, false},
		{missions.FortifyTiles{Goal: 20}, missionsv1.MissionKind_MISSION_KIND_FORTIFY_TILES, 20, 20, true},
	}
	want := &missionsv1.DayTotals{Day: protoOf(day(0)), Briefs: 1, FinishedAny: 1}
	for _, mission := range drawn {
		kept := s.drawn(ada, at, mission.order, mission.progress, mission.paid)
		totals := &missionsv1.KindTotals{Kind: mission.kind, Drawn: 1, Goals: mission.goal, Progress: uint64(mission.progress)}
		if mission.progress > 0 {
			totals.Started = 1
		}
		if !kept.DoneAt.IsZero() {
			totals.Done = 1
		}
		if mission.paid {
			totals.Paid = 1
		}
		want.Kinds = append(want.Kinds, totals)
	}

	answer, err := s.query().Totals(s.T().Context(), day(0), day(1))

	s.Require().NoError(err)
	s.True(proto.Equal(&missionsv1.GetMissionTotalsResponse{Days: []*missionsv1.DayTotals{want}}, answer), "%v", answer)
}

func (s *testSuite) TestTheDaysCountTheAccountsDrawnAndWhoFinishedOne() {
	at := day(1).Add(time.Hour)
	s.drawn(ada, at, missions.CatchBoxes{Goal: 3}, 3, true)
	s.drawn(ada, at, missions.CatchBoxes{Goal: 5}, 2, false)
	s.drawn(bob, at, missions.AnswerQuizzes{Goal: 2}, 2, true)
	s.drawn(cleo, at, missions.CatchBoxes{Goal: 4}, 0, false)

	answer, err := s.query().Totals(s.T().Context(), day(0), day(2))

	s.Require().NoError(err)
	s.True(proto.Equal(&missionsv1.GetMissionTotalsResponse{Days: []*missionsv1.DayTotals{
		{Day: protoOf(day(0))},
		{Day: protoOf(day(1)), Briefs: 3, FinishedAny: 2, Kinds: []*missionsv1.KindTotals{
			{Kind: missionsv1.MissionKind_MISSION_KIND_CATCH_BOXES, Drawn: 3, Started: 2, Done: 1, Paid: 1, Goals: 12, Progress: 5},
			{Kind: missionsv1.MissionKind_MISSION_KIND_ANSWER_QUIZZES, Drawn: 1, Started: 1, Done: 1, Paid: 1, Goals: 2, Progress: 2},
		}},
	}}, answer), "%v", answer)
}

func (s *testSuite) TestOnlyTheDaysThatStartedInTheWindowAreReadOldestFirst() {
	for _, n := range []int{0, 2, 1, 3} {
		s.drawn(ada, day(n).Add(6*time.Hour), missions.CatchBoxes{Goal: 3}, 1, false)
	}

	answer, err := s.query().Totals(s.T().Context(), day(0).Add(time.Hour), day(3))

	s.Require().NoError(err)
	kinds := []*missionsv1.KindTotals{{Kind: missionsv1.MissionKind_MISSION_KIND_CATCH_BOXES, Drawn: 1, Started: 1, Goals: 3, Progress: 1}}
	s.True(proto.Equal(&missionsv1.GetMissionTotalsResponse{Days: []*missionsv1.DayTotals{
		{Day: protoOf(day(1)), Briefs: 1, Kinds: kinds},
		{Day: protoOf(day(2)), Briefs: 1, Kinds: kinds},
	}}, answer), "%v", answer)
}

func (s *testSuite) TestAnUnsetUntilIsNow() {
	answer, err := s.query().Totals(s.T().Context(), day(3).Add(-time.Hour), time.Time{})

	s.Require().NoError(err)
	s.Empty(answer.GetDays(), "the day starts at now, so not before it")
}

func (s *testSuite) TestAWindowThatIsNoneOrLongerThanAMonthIsRefused() {
	for _, window := range [][2]time.Time{
		{{}, now},
		{now, now},
		{now, firstDay},
		{now.Add(-31*24*time.Hour - time.Nanosecond), now},
	} {
		_, err := s.query().Totals(s.T().Context(), window[0], window[1])

		s.ErrorIs(err, totals_query.ErrInvalidWindow, window)
	}
}
