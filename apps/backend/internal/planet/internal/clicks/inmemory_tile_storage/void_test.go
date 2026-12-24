//go:build testing

package inmemory_tile_storage_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestWorldInvasion(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ctx := t.Context()
	boards := embedded_board.New(mapdata.FS(), mapdata.Carries(), func(string) bool { return true }, slog.New(slog.DiscardHandler))
	require.NoError(t, boards.Load())
	g, err := boards.Ground("earth-2")
	require.NoError(t, err)
	const origin = uint32(79722)
	holder := cpsession.AccountID(uuid.New())
	rows := storage.NewMemoryPersistence(nil)
	require.NoError(t, rows.Save(ctx, clicks.WorldStage, []storage.Tile{{ID: origin, Owner: "fr", Holder: holder}}, nil, nil))
	now := time.Unix(1_800_000_000, 0)
	boot := func() *testWorld {
		now = now.Add(time.Minute)
		s := storage.New(clicks.OneGround{Ground: g}, clicks.NewPlayed(), clicks.NoCapitals(), storage.Config{}, rows, cpatomic.FakeTransactioner{}, &storage.RecordedPlacements{}, cptime.NewFixedClock(now), nil)
		require.NoError(t, s.Load(ctx, clicks.WorldStage))
		return together(t, s, g)
	}
	s := boot()
	// The long reference rate survives a deploy before the first launch.
	// Idle worlds do not generate a stream of empty checkpoints.
	for range int(time.Minute / world.Period) {
		s.PulseVoid()
	}
	require.NoError(t, s.Flush(ctx))
	data, err := rows.LoadOccupation(ctx, clicks.World)
	require.NoError(t, err)
	require.Empty(t, data)
	for range int(time.Minute / world.Period) {
		s.PaidWorldClick(0)
		s.PulseVoid()
	}
	require.NoError(t, s.Flush(ctx))
	data, err = rows.LoadOccupation(ctx, clicks.World)
	require.NoError(t, err)
	payload, journal, _ := storage.SavedOccupation(t, data)
	checkpoint := world.Restored(t, g, payload, journal)
	require.Nil(t, checkpoint.Live)
	require.Less(t, checkpoint.History.Average, world.OutbreakRules().Typical)
	s = boot()
	activity, err := s.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.InDelta(t, checkpoint.History.Power, activity.Power, 1e-9)
	settings := world.DefaultSettings()
	preview, err := s.WorldVoid(t.Context(), &world.Placement{Origin: origin})
	require.NoError(t, err)
	require.Equal(t, world.OpeningSize, preview.ProjectedArea)
	require.Equal(t, 1, preview.ProjectedHeld)
	require.Equal(t, 1, s.Held("fr"))
	require.False(t, s.Covered(origin))
	events, version, err := s.Subscribe(ctx)
	require.NoError(t, err)
	launch := world.Order{Revision: preview.Revision, Board: g.Name(), Action: "start", Origin: origin, Controls: &settings}
	running, err := s.ControlWorldVoid(ctx, launch)
	require.NoError(t, err)
	require.Equal(t, "eruption", running.Phase)
	_, err = s.ControlWorldVoid(ctx, launch)
	require.ErrorIs(t, err, world.ErrStale)
	event := <-events
	require.Equal(t, version.Seq+1, event.Version.Seq)
	require.Equal(t, 1, event.Occupation.Area)
	require.Equal(t, origin, event.Occupation.Cells[0].ID)
	snapshot := func() *clicks.OccupationChange {
		batch, readErr := s.StateBatchDense(1, g.Tiles())
		require.NoError(t, readErr)
		return batch.Occupation
	}
	require.Equal(t, event.Occupation.Opening, snapshot().Opening)
	outside, err := s.StateBatchDense(1, 100)
	require.NoError(t, err)
	require.Empty(t, outside.Occupation.Cells)
	require.True(t, outside.Occupation.RoutesChanged)
	inside, err := s.StateBatchDense(origin, origin)
	require.NoError(t, err)
	require.Len(t, inside.Occupation.Cells, 1)
	require.False(t, inside.Occupation.RoutesChanged)
	require.Equal(t, 0, s.Held("fr"))
	ver, held := s.Tally()
	require.Equal(t, event.Version, ver)
	require.Empty(t, held.Countries)
	require.Empty(t, held.Provinces)
	require.Empty(t, held.Landmasses)
	s.PublishTally()
	require.Equal(t, []clicks.FlagTiles{{Flag: "fr", Tiles: 0}}, (<-events).Tally.Countries)
	require.ErrorIs(t, s.Lock(clicks.LockID(uuid.New()), holder, g.Name(), []uint32{origin}), clicks.ErrLockedAgain)
	require.Empty(t, s.HoldingsOf(g.Borders().LandmassOf(origin)))
	province := g.Provinces().ProvinceOf(origin)
	holders, _, known := s.ProvinceHoldings(province)
	require.True(t, known)
	require.Empty(t, holders)
	require.Equal(t, cpsession.NoAccount, s.HoldsOf([]uint32{origin})[0].Holder)
	_, err = s.Shield(ctx, origin, "fr", 5, clicks.PlacementID(uuid.New()))
	require.ErrorIs(t, err, clicks.ErrLocked)
	_, err = clicks.NewClaiming(s, func() int { return 2 }, nil).Click(ctx, origin, "de")
	require.ErrorIs(t, err, clicks.ErrLocked)
	blast, err := s.Clear(ctx, clicks.Blast{Cleared: []uint32{origin}})
	require.NoError(t, err)
	require.Empty(t, blast.Cleared)
	move, err := s.MoveHeld(holder, "de", time.Time{})
	require.NoError(t, err)
	require.Empty(t, move)
	require.False(t, s.StrikeOccupation(clicks.OccupationTarget{Tile: origin, Opening: event.Occupation.Opening}, holder, func() bool { t.Fatal("charged a protected target"); return true }))
	s.OccupationFrozen = func() clicks.Freeze { return true }
	s.PulseVoid()
	require.Equal(t, 1, snapshot().Area)
	s.OccupationFrozen = nil
	for range 4 {
		s.PulseVoid()
	}
	saved := snapshot()
	require.Equal(t, 6, int(world.Outbreak(t, saved.Appearance).GetRemainingBeats()))
	require.NoError(t, s.Flush(ctx))
	old := s
	s = boot()
	require.NotEqual(t, saved.Opening, snapshot().Opening)
	require.Equal(t, saved.Area, snapshot().Area)
	require.Equal(t, 0, s.Held("fr"))
	for range 6 {
		old.PulseVoid()
		s.PulseVoid()
	}
	view := snapshot()
	require.Equal(t, world.OpeningSize, view.Area)
	require.Equal(t, 12, view.Anchors)
	require.Equal(t, world.CounterBeats, int(world.Outbreak(t, view.Appearance).GetCounterattackBeats()))
	require.Equal(t, preview.Regulatory.Spore, world.Outbreak(t, view.Appearance).GetSpore())
	before, _ := old.StateBatchDense(1, g.Tiles())
	require.ElementsMatch(t, before.Occupation.Cells, view.Cells)
	var target clicks.OccupationTarget
	for _, c := range view.Cells {
		if c.Open && c.HP == 3 {
			target = clicks.OccupationTarget{Opening: view.Opening, Tile: c.ID, Born: c.Born}
			break
		}
	}
	require.NotZero(t, target.Tile)
	var credited clicks.OccupationStrikes
	s.RecordOccupationStrikes = func(_ context.Context, strikes clicks.OccupationStrikes) error {
		credited = strikes
		return nil
	}
	stale := target
	stale.Opening = event.Occupation.Opening
	require.False(t, s.StrikeOccupation(stale, holder, func() bool { t.Fatal("charged an old epoch"); return true }))
	stale = target
	stale.Born++
	require.False(t, s.StrikeOccupation(stale, holder, func() bool { t.Fatal("charged a regrowth"); return true }))
	require.False(t, s.StrikeOccupation(target, holder, func() bool { return false }))
	var wg sync.WaitGroup
	var paid atomic.Int64
	for range 25 {
		wg.Go(func() { s.StrikeOccupation(target, holder, func() bool { paid.Add(1); return true }) })
	}
	wg.Wait()
	require.EqualValues(t, 3, paid.Load())
	require.False(t, s.Covered(target.Tile))
	active, err := s.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.EqualValues(t, 3, active.Strikes)
	require.EqualValues(t, 1, active.Liberated)
	rows.FailWith(errors.New("failed checkpoint"))
	require.Error(t, s.Flush(ctx))
	require.Empty(t, credited.Hits)
	rows.FailWith(nil)
	paused, err := s.ControlWorldVoid(ctx, world.Order{Action: "pause", Revision: active.Revision, Board: active.Board})
	require.NoError(t, err)
	require.Equal(t, map[cpsession.AccountID]int64{holder: 3}, credited.Hits)
	require.True(t, paused.Regulatory.Paused)
	require.False(t, slices.ContainsFunc(snapshot().Cells, func(c clicks.OccupiedTile) bool { return c.Open }))
	s = boot()
	heldPause, err := s.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.True(t, heldPause.Regulatory.Paused)
	require.EqualValues(t, 1, heldPause.Liberated)
	final, err := s.ControlWorldVoid(ctx, world.Order{Action: "stop", Revision: heldPause.Revision, Board: g.Name()})
	require.NoError(t, err)
	require.Equal(t, "stopped", final.Phase)
	require.Equal(t, 1, s.Held("fr"))
	require.Equal(t, holder, s.HoldsOf([]uint32{origin})[0].Holder)
	holders, _, known = s.ProvinceHoldings(province)
	require.True(t, known)
	require.Equal(t, []clicks.Holding{{Flag: "fr", Account: holder, Tiles: 1}}, holders)
	_, held = s.Tally()
	require.Equal(t, []clicks.FlagTiles{{Flag: "fr", Tiles: 1}}, held.Countries)
	s = boot()
	require.Nil(t, snapshot())
	active, _ = s.WorldVoid(t.Context(), nil)
	launch.Revision = active.Revision
	_, err = s.ControlWorldVoid(ctx, launch)
	require.NoError(t, err)
	s.PulseVoid()
	rows.FailWith(errors.New("failed flush"))
	require.Error(t, s.Flush(ctx))
	rows.FailWith(nil)
	require.NoError(t, s.Flush(ctx))
	s = boot()
	require.Equal(t, 7, snapshot().Area)
	beforeArena := snapshot()
	status, err := s.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	entered, err := s.Blank(ctx, battle.On(clicks.TestBoard), noStart, nil, opens(true))
	require.NoError(t, err)
	require.True(t, entered)
	for range 12 {
		s.PulseVoid()
	}
	require.Nil(t, snapshot())
	arena, err := s.WorldVoid(t.Context(), nil)
	require.NoError(t, err)
	require.Equal(t, "arena", arena.Phase)
	stop := world.Order{Action: "stop", Revision: status.Revision, Board: status.Board}
	_, err = s.ControlWorldVoid(ctx, stop)
	require.ErrorIs(t, err, world.ErrBoard)
	back, err := s.PutBack(ctx, battle, clicks.WorldStage, keeps(true))
	require.NoError(t, err)
	require.True(t, back)
	afterArena := snapshot()
	require.NotEqual(t, beforeArena.Opening, afterArena.Opening)
	require.Equal(t, beforeArena.Appearance, afterArena.Appearance)
	require.ElementsMatch(t, beforeArena.Cells, afterArena.Cells)
	_, err = s.ControlWorldVoid(ctx, stop)
	require.ErrorIs(t, err, world.ErrStale)
	wiped, err := s.Wipe(ctx, func(context.Context) (bool, error) { return true, nil })
	require.NoError(t, err)
	require.True(t, wiped)
	require.Nil(t, snapshot())
	s = boot()
	require.Nil(t, snapshot())
	require.Zero(t, s.Held("fr"))
}
