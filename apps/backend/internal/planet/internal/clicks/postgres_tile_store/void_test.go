package postgres_tile_store_test

import (
	"context"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func (s *testSuite) TestOccupationStrikesAccumulateOnceAcrossCheckpointsAndRetries() {
	ctx := s.T().Context()
	ana, ben := cpsession.AccountID(uuid.New()), cpsession.AccountID(uuid.New())
	count := func(batch clicks.OccupationStrikes) map[cpsession.AccountID]uint64 {
		totals, err := s.store.CountOccupationStrikes(ctx, batch)
		s.Require().NoError(err)
		return totals
	}
	var first clicks.OccupationStrikes
	first.Add(ana)
	first.Add(ana)
	first.Add(ben)
	first.Add(cpsession.NoAccount)
	s.Equal(map[cpsession.AccountID]uint64{ana: 2, ben: 1}, count(first))
	s.Empty(count(first), "a lost acknowledgement can retry the same flush")

	var during clicks.OccupationStrikes
	during.Add(ana)
	during.Retry(first)
	s.Equal(map[cpsession.AccountID]uint64{ana: 3}, count(during), "just the new hit is added")
	s.Require().NoError(s.store.ForgetHolder(ctx, ben))
	var next clicks.OccupationStrikes
	next.Add(ana)
	next.Add(ben)
	s.Equal(map[cpsession.AccountID]uint64{ana: 4, ben: 1}, count(next))
}

func (s *testSuite) TestWorldVoidCheckpointFollowsMap() {
	ctx := s.T().Context()
	payload := []byte{0, 8, 72, 5}
	s.Require().NoError(s.store.SaveOccupation(ctx, clicks.WorldStage, payload))
	_, err := s.store.Wipe(ctx, clicks.World, func(context.Context) (bool, error) { return false, nil })
	s.Require().NoError(err)
	data, err := s.store.LoadOccupation(ctx, clicks.World)
	s.Require().NoError(err)
	s.Equal(payload, data)
	_, err = s.store.Wipe(ctx, clicks.World, func(context.Context) (bool, error) { return true, nil })
	s.Require().NoError(err)
	data, err = s.store.LoadOccupation(ctx, clicks.World)
	s.Require().NoError(err)
	s.Empty(data)
}
