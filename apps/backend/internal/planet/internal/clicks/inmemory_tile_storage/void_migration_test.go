//go:build testing

package inmemory_tile_storage_test

import (
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/apply_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/read_occupation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"
)

// Exercise the actual two-module protocol and both public views. Restart
// while the spore is visible. The same parent must still cover its claims
// after the new heart arrives.
func TestOccupationMigrationAcrossRestart(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ctx := t.Context()
	g, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	kansas := clicks.Pin{Latitude: 39, Longitude: -98}
	origin, _ := g.Geography().Nearest(kansas.Point())
	owners := make(map[uint32]string)
	for _, id := range g.Geography().Within(kansas.Point(), 600.0/6371) {
		owners[id] = "us"
	}
	rows := storage.NewMemoryPersistence(owners)
	s := together(t, loadFront(t, g, rows, 100), g)
	initial, err := s.WorldVoid(ctx, nil)
	require.NoError(t, err)
	settings := world.DefaultSettings()
	_, err = s.ControlWorldVoid(ctx, world.Order{Revision: initial.Revision, Board: initial.Board, Action: "start", Origin: origin, Fronts: 1, Controls: &settings})
	require.NoError(t, err)
	step := func() {
		t.Helper()
		for range 7 {
			s.PaidWorldClick(0)
		}
		s.PulseVoid()
	}
	read := func() *voidv1.WorldVoidStatus {
		t.Helper()
		res, e := s.Reader().GetWorldVoid(ctx, connect.NewRequest(&voidv1.GetWorldVoidRequest{}))
		require.NoError(t, e)
		return res.Msg.GetEvent()
	}
	tile := func(id uint32) *clicks.OccupationChange {
		t.Helper()
		batch, e := s.StateBatchDense(id, id)
		require.NoError(t, e)
		require.NotNil(t, batch.Occupation)
		return batch.Occupation
	}
	var trip *voidv1.Migration
	for beat := 1; beat <= 1000; beat++ {
		step()
		if beat%3 != 0 {
			continue
		}
		trip = world.Outbreak(t, tile(origin).Appearance).GetMigration()
		if trip != nil && trip.RemainingBeats <= trip.FlightBeats {
			break
		}
	}
	require.NotNil(t, trip)
	require.LessOrEqual(t, trip.RemainingBeats, trip.FlightBeats)
	status := read()
	require.Equal(t, origin, status.Origin)
	require.NotNil(t, status.Destination)
	require.Equal(t, trip, status.Migration)
	require.Len(t, status.HeartsByLevel, 5)
	var total uint32
	for _, count := range status.HeartsByLevel {
		total += count
	}
	require.Equal(t, status.Hearts, total)
	require.Positive(t, status.HeartsByLevel[4])
	require.False(t, tile(trip.FromTile).Protected)
	require.Empty(t, tile(trip.ToTile).Cells)
	from := tile(trip.FromTile)
	window := world.Outbreak(t, from.Appearance).GetSeedWindow()
	// A level-five parent needs its own protected body. It does not have
	// to grow enough territory for another local birth to use its unlock.
	require.Equal(t, uint32(37), window.GetMinimumTiles())
	require.Equal(t, trip.FromTile, window.GetChargingTile())
	require.Zero(t, window.GetWaitBeats())
	require.False(t, window.GetSuspended())
	require.Len(t, from.Cells, 1)
	donor := from.Cells[0]
	require.True(t, donor.Anchor)
	require.Equal(t, uint32(5), world.Tissue(t, donor.Appearance).GetLevel())
	require.Zero(t, world.Tissue(t, donor.Appearance).GetNextLevelBeats())
	require.NoError(t, s.Flush(ctx))
	inFlight, err := rows.LoadOccupation(ctx, clicks.World)
	require.NoError(t, err)
	s = together(t, loadFront(t, g, rows, 200), g)
	restored := read()
	require.Equal(t, trip, restored.Migration)
	require.Equal(t, window, world.Outbreak(t, tile(trip.FromTile).Appearance).GetSeedWindow())
	require.Equal(t, status.Colonies, restored.Colonies)
	require.Equal(t, status.HeartsByLevel, restored.HeartsByLevel)
	for range trip.RemainingBeats {
		step()
	}
	after := read()
	require.Nil(t, after.Migration)
	require.Len(t, after.Colonies, 2)
	require.Equal(t, "settling", after.Colonies[1].Phase)
	require.Equal(t, origin, after.Origin)
	require.Equal(t, uint32(1), after.Fronts)
	parent := tile(trip.FromTile)
	require.Len(t, parent.Cells, 1)
	require.Equal(t, donor.Born, parent.Cells[0].Born)
	require.True(t, parent.Cells[0].Anchor)
	require.Equal(t, uint32(5), world.Tissue(t, parent.Cells[0].Appearance).GetLevel())
	require.Equal(t, 144, donor.HP)
	landed := tile(trip.ToTile)
	rest := world.Outbreak(t, landed.Appearance).GetSeedWindow()
	require.Equal(t, uint32(60), rest.GetWaitBeats())
	require.Zero(t, rest.GetChargingTile())
	require.Len(t, landed.Cells, 1)
	require.True(t, landed.Cells[0].Anchor)
	require.False(t, landed.Protected)
	require.Equal(t, 108, landed.Cells[0].HP)
	child := world.Tissue(t, landed.Cells[0].Appearance)
	require.Equal(t, uint32(1), child.GetLevel())
	require.Equal(t, uint32(75), child.GetNextLevelTiles())
	require.Equal(t, uint32(27), child.GetNextLevelBeats())
	require.False(t, child.GetLevelHeld())
	require.Zero(t, child.GetLevelProgress())
	require.Greater(t, landed.Cells[0].Born, donor.Born)
	require.Equal(t, []uint32{origin, trip.ToTile}, world.Outbreak(t, landed.Appearance).GetColonies())
	view, err := s.StateBatchDense(1, g.Tiles())
	require.NoError(t, err)
	held, newGround := len(owners), 0
	for _, c := range view.Occupation.Cells {
		if owners[c.ID] != "" {
			held--
		} else {
			newGround++
		}
	}
	require.Equal(t, 37, newGround)
	require.Equal(t, held, s.Held("us"))
	require.EqualValues(t, 0, after.Liberated)

	t.Run("a shield placed between simulation and commit wins", func(t *testing.T) {
		ctx := t.Context()
		copyRows := storage.NewMemoryPersistence(owners)
		require.NoError(t, copyRows.SaveOccupation(ctx, clicks.WorldStage, inFlight))
		store := loadFront(t, g, copyRows, 300)
		port := &interceptedPort{occupationPort: occupationPort{read_occupation_handler.New(store), apply_occupation_handler.New(store)}}
		pilot := world.New(t, g, port)
		raised := false
		port.before = func(p *planetv1.ApplyOccupationRequest) {
			if raised || !slices.ContainsFunc(p.GetPatch().GetCells(), func(c *planetv1.OccupiedTile) bool { return c.TileId == trip.ToTile }) {
				return
			}
			raised = true
			require.NoError(t, store.Set(ctx, trip.ToTile, "fr"))
			_, e := store.Shield(ctx, trip.ToTile, "fr", 1, clicks.PlacementID(uuid.New()))
			require.NoError(t, e)
		}
		for range trip.RemainingBeats {
			for range 7 {
				store.PaidWorldClick(0)
			}
			pilot.PulseVoid()
		}
		require.True(t, raised)
		st, e := pilot.WorldVoid(ctx, nil)
		require.NoError(t, e)
		require.Zero(t, st.Migration.From)
		require.Len(t, st.Colonies, 1)
		require.True(t, store.Covered(trip.FromTile))
		require.False(t, store.Covered(trip.ToTile))
		require.Equal(t, 1, store.Shields(trip.ToTile))
	})
}

