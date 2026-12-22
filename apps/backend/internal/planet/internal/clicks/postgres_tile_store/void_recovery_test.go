//go:build testing

package postgres_tile_store_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/record_void_strikes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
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
	for range organism.OpeningBeats {
		tiles.PulseVoid()
	}
	s.checkVoidStrikeRollback(tiles, g.Tiles())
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

func (s *testSuite) checkVoidStrikeRollback(tiles *storage.Storage, last uint32) {
	ctx := s.T().Context()
	view, err := tiles.StateBatchDense(1, last)
	s.Require().NoError(err)
	var aim world.Target
	for _, cell := range view.Void.Cells {
		if cell.Open && cell.HP == 3 {
			aim = world.Target{Opening: view.Void.Opening, Tile: cell.ID, Born: cell.Born}
			break
		}
	}
	s.Require().NotZero(aim.Tile)
	account := cpsession.AccountID(uuid.New())
	record := record_void_strikes_usecase.New(s.store, cpoutbox.New(s.db))
	rollback := errors.New("roll back after queueing the total")
	tiles.RecordVoidStrikes = func(ctx context.Context, strikes clicks.VoidStrikes) error {
		if err := record.Execute(ctx, strikes); err != nil {
			return err
		}
		return rollback
	}
	check := func(wantHits, wantEvents int) {
		var hits, events int
		s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, `
			SELECT COALESCE((SELECT total FROM void_strikes WHERE account_id = $1), 0),
				(SELECT count(*) FROM outbox WHERE event = 'planet.v1.VoidStruck')
		`, uuid.UUID(account)).Scan(&hits, &events))
		s.Equal(wantHits, hits)
		s.Equal(wantEvents, events)
		data, err := s.store.LoadVoid(ctx, clicks.World)
		s.Require().NoError(err)
		saved, err := world.Decode(data)
		s.Require().NoError(err)
		s.EqualValues(wantHits, saved.Strikes)
	}
	s.Require().True(tiles.StrikeVoid(aim, account, func() bool { return true }))
	s.Require().ErrorIs(tiles.Flush(ctx), rollback)
	check(0, 0)
	tiles.RecordVoidStrikes = record.Execute
	s.Require().True(tiles.StrikeVoid(aim, account, func() bool { return true }))
	s.Require().NoError(tiles.Flush(ctx))
	check(2, 1)
}
