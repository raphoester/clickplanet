package postgres_stats_store_test

import (
	"context"
	"errors"
	"sync"
	"time"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

func (s *testSuite) TestAPaidFreezeRetainsBothAnswersThroughAUsedFreeze() {
	ctx := s.T().Context()
	player := accounts.AccountID{15: 1}
	events := cpredis.NewRecordedEvents()
	rules := func() stats.FreezeRules { return stats.FreezeRules{Held: 1} }
	handler := internal_grant_freezes_handler.New(grant_freezes_usecase.New(s.store, record_stats_usecase.New(s.store, events), rules).WithPaidGrants(s.store))
	give := func(id string) (uint32, error) {
		res, err := handler.GrantFreezes(ctx, connect.NewRequest(&progressionv1.InternalGrantFreezesRequest{
			AccountId: player.String(), GrantId: "shekels:" + id, Freezes: 1,
		}))
		if err != nil {
			return 0, err //nolint:wrapcheck // the test checks the Connect code.
		}
		return res.Msg.GetKept(), nil
	}

	_, err := give("first")
	s.Equal(connect.CodeFailedPrecondition, connect.CodeOf(err))
	_, err = s.store.Stats(ctx, player)
	s.Require().ErrorIs(err, stats.ErrNoStats, "no invented player activity")
	s.Require().NoError(s.store.Record(ctx, player, stats.TakeAt(0, 0, at)))
	_, err = give("first")
	s.Equal(connect.CodeFailedPrecondition, connect.CodeOf(err))

	var (
		wg      sync.WaitGroup
		answers [8]uint32
		errs    [8]error
	)
	for i := range answers {
		wg.Go(func() {
			answers[i], errs[i] = give("second")
		})
	}
	wg.Wait()
	for i, answer := range answers {
		s.Require().NoError(errs[i])
		s.Equal(uint32(1), answer)
	}
	kept, err := give("third")
	s.Require().NoError(err)
	s.Zero(kept, "full")
	counted, err := s.store.Stats(ctx, player)
	s.Require().NoError(err)
	s.Equal(uint32(1), counted.FreezesHeld())
	s.True(counted.Granted("shekels:second"))
	s.False(counted.Granted("coins:second"))
	s.Equal(uint64(1), counted.DaysPlayed())
	s.Empty(events.Published(), "paid inventory triggers no title or level checks")

	s.Require().NoError(s.store.Record(ctx, player, stats.TakeAt(1, 0, at.Add(48*time.Hour))))
	for id, expected := range map[string]uint32{"second": 1, "third": 0} {
		got, err := give(id)
		s.Require().NoError(err)
		s.Equal(expected, got)
	}
	counted, err = s.store.Stats(ctx, player)
	s.Require().NoError(err)
	s.Zero(counted.FreezesHeld(), "neither retry adds a freeze")
	s.Equal(uint64(2), counted.DaysPlayed(), "the frozen day earns no play day")
	kept, err = give("fourth")
	s.Require().NoError(err)
	s.Equal(uint32(1), kept)
}

func (s *testSuite) TestAnUncommittedDecisionCanBeRetried() {
	ctx := s.T().Context()
	player := accounts.AccountID{15: 1}
	failure := errors.New("lost database connection")
	err := s.store.DecideFreeze(ctx, "shekels:retry", func(ctx context.Context) error {
		if err := s.store.Record(ctx, player, stats.TakeAt(0, 0, at)); err != nil {
			return err //nolint:wrapcheck // the test checks the returned error.
		}
		return failure
	})
	s.Require().ErrorIs(err, failure)
	_, err = s.store.Stats(ctx, player)
	s.Require().ErrorIs(err, stats.ErrNoStats)
	s.Require().NoError(s.store.DecideFreeze(ctx, "shekels:retry", func(context.Context) error { return nil }))
}
