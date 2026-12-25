//go:build testing

package postgres_tile_store_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/apply_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/read_occupation_handler"

	"github.com/google/uuid"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/record_occupation_strikes_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/tell_occupation_days_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"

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
	type port struct {
		read_occupation_handler.ReadOccupationHandler
		apply_occupation_handler.ApplyOccupationHandler
	}
	type combined struct {
		*storage.Storage
		*world.Pilot
	}
	boot := func() *combined {
		now = now.Add(time.Minute)
		tiles := storage.New(clicks.OneGround{Ground: g}, clicks.NewPlayed(), clicks.NoCapitals(), storage.Config{},
			s.store, s.db, &storage.RecordedPlacements{}, cptime.NewFixedClock(now), logger)
		s.Require().NoError(tiles.Load(ctx, clicks.World.On(eras.Earth2.ID)))
		return &combined{tiles, world.New(s.T(), g, port{read_occupation_handler.New(tiles), apply_occupation_handler.New(tiles)})}
	}
	const origin = uint32(79722)
	tiles := boot()
	s.Require().NoError(tiles.Set(ctx, origin, "fr"))
	preview, err := tiles.WorldVoid(ctx, &world.Placement{Origin: origin})
	s.Require().NoError(err)
	settings := world.DefaultSettings()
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
	for range world.OpeningBeats {
		tiles.PulseVoid()
	}
	s.checkVoidStrikeRollback(tiles.Storage, g)
	live, err := tiles.WorldVoid(ctx, nil)
	s.Require().NoError(err)
	paused, err := tiles.ControlWorldVoid(ctx, world.Order{Action: "pause", Revision: live.Revision, Board: live.Board})
	s.Require().NoError(err)
	tiles = boot()
	tiles.PulseVoid()
	after, err := tiles.WorldVoid(ctx, nil)
	s.Require().NoError(err)
	s.True(after.Regulatory.Paused)
	s.Equal(paused.Area, after.Area)
	s.Equal(paused.Regulatory, after.Regulatory)
	s.NotEqual(paused.Revision, after.Revision)
	// The documented offline rollback can only unwrap a stopped world.
	const rollbackSQL = `UPDATE world_void SET state = substring(state FROM 17)
        WHERE map='world' AND substring(state FROM 1 FOR 7) = convert_to('CPIDLE1','UTF8')`
	unwrap := func(want int64) {
		r, execErr := s.db.On(ctx).ExecContext(ctx, rollbackSQL)
		s.Require().NoError(execErr)
		n, countErr := r.RowsAffected()
		s.Require().NoError(countErr)
		s.Equal(want, n)
	}
	unwrap(0)
	s.True(tiles.Covered(origin))
	s.Zero(tiles.Held("fr"))
	_, err = tiles.ControlWorldVoid(ctx, world.Order{Action: "stop", Revision: after.Revision, Board: after.Board})
	s.Require().NoError(err)
	tiles = boot()
	s.False(tiles.Covered(origin))
	s.Equal(1, tiles.Held("fr"))
	unwrap(1)
	unwrap(0)
	var data []byte
	s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, "SELECT state FROM world_void WHERE map='world'").Scan(&data))
	old := world.Restored(s.T(), g, data, nil)
	s.Nil(old.Live)
	s.Equal(after.Strikes, old.Strikes)
	s.Equal(after.Liberated, old.Liberated)
	s.InDelta(after.Power, old.History.Power, 1e-9)
}

func (s *testSuite) checkVoidStrikeRollback(tiles *storage.Storage, g *clicks.Ground) {
	last := g.Tiles()
	ctx := s.T().Context()
	view, err := tiles.StateBatchDense(1, last)
	s.Require().NoError(err)
	var aim clicks.OccupationTarget
	for _, cell := range view.Occupation.Cells {
		if cell.Open && cell.HP == 3 {
			aim = clicks.OccupationTarget{Opening: view.Occupation.Opening, Tile: cell.ID, Born: cell.Born}
			break
		}
	}
	s.Require().NotZero(aim.Tile)
	account := cpsession.AccountID(uuid.New())
	record := record_occupation_strikes_usecase.New(s.store, cpoutbox.New(s.db))
	rollback := errors.New("roll back after queueing the total")
	tiles.RecordOccupationStrikes = func(ctx context.Context, strikes clicks.OccupationStrikes) error {
		if err := record.Execute(ctx, strikes); err != nil {
			return err
		}
		return rollback
	}
	tiles.RecordOccupationDays = tell_occupation_days_usecase.New(cpoutbox.New(s.db)).Execute
	check := func(wantHits, wantEvents int) {
		var hits, events, days int
		s.Require().NoError(s.db.On(ctx).QueryRowContext(ctx, `
			SELECT COALESCE((SELECT total FROM void_strikes WHERE account_id = $1), 0),
				(SELECT count(*) FROM outbox WHERE event = 'planet.v1.VoidStruck'),
				(SELECT count(*) FROM outbox WHERE event = 'planet.v1.VoidPlayed')
		`, uuid.UUID(account)).Scan(&hits, &events, &days))
		s.Equal(wantHits, hits)
		s.Equal(wantEvents, events)
		s.Equal(wantEvents, days, "the day is told with the hits or not at all")
		data, err := s.store.LoadOccupation(ctx, clicks.World)
		s.Require().NoError(err)
		payload, journal, _ := storage.SavedOccupation(s.T(), data)
		saved := world.Restored(s.T(), g, payload, journal)
		s.EqualValues(wantHits, saved.Strikes)
	}
	s.Require().True(tiles.StrikeOccupation(aim, account, func() bool { return true }))
	s.Require().ErrorIs(tiles.Flush(ctx), rollback)
	check(0, 0)
	tiles.RecordOccupationStrikes = record.Execute
	s.Require().True(tiles.StrikeOccupation(aim, account, func() bool { return true }))
	s.Require().NoError(tiles.Flush(ctx))
	check(2, 1)
}
