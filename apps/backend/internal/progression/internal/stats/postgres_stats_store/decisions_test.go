package postgres_stats_store_test

import (
	"context"
	"errors"
	"sync"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_grant_freezes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_repair_streak_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/record_stats_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/repair_streak_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func (s *testSuite) TestOnlyOneSpendCanRepairTheLossAndBothOutcomesSurviveRetries() {
	ctx := s.T().Context()
	player := accounts.AccountID{15: 1}
	events := cpredis.NewRecordedEvents()
	lost := at.AddDate(0, 0, 2)
	clock := cptime.NewFixedClock(lost.Add(13 * time.Hour)) // Delivery follows midnight and the spend's deadline.
	handler := internal_repair_streak_handler.New(repair_streak_usecase.New(s.store, events, clock))
	repair := func(id string) (bool, error) {
		res, err := handler.RepairStreak(ctx, connect.NewRequest(&progressionv1.InternalRepairStreakRequest{
			GrantId: id, AccountId: player.String(), LostOn: stats.DayOf(lost).String(),
			AgreedAt: timestamppb.New(lost), ExpiresAt: timestamppb.New(lost.Add(12 * time.Hour)),
		}))
		if err != nil {
			return false, err //nolint:wrapcheck // the test checks the Connect error.
		}
		return res.Msg.GetRepaired(), nil
	}
	ok, err := repair("no-stats")
	s.Require().NoError(err)
	s.False(ok)
	_, err = s.store.Stats(ctx, player)
	s.Require().ErrorIs(err, stats.ErrNoStats)
	s.Require().NoError(s.store.Record(ctx, player, stats.Changes(
		stats.TakeAt(0, 0, at.AddDate(0, 0, -1)), stats.TakeAt(1, 0, at),
	)))
	ok, err = repair("no-stats")
	s.Require().NoError(err)
	s.False(ok, "a refusal survives a change in eligibility")

	var (
		wg      sync.WaitGroup
		answers [4]bool
		errs    [4]error
		takeErr error
	)
	ids := []string{"a", "b", "a", "b"}
	for i, id := range ids {
		wg.Go(func() { answers[i], errs[i] = repair(id) })
	}
	wg.Go(func() { takeErr = s.store.Record(ctx, player, stats.TakeAt(2, 0, lost)) })
	wg.Wait()
	s.Require().NoError(takeErr)
	for _, err := range errs {
		s.Require().NoError(err)
	}
	s.NotEqual(answers[0], answers[1])
	s.Equal(answers[0], answers[2])
	s.Equal(answers[1], answers[3])
	s.Len(events.Published(), 1)
	counted, err := s.store.Stats(ctx, player)
	s.Require().NoError(err)
	s.Equal(stats.StreakOf(4, stats.DayOf(lost)), counted.Streak())
	s.Equal(uint64(3), counted.DaysPlayed())
	s.Equal([]stats.Day{stats.DayOf(at).Following()}, counted.ForgivenDays())
	s.Empty(counted.Repairable(stats.DayOf(lost)))

	s.Require().NoError(s.store.Forget(ctx, player))
	clock.Advance(72 * time.Hour)
	for i, id := range ids {
		replayed, err := repair(id)
		s.Require().NoError(err)
		s.Equal(answers[i], replayed)
	}
	s.Len(events.Published(), 1)
}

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
