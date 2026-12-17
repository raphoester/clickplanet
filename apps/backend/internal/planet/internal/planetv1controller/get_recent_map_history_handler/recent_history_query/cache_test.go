package recent_history_query_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras/postgres_era_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_recent_map_history_handler/recent_history_query"
)

func (s *testSuite) ready() (*recent_history_query.PostgresQuery, *planetv1.MapHistory) {
	ctx := s.T().Context()
	q := s.open()
	caller, cancel := context.WithCancel(ctx)
	_, _, err := q.RecentHistory(caller)
	cancel()
	s.Require().ErrorIs(err, recent_history_query.ErrUnavailable)
	s.Require().True(q.Busy())
	s.Require().NoError(q.Next(ctx))
	history, _, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.False(q.Busy())
	return q, history
}

func (s *testSuite) pauseAtMapRead(q *recent_history_query.PostgresQuery) (<-chan error, func()) {
	ctx := s.T().Context()
	s.tiles.entered, s.tiles.release = make(chan struct{}, 1), make(chan struct{})
	release := sync.OnceFunc(func() { close(s.tiles.release) })
	s.T().Cleanup(release)
	done := make(chan error, 1)
	go func() { done <- q.Next(ctx) }()
	select {
	case <-s.tiles.entered:
	case err := <-done:
		s.FailNow("build ended before the map read", "%v", err)
	case <-time.After(2 * time.Second):
		s.FailNow("the build never started")
	}
	return done, release
}

func (s *testSuite) TestARestartServesTheStepWithoutABuildAndManyCallersGetItWhileOneBuildRuns() {
	ctx := s.T().Context()
	s.tiles.now = mapOf("fr")
	_, first := s.ready()
	q := s.open()
	kept, _, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.True(proto.Equal(first, kept))
	s.False(q.Busy())
	s.Equal(int32(1), s.tiles.reads.Load())

	s.clock.Advance(30 * time.Minute)
	stale, next, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.Same(kept, stale)
	s.Equal(until.Add(30*time.Minute), next)
	done, release := s.pauseAtMapRead(q)
	var callers sync.WaitGroup
	errs := make([]error, 24)
	for i := range errs {
		callers.Go(func() {
			answer, at, err := q.RecentHistory(ctx)
			errs[i] = err
			s.Same(kept, answer)
			s.Equal(next, at)
		})
	}
	callers.Wait()
	for _, err := range errs {
		s.Require().NoError(err)
	}
	release()
	s.Require().NoError(<-done)
	s.False(q.Busy())
	s.Equal(int32(2), s.tiles.reads.Load())
	answer, at, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.NotSame(kept, answer)
	s.Equal(until.Add(time.Hour), at)
	s.False(q.Busy())
}

func (s *testSuite) TestFailedBuildKeepsTheOldAnswerUntilAnotherRequestRetries() {
	ctx := s.T().Context()
	s.tiles.now = mapOf("fr")
	q, first := s.ready()
	s.clock.Advance(30 * time.Minute)
	s.tiles.err = errors.New("map read failed")
	old, _, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.Same(first, old)
	s.Require().ErrorIs(q.Next(ctx), s.tiles.err)
	s.False(q.Busy())
	s.Equal(int32(2), s.tiles.reads.Load())

	restored, _, err := s.open().RecentHistory(ctx)
	s.Require().NoError(err)
	s.True(proto.Equal(first, restored))
	s.tiles.err = nil
	old, _, err = q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.Same(first, old)
	s.True(q.Busy())
	s.Require().NoError(q.Next(ctx))
	s.Equal(int32(3), s.tiles.reads.Load())
}

func (s *testSuite) TestAfterTwoStepsTheSavedDayIsRebuiltWithoutOfferingAnOldVideo() {
	ctx := s.T().Context()
	s.tiles.now = mapOf("fr")
	s.ready()
	s.clock.Advance(time.Hour)
	q := s.open()
	answer, _, err := q.RecentHistory(ctx)
	s.Require().ErrorIs(err, recent_history_query.ErrUnavailable)
	s.Nil(answer)
	s.True(q.Busy())
	s.Require().NoError(q.Next(ctx))
	_, next, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.Equal(until.Add(90*time.Minute), next)
}

func (s *testSuite) TestARevisionReadFailureIsNotACacheMiss() {
	q := s.open()
	ctx, cancel := context.WithCancel(s.T().Context())
	cancel()
	_, _, err := q.RecentHistory(ctx)
	s.Require().ErrorIs(err, context.Canceled)
	s.NotErrorIs(err, recent_history_query.ErrUnavailable)
	s.False(q.Busy())
}

