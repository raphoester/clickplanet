package postgres_tile_store_test

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

func (s *testSuite) TestWorldVoidCheckpointFollowsMap() {
	ctx := s.T().Context()
	payload := []byte{0, 8, 72, 5}
	s.Require().NoError(s.store.SaveVoid(ctx, clicks.WorldStage, payload))
	_, err := s.store.Wipe(ctx, clicks.World, func(context.Context) (bool, error) { return false, nil })
	s.Require().NoError(err)
	data, err := s.store.LoadVoid(ctx, clicks.World)
	s.Require().NoError(err)
	s.Equal(payload, data)
	_, err = s.store.Wipe(ctx, clicks.World, func(context.Context) (bool, error) { return true, nil })
	s.Require().NoError(err)
	data, err = s.store.LoadVoid(ctx, clicks.World)
	s.Require().NoError(err)
	s.Empty(data)
}