// The first build with levels upgraded its private save before every
// corresponding public heart had changed. An untouched, full heart must
// get its tooltip too, even if the operator left the invasion paused.
func TestOccupationRepublishesRestoredHeartLevelsOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ctx := t.Context()
	g, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	_, data := world.Seed(t, g, outbreak)
	rows := storage.NewMemoryPersistence(nil)
	require.NoError(t, rows.SaveOccupation(ctx, clicks.WorldStage, data))
	attach := func(epoch int64) (*storage.Storage, *interceptedPort, *world.Pilot) {
		s := loadFront(t, g, rows, epoch)
		port := &interceptedPort{occupationPort: occupationPort{read_occupation_handler.New(s), apply_occupation_handler.New(s)}}
		return s, port, world.New(t, g, port)
	}
	s, port, pilot := attach(100)
	// Keep the correct private checkpoint, but write the earlier public format.
	port.before = func(p *planetv1.ApplyOccupationRequest) {
		for _, c := range p.GetPatch().GetCells() {
			a := &voidv1.Tissue{}
			require.NoError(t, proto.Unmarshal(c.Appearance, a))
			a.Level, a.LevelProgress, a.NextLevelTiles = 0, 0, 0
			a.NextLevelBeats, a.LevelHeld = 0, false
			raw, marshalErr := proto.Marshal(a)
			require.NoError(t, marshalErr)
			c.Appearance = raw
		}
	}
	status, err := pilot.WorldVoid(ctx, nil)
	require.NoError(t, err)
	require.Positive(t, status.Hearts)
	_, err = pilot.ControlWorldVoid(ctx, world.Order{Action: "pause", Revision: status.Revision, Board: status.Board})
	require.NoError(t, err)
	require.NoError(t, s.Flush(ctx))

	s, port, pilot = attach(200)
	read := func() *clicks.OccupationChange {
		b, e := s.StateBatchDense(1, g.Tiles())
		require.NoError(t, e)
		require.NotNil(t, b.Occupation)
		require.True(t, b.Occupation.Paused)
		return b.Occupation
	}
	before := read()
	energy := make(map[uint32]int, before.Anchors)
	for _, c := range before.Cells {
		if c.Anchor {
			energy[c.ID] = c.HP
			require.Zero(t, world.Tissue(t, c.Appearance).GetLevel())
		}
	}
	attempts := 0
	port.before = func(p *planetv1.ApplyOccupationRequest) {
		attempts++
		// Simulate a stale first proposal. Its retry must carry the same
		// repair, and no subsequent pulse should repeat it.
		if attempts == 1 {
			p.Base = uuid.NewString()
		}
		require.Empty(t, p.Approaches)
		require.Empty(t, p.Patch.Freed)
		require.Len(t, p.Patch.Cells, status.Hearts)
		require.True(t, p.Persist)
	}
	_, err = pilot.WorldVoid(ctx, nil)
	require.NoError(t, err)
	pilot.PulseVoid()
	pilot.PulseVoid()
	require.Equal(t, 2, attempts)
	after := read()
	require.Equal(t, before.Area, after.Area)
	require.Equal(t, before.Anchors, after.Anchors)
	for _, c := range after.Cells {
		tissue := world.Tissue(t, c.Appearance)
		if c.Anchor {
			require.Equal(t, energy[c.ID], c.HP)
			require.Positive(t, tissue.GetLevel())
			require.Positive(t, tissue.GetNextLevelTiles())
			require.Positive(t, tissue.GetNextLevelBeats())
			require.True(t, tissue.GetLevelHeld())
		} else {
			require.Zero(t, tissue.GetLevel())
			require.Zero(t, tissue.GetNextLevelBeats())
		}
	}
}