func (s *testSuite) forget() {
	s.Require().NoError(s.store.Save(s.T().Context(), inmemory_ledger_storage.Changes{
		From: 2, Entries: slices.Values([]inmemory_ledger_storage.Stored{}),
		Marks: inmemory_ledger_storage.Marks{Forgotten: map[ledger.Caller]ledger.Span{{Account: eve}: {Before: 2}}},
	}))
}

func (s *testSuite) TestAChangedWorldRefusesMemoryAndPostgresEvenWithinTheStep() {
	ctx := s.T().Context()
	for _, change := range []struct {
		name  string
		apply func()
	}{
		{"revert", s.forget},
		{"reset", func() {
			_, err := s.db.On(ctx).ExecContext(ctx, `INSERT INTO map_resets (id,at) VALUES ('next',$1)`, until.Add(-time.Hour))
			s.Require().NoError(err)
		}},
		{"switch", func() {
			s.Require().NoError(postgres_era_store.New(s.db).Start(ctx, clicks.World.On(eras.Earth2.ID), until.Add(-time.Hour)))
		}},
	} {
		s.Run(change.name, func() {
			s.SetupTest()
			s.tiles.now = mapOf("cn")
			s.record(map[ledger.Caller]ledger.Span{}, take(eve, 1, "fr", "cn", until.Add(-time.Hour)))
			q, _ := s.ready()
			change.apply()
			for _, reader := range []*recent_history_query.PostgresQuery{q, s.open()} {
				answer, _, err := reader.RecentHistory(ctx)
				s.Require().ErrorIs(err, recent_history_query.ErrUnavailable)
				s.Nil(answer)
				s.True(reader.Busy())
			}
		})
	}
}

func (s *testSuite) TestARevertDuringTheBuildDiscardsItsResult() {
	ctx := s.T().Context()
	s.tiles.now = mapOf("cn")
	s.record(map[ledger.Caller]ledger.Span{}, take(eve, 1, "fr", "cn", until.Add(-time.Hour)))
	q, _ := s.ready()
	s.clock.Advance(30 * time.Minute)
	_, _, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	done, release := s.pauseAtMapRead(q)
	s.forget()
	_, _, err = q.RecentHistory(ctx)
	s.Require().ErrorIs(err, recent_history_query.ErrUnavailable)
	release()
	s.Require().ErrorIs(<-done, recent_history_query.ErrUnavailable)
	s.False(q.Busy())
	_, _, err = s.open().RecentHistory(ctx)
	s.Require().ErrorIs(err, recent_history_query.ErrUnavailable)
}

func (s *testSuite) TestABoardSwitchCannotSaveThePreviousBoardsLiveTiles() {
	ctx := s.T().Context()
	s.tiles.now = mapOf("fr")
	q, _ := s.ready()
	next := clicks.World.On(eras.Earth2.ID)
	s.Require().NoError(postgres_era_store.New(s.db).Start(ctx, next, until.Add(-time.Hour)))
	_, _, err := q.RecentHistory(ctx)
	s.Require().ErrorIs(err, recent_history_query.ErrUnavailable)
	s.Require().ErrorIs(q.Next(ctx), recent_history_query.ErrUnavailable)
	s.tiles.playing, s.tiles.now = next, mapOf("de")
	_, history := s.ready()
	s.True(proto.Equal(wholeOf([]*planetv1.TileOwner{{Tile: 1, CountryId: "de"}}), history.GetFrames()[0].GetWhole()))
}

func (s *testSuite) TestTheErasureBeforeTheDaySurvivesItsRewindAndARestart() {
	ctx := s.T().Context()
	s.tiles.now = mapOf("fr")
	s.record(map[ledger.Caller]ledger.Span{{Account: eve}: {Before: 2}},
		take(eve, 1, "ie", "cn", since.Add(-80*time.Hour)),
		take(bob, 1, "cn", "fr", since.Add(2*time.Hour)))
	s.ready()
	_, err := s.db.On(ctx).ExecContext(ctx, `UPDATE ledger_events SET previous='de' WHERE position=1`)
	s.Require().NoError(err)
	s.clock.Advance(30 * time.Minute)
	q := s.open()
	_, _, err = q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.Require().NoError(q.Next(ctx))
	history, _, err := q.RecentHistory(ctx)
	s.Require().NoError(err)
	s.True(proto.Equal(wholeOf([]*planetv1.TileOwner{{Tile: 1, CountryId: "ie"}}), history.GetFrames()[0].GetWhole()))
}
