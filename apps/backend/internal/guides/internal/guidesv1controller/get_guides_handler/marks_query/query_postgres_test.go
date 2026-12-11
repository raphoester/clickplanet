package marks_query_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	guidesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/get_guides_handler/marks_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/guidemessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db         *cppg.Postgres
	projection *marks.PostgresProjection
	query      *marks_query.PostgresQuery
}

var (
	ada    = marks.AccountID{15: 1}
	bob    = marks.AccountID{15: 2}
	monday = time.Date(2026, 9, 14, 20, 0, 0, 0, time.UTC)
)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "guides", migrations.FS)
	s.projection = marks.NewPostgresProjection(s.db)
	s.query = marks_query.NewPostgresQuery(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) mark(guide marks.Guide, key string, at time.Time) marks.Mark {
	mark, err := marks.MarkOf(guide, key, at)
	s.Require().NoError(err)
	return mark
}

func (s *testSuite) keep(account marks.AccountID, given ...marks.Mark) {
	s.Require().NoError(s.projection.Keep(s.T().Context(), account, given))
}

func (s *testSuite) marks(account marks.AccountID) []*guidesv1.Mark {
	answer, err := s.query.Marks(s.T().Context(), account)
	s.Require().NoError(err)
	return answer.GetMarks()
}

func wire(guide guidesv1.Guide, key string, at time.Time) *guidesv1.Mark {
	return &guidesv1.Mark{Guide: guide, Key: key, AtUnixMs: at.UnixMilli()}
}

func (s *testSuite) TestAnAccountWithNoMarksReadsNone() {
	s.Empty(s.marks(ada))
}

func (s *testSuite) TestEachAccountReadsOnlyItsOwnMarks() {
	s.keep(ada, s.mark(marks.Fortify, "seen", monday))
	s.keep(bob, s.mark(marks.Clip, "post-1", monday))

	s.Equal([]*guidesv1.Mark{wire(guidesv1.Guide_GUIDE_FORTIFY, "seen", monday)}, s.marks(ada))
}

func (s *testSuite) TestTwoBrowsersKeepTheUnionAndTheLaterTime() {
	s.keep(ada, s.mark(marks.FlagPlayed, "fr", monday), s.mark(marks.Clip, "post-1", monday))
	s.keep(ada, s.mark(marks.FlagPlayed, "fr", monday.Add(-time.Hour)), s.mark(marks.Clip, "post-2", monday))
	s.keep(ada, s.mark(marks.FlagPlayed, "fr", monday.Add(time.Hour)))

	s.ElementsMatch([]*guidesv1.Mark{
		wire(guidesv1.Guide_GUIDE_CLIP, "post-1", monday),
		wire(guidesv1.Guide_GUIDE_CLIP, "post-2", monday),
		wire(guidesv1.Guide_GUIDE_FLAG_PLAYED, "fr", monday.Add(time.Hour)),
	}, s.marks(ada))
}

func (s *testSuite) TestTheSameMarkTwiceInOneCallKeepsTheLaterTime() {
	s.keep(ada, s.mark(marks.Streak, "4", monday.Add(time.Hour)), s.mark(marks.Streak, "4", monday))

	s.Equal([]*guidesv1.Mark{wire(guidesv1.Guide_GUIDE_STREAK, "4", monday.Add(time.Hour))}, s.marks(ada))
}

func (s *testSuite) TestAGuideKeepsOnlyItsNewestMarks() {
	given := make([]marks.Mark, 0, marks.Kept+5)
	for i := range marks.Kept + 5 {
		given = append(given, s.mark(marks.Clip, fmt.Sprintf("post-%d", i), monday.Add(time.Duration(i)*time.Minute)))
	}
	s.keep(ada, s.mark(marks.Fortify, "seen", monday.Add(-time.Hour)))
	s.keep(ada, given...)

	read := s.marks(ada)

	s.Len(read, marks.Kept+1)
	s.Contains(read, wire(guidesv1.Guide_GUIDE_FORTIFY, "seen", monday.Add(-time.Hour)), "another guide is not pruned")
	s.NotContains(read, wire(guidesv1.Guide_GUIDE_CLIP, "post-4", monday.Add(4*time.Minute)))
	s.Contains(read, wire(guidesv1.Guide_GUIDE_CLIP, "post-5", monday.Add(5*time.Minute)))
}

func (s *testSuite) TestPostgresKeepsEveryGuideTheWireNames() {
	for value := range guidesv1.Guide_name {
		guide, ok := guidemessage.GuideOf(guidesv1.Guide(value))
		if ok {
			s.keep(ada, s.mark(guide, "seen", monday))
		}
	}

	s.Len(s.marks(ada), len(guidesv1.Guide_name)-1)
}

func (s *testSuite) TestAForgottenAccountLosesItsMarks() {
	s.keep(ada, s.mark(marks.Fortify, "seen", monday))
	s.keep(bob, s.mark(marks.Fortify, "seen", monday))

	s.Require().NoError(s.projection.Forget(s.T().Context(), ada))

	s.Empty(s.marks(ada))
	s.Len(s.marks(bob), 1)
}
