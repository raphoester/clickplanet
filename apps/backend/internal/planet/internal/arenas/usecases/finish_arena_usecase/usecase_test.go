package finish_arena_usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas/usecases/finish_arena_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	opened = time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC)
	ends   = time.Date(2026, 12, 7, 22, 0, 0, 0, time.UTC)
	freeze = 8 * time.Second
)

type standingMap struct{ standing clicks.Standing }

func (m *standingMap) Standing() clicks.Standing { return m.standing }

type toldStreams struct{ told []arenas.Finishing }

func (s *toldStreams) Finished(finishing arenas.Finishing) { s.told = append(s.told, finishing) }

type testSuite struct {
	suite.Suite

	clock   *cptime.FixedClock
	store   *arenas.MemoryStore
	outbox  *cpatomic.FakeOutbox
	played  *standingMap
	rules   arenas.Rules
	inPlay  *arenas.InPlay
	streams *toldStreams
	useCase *finish_arena_usecase.UseCase
}

func TestFinishArena(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (s *testSuite) SetupTest() {
	s.setUpAt(opened.Add(time.Hour))
}

func (s *testSuite) setUpAt(now time.Time) {
	s.clock = cptime.NewFixedClock(now)
	s.store = arenas.NewMemoryStore()
	s.outbox = &cpatomic.FakeOutbox{}
	s.played = &standingMap{standing: clicks.Standing{Flags: 1, Out: 3}}
	s.rules = arenas.Rules{On: true, KnockOut: true, EndsWhen: arenas.EndsWhenLastFlagStanding}
	s.inPlay = arenas.NewInPlay(s.clock)
	s.streams = &toldStreams{}
	s.useCase = finish_arena_usecase.New(cpatomic.FakeTransactioner{}, s.store, s.outbox, s.played,
		func() arenas.Rules { return s.rules }, s.inPlay, s.streams, s.clock)

	opening := arenas.Opening{ID: "battle", EndsAt: ends, OpenedAt: opened, Freeze: freeze}
	s.Require().NoError(s.store.Open(s.T().Context(), opening))
	s.inPlay.Open(opening)
}

func (s *testSuite) TestTheLastFlagStandingFinishesTheArenaAndFreezesItsMap() {
	finishing, finished, err := s.useCase.Execute(s.T().Context())

	s.Require().NoError(err)
	s.True(finished)
	now := s.clock.Now()
	s.Equal(arenas.Finishing{ID: "battle", FinishedAt: now}, finishing)
	at, kept := s.store.FinishedAt("battle")
	s.True(kept)
	s.Equal(now, at)
	s.Require().Len(s.outbox.Recorded(), 1)
	s.True(proto.Equal(&planetv1.ArenaFinished{ArenaId: "battle", FinishedAt: timestamppb.New(now)}, s.outbox.Recorded()[0]))
	s.True(bool(s.inPlay.Freeze()), "no play after it")
	s.Equal([]arenas.Finishing{finishing}, s.streams.told)
}

func (s *testSuite) TestAnArenaFinishesOnce() {
	_, _, err := s.useCase.Execute(s.T().Context())
	s.Require().NoError(err)
	s.clock.Advance(time.Second)

	_, finished, err := s.useCase.Execute(s.T().Context())

	s.Require().NoError(err)
	s.False(finished)
	s.Len(s.outbox.Recorded(), 1)
	s.Len(s.streams.told, 1)
}

func (s *testSuite) TestNothingFinishesWhileTheGameIsNotOver() {
	for name, change := range map[string]func(){
		"two flags stand":       func() { s.played.standing = clicks.Standing{Flags: 2, Out: 3} },
		"no knock-out yet":      func() { s.played.standing = clicks.Standing{Flags: 1} },
		"it plays to its end":   func() { s.rules.EndsWhen = arenas.EndsAtTime },
		"in the start's freeze": func() { s.setUpAt(opened.Add(freeze - time.Second)) },
		"in the end's freeze":   func() { s.setUpAt(ends.Add(-time.Second)) },
		"no arena plays":        func() { s.Require().NoError(s.store.Close(s.T().Context(), arenas.Closing{ID: "battle"})) },
	} {
		s.Run(name, func() {
			s.SetupTest()
			change()

			_, finished, err := s.useCase.Execute(s.T().Context())

			s.Require().NoError(err)
			s.False(finished)
			s.Empty(s.outbox.Recorded())
			s.Empty(s.streams.told)
			_, kept := s.store.FinishedAt("battle")
			s.False(kept)
		})
	}
}

func (s *testSuite) TestAFinishNotKeptFreezesNothingAndIsAskedAgain() {
	s.store.Failing = errors.New("postgres is down")

	_, finished, err := s.useCase.Execute(s.T().Context())

	s.Require().Error(err)
	s.False(finished)
	s.Empty(s.outbox.Recorded())
	s.False(bool(s.inPlay.Freeze()))
	s.Empty(s.streams.told)

	s.store.Failing = nil
	_, finished, err = s.useCase.Execute(s.T().Context())
	s.Require().NoError(err)
	s.True(finished)
}

func (s *testSuite) TestAFinishedArenaStaysFrozenAfterABoot() {
	_, _, err := s.useCase.Execute(s.T().Context())
	s.Require().NoError(err)

	playing, err := s.store.Playing(s.T().Context())
	s.Require().NoError(err)
	booted := arenas.NewInPlay(s.clock)
	booted.Resume(playing)

	s.True(bool(booted.Freeze()))
}
