//go:build testing

package postgres_tile_store_test

import (
	"log/slog"
	"testing"
	"time"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func (s *testSuite) TestWorldVoidAndOwnersCommitTogether() {
	if testing.Short() {
		s.T().Skip("full board")
	}
	ctx := s.T().Context()
	logger := slog.New(slog.DiscardHandler)
	boards := embedded_board.New(mapdata.FS(), mapdata.Carries(), func(string) bool { return true }, logger)
	s.Require().NoError(boards.Load())
	g, err := boards.Ground(eras.Earth2.Name)
	s.Require().NoError(err)
	now := eras.Epoch
	boot := func() *storage.Storage {
		now = now.Add(time.Minute)
		tiles := storage.New(clicks.OneGround{Ground: g}, clicks.NewPlayed(), clicks.NoCapitals(), storage.Config{},
			s.store, s.db, &storage.RecordedPlacements{}, cptime.NewFixedClock(now), logger)
		s.Require().NoError(tiles.Load(ctx, clicks.World.On(eras.Earth2.ID)))
		return tiles
	}
	const origin = uint32(79722)
	tiles := boot()
	s.Require().NoError(tiles.Set(ctx, origin, "fr"))
	preview, err := tiles.WorldVoid(&world.Placement{Origin: origin})
	s.Require().NoError(err)
	settings := organism.DefaultSettings()
	// Refuse the checkpoint after the owner row has been sent to Postgres.
	// The failed flush must roll back both writes and keep both dirty.
	_, err = s.db.On(ctx).ExecContext(ctx, `ALTER TABLE world_void ADD CONSTRAINT refuse_checkpoint CHECK (false)`)
	s.Require().NoError(err)
	defer func() {
		_, err := s.db.On(ctx).ExecContext(ctx, `ALTER TABLE world_void DROP CONSTRAINT IF EXISTS refuse_checkpoint`)
		s.Require().NoError(err)
	}()
	_, err = tiles.ControlWorldVoid(ctx, world.Order{Action: "start", Origin: origin, Revision: preview.Revision, Board: g.Name(), Controls: &settings})
	s.Require().ErrorContains(err, "refuse_checkpoint")
	s.Empty(s.load())
	_, err = s.db.On(ctx).ExecContext(ctx, `ALTER TABLE world_void DROP CONSTRAINT refuse_checkpoint`)
	s.Require().NoError(err)
	s.Require().NoError(tiles.Flush(ctx))
	s.Equal("fr", s.load()[origin])
	for range 4 {
		tiles.PulseVoid()
	}
	live, err := tiles.WorldVoid(nil)
	s.Require().NoError(err)
	paused, err := tiles.ControlWorldVoid(ctx, world.Order{Action: "pause", Revision: live.Revision, Board: live.Board})
	s.Require().NoError(err)
	tiles = boot()
	tiles.PulseVoid()
	after, err := tiles.WorldVoid(nil)
	s.Require().NoError(err)
	s.True(after.Regulatory.Paused)
	s.Equal(paused.Area, after.Area)
	s.Equal(paused.Regulatory, after.Regulatory)
	s.NotEqual(paused.Revision, after.Revision)
	s.True(tiles.Covered(origin))
	s.Zero(tiles.Held("fr"))
	_, err = tiles.ControlWorldVoid(ctx, world.Order{Action: "stop", Revision: after.Revision, Board: after.Board})
	s.Require().NoError(err)
	tiles = boot()
	s.False(tiles.Covered(origin))
	s.Equal(1, tiles.Held("fr"))
}
