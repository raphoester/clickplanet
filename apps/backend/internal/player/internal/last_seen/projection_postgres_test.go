package last_seen_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/last_seen"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var (
	ada   = players.AccountID{15: 1}
	grace = players.AccountID{15: 2}
	at    = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite
	db         *cppg.Postgres
	projection *last_seen.PostgresProjection
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "player", migrations.FS)
	s.projection = last_seen.NewPostgresProjection(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) seen(account players.AccountID, when time.Time) {
	s.Require().NoError(s.projection.Seen(s.T().Context(), account, when))
}

func (s *testSuite) left(account players.AccountID, when time.Time) {
	s.Require().NoError(s.projection.Left(s.T().Context(), account, when))
}

func (s *testSuite) kept(account players.AccountID) (time.Time, bool) {
	var seenAt time.Time
	err := s.db.On(s.T().Context()).QueryRowContext(s.T().Context(), `
		SELECT seen_at FROM last_seen WHERE account_id = $1
	`, uuid.UUID(account)).Scan(&seenAt)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false
	}
	s.Require().NoError(err)
	return seenAt.UTC(), true
}

func (s *testSuite) assertKept(account players.AccountID, want time.Time) {
	s.T().Helper()
	got, ok := s.kept(account)
	s.Require().True(ok)
	s.Equal(want, got)
}

func (s *testSuite) TestAFirstAnnounceIsKept() {
	s.seen(ada, at)

	s.assertKept(ada, at)
}

func (s *testSuite) TestAnAnnounceWithinAMinuteOfTheKeptOneWritesNothing() {
	s.seen(ada, at)
	s.seen(ada, at.Add(30*time.Second))
	s.seen(ada, at.Add(time.Minute))

	s.assertKept(ada, at)
}

func (s *testSuite) TestAnAnnounceMoreThanAMinuteLaterMovesIt() {
	s.seen(ada, at)
	s.seen(ada, at.Add(time.Minute+time.Second))

	s.assertKept(ada, at.Add(time.Minute+time.Second))
}

func (s *testSuite) TestAnOlderAnnounceNeverMovesItBack() {
	s.seen(ada, at)
	s.seen(ada, at.Add(-time.Hour))

	s.assertKept(ada, at)
}

func (s *testSuite) TestALeaveIsKeptToTheSecondWithinTheMinute() {
	s.seen(ada, at)
	s.left(ada, at.Add(20*time.Second))

	s.assertKept(ada, at.Add(20*time.Second))
}

func (s *testSuite) TestAnOlderLeaveNeverMovesItBack() {
	s.seen(ada, at)
	s.left(ada, at.Add(-time.Second))

	s.assertKept(ada, at)
}

func (s *testSuite) TestALeaveOfAnAccountNeverAnnouncedKeepsNothing() {
	s.left(ada, at)

	_, ok := s.kept(ada)
	s.False(ok)
}

func (s *testSuite) TestAForgottenAccountLosesItsRowAndNoOtherDoes() {
	s.seen(ada, at)
	s.seen(grace, at)

	s.Require().NoError(s.projection.Forget(s.T().Context(), ada))

	_, ok := s.kept(ada)
	s.False(ok)
	s.assertKept(grace, at)
}
