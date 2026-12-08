package move_arena_end_usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/move_arena_end_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	opened = time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC)
	ends   = time.Date(2026, 12, 7, 22, 0, 0, 0, time.UTC)
	freeze = 8 * time.Second
)

type testSuite struct {
	suite.Suite

	clock   *cptime.FixedClock
	store   *arenas.MemoryStore
	inPlay  *arenas.InPlay
	useCase *move_arena_end_usecase.UseCase
	opening arenas.Opening
}

func TestMoveArenaEnd(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (s *testSuite) SetupTest() {
	s.clock = cptime.NewFixedClock(opened.Add(time.Hour))
	s.store = arenas.NewMemoryStore()
	s.inPlay = arenas.NewInPlay(s.clock)
	s.useCase = move_arena_end_usecase.New(s.store, s.inPlay)
	s.opening = arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: opened, Freeze: freeze}
	s.Require().NoError(s.store.Open(s.T().Context(), s.opening))
	s.inPlay.Open(s.opening)
}

func (s *testSuite) endKept() time.Time {
	arena, err := s.store.Find(s.T().Context(), "battle")
	s.Require().NoError(err)
	return arena.Opening.EndsAt
}

func (s *testSuite) TestASoonerEndIsKeptAndFreezesFromItsFreeze() {
	sooner := s.clock.Now().Add(time.Minute)

	moving, moved, err := s.useCase.Execute(s.T().Context(), "battle", sooner)

	s.Require().NoError(err)
	s.True(moved)
	s.Equal(arenas.Moving{ID: "battle", EndsAt: sooner}, moving)
	s.Equal(sooner, s.endKept())
	s.False(bool(s.inPlay.Freeze()), "a minute before the new end")
	s.clock.Advance(time.Minute - freeze)
	s.True(bool(s.inPlay.Freeze()), "from its freeze before the new end")
}

func (s *testSuite) TestAnEndWithinTheFreezeOrPastFreezesAtOnce() {
	for _, endsAt := range []time.Time{s.clock.Now().Add(5 * time.Second), s.clock.Now().Add(-time.Minute)} {
		s.SetupTest()

		_, moved, err := s.useCase.Execute(s.T().Context(), "battle", endsAt)

		s.Require().NoError(err)
		s.True(moved)
		s.True(bool(s.inPlay.Freeze()), endsAt)
	}
}

func (s *testSuite) TestALaterEndIsRefused() {
	_, moved, err := s.useCase.Execute(s.T().Context(), "battle", ends.Add(time.Minute))

	s.Require().ErrorIs(err, arenas.ErrRefused)
	s.False(moved)
	s.Equal(ends, s.endKept())
}

func (s *testSuite) TestTheSameEndAgainChangesNothing() {
	sooner := s.clock.Now().Add(time.Minute)
	_, _, err := s.useCase.Execute(s.T().Context(), "battle", sooner)
	s.Require().NoError(err)

	_, moved, err := s.useCase.Execute(s.T().Context(), "battle", sooner)

	s.Require().NoError(err)
	s.False(moved)
}

func (s *testSuite) TestAnArenaNeverOpenedOrClosedIsRefused() {
	_, _, err := s.useCase.Execute(s.T().Context(), "never", s.clock.Now())
	s.Require().ErrorIs(err, arenas.ErrRefused)

	s.Require().NoError(s.store.Close(s.T().Context(), arenas.Closing{ID: "battle", ClosedAt: s.clock.Now()}))
	_, _, err = s.useCase.Execute(s.T().Context(), "battle", s.clock.Now())
	s.Require().ErrorIs(err, arenas.ErrRefused)
}

func (s *testSuite) TestAFinishedArenaMovesItsEndAndStaysFrozen() {
	s.Require().NoError(s.store.Finish(s.T().Context(), arenas.Finishing{ID: "battle", FinishedAt: s.clock.Now()}))
	s.inPlay.Finish("battle")

	_, moved, err := s.useCase.Execute(s.T().Context(), "battle", s.clock.Now().Add(30*time.Second))

	s.Require().NoError(err)
	s.True(moved)
	s.True(bool(s.inPlay.Freeze()))
}

func (s *testSuite) TestAMovedEndOutlivesARestart() {
	sooner := s.clock.Now().Add(5 * time.Second)
	_, _, err := s.useCase.Execute(s.T().Context(), "battle", sooner)
	s.Require().NoError(err)

	booted := arenas.NewInPlay(s.clock)
	playing, err := s.store.Playing(s.T().Context())
	s.Require().NoError(err)
	booted.Resume(playing)

	s.Equal(sooner, playing.Opening.EndsAt)
	s.True(bool(booted.Freeze()), "the boot freezes from the moved end's freeze")
}

func (s *testSuite) TestAFailedKeepFreezesNothing() {
	s.store.Failing = errors.New("postgres is down")

	_, moved, err := s.useCase.Execute(s.T().Context(), "battle", s.clock.Now())

	s.Require().Error(err)
	s.False(moved)
	s.False(bool(s.inPlay.Freeze()))
}
