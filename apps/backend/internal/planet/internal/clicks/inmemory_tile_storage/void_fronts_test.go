//go:build testing

package inmemory_tile_storage_test

import (
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	world "github.com/raphoester/clickplanet.lol-backend/internal/void/testkit"
)

func TestFiveFrontWorldControls(t *testing.T) {
	if testing.Short() {
		t.Skip("full board")
	}
	ctx := t.Context()
	boards := embedded_board.New(mapdata.FS(), mapdata.Carries(), func(string) bool { return true }, slog.New(slog.DiscardHandler))
	require.NoError(t, boards.Load())
	g, err := boards.Ground("earth-2")
	require.NoError(t, err)
	rows := storage.NewMemoryPersistence(nil)
	// On the live board, the entire search radius at this Kansas pin
	// had shields. They stay on each underlying claim throughout.
	pin := clicks.Pin{Latitude: 37.4332, Longitude: -101.8901}
	ids := g.Geography().Within(pin.Point(), 400.0/6371)
	held := make([]storage.Tile, len(ids))
	for i, id := range ids {
		held[i] = storage.Tile{ID: id, Owner: "us", Shields: 3}
	}
	require.NoError(t, rows.Save(ctx, clicks.WorldStage, held, nil, nil))
	clock := time.Unix(1_800_000_000, 0)
	boot := func() *testWorld {
		clock = clock.Add(time.Minute)
		s := storage.New(clicks.OneGround{Ground: g}, clicks.NewPlayed(), clicks.NoCapitals(), storage.Config{}, rows,
			cpatomic.FakeTransactioner{}, &storage.RecordedPlacements{}, cptime.NewFixedClock(clock), nil)
		require.NoError(t, s.Load(ctx, clicks.WorldStage))
		return together(t, s, g)
	}
	s := boot()
	read := func(req *voidv1.GetWorldVoidRequest) *voidv1.WorldVoidStatus {
		t.Helper()
		result, err := s.Reader().GetWorldVoid(ctx, connect.NewRequest(req))
		require.NoError(t, err)
		return result.Msg.Event
	}
	preview := read(&voidv1.GetWorldVoidRequest{
		Preview: true, Fronts: 5, OriginCoordinates: &voidv1.VoidCoordinates{Latitude: &pin.Latitude, Longitude: &pin.Longitude},
	})
	require.EqualValues(t, 400, preview.ProjectedShielded)
	require.EqualValues(t, 400, preview.ProjectedHeld)
	require.Equal(t, 3, s.Shields(preview.Origin))
	require.Len(t, preview.ExtraSites, 3)
	require.EqualValues(t, 2000, preview.ProjectedArea)
	x := preview.ExtraSites
	req := &voidv1.GetWorldVoidRequest{
		Preview: true, Fronts: 5, Origin: preview.Origin, Spore: preview.Spore,
		ExtraSites: []*voidv1.VoidSite{{Tile: x[0].Tile}, {Coordinates: x[1].Coordinates}, {Tile: x[2].Tile}},
	}
	chosen := read(req)
	require.Equal(t, preview.ProjectedShielded, chosen.ProjectedShielded)
	require.Equal(t, preview.ExtraSites, chosen.ExtraSites)
	require.Equal(t, preview.Revision, chosen.Revision)
	req.ExtraSites[1] = &voidv1.VoidSite{Coordinates: &voidv1.VoidCoordinates{Longitude: x[1].Coordinates.Longitude}}
	_, err = s.Reader().GetWorldVoid(ctx, connect.NewRequest(req))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	order := &voidv1.ControlWorldVoidRequest{
		Board: chosen.Board, Revision: chosen.Revision, Action: "start", Controls: &voidv1.VoidControls{Strength: 100, Automatic: true},
		Fronts: 5, Origin: chosen.Origin, Spore: chosen.Spore, ExtraTiles: []uint32{x[0].Tile, x[1].Tile},
	}
	control := s.Controller()
	// A tab opened before recalibration can fetch a fresh revision while
	// still displaying the old units. Reject its order before any mutation.
	require.EqualValues(t, 300, chosen.Controls.MaxStrength)
	_, err = control.ControlWorldVoid(ctx, connect.NewRequest(order))
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	order.Controls.MaxStrength = chosen.Controls.MaxStrength
	_, err = control.ControlWorldVoid(ctx, connect.NewRequest(order))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	require.Equal(t, "idle", read(&voidv1.GetWorldVoidRequest{}).Phase)
	order.ExtraTiles = append(order.ExtraTiles, x[2].Tile)
	run, err := control.ControlWorldVoid(ctx, connect.NewRequest(order))
	require.NoError(t, err)
	require.EqualValues(t, 5, run.Msg.Event.Fronts)
	require.Equal(t, chosen.ExtraSites, run.Msg.Event.ExtraSites)
	_, err = control.ControlWorldVoid(ctx, connect.NewRequest(order))
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	s.PulseVoid()
	require.NoError(t, s.Flush(ctx))
	s = boot()
	for beat := 1; beat < world.OpeningBeats; beat++ {
		s.PulseVoid()
	}
	combat := read(&voidv1.GetWorldVoidRequest{})
	require.EqualValues(t, 2000, combat.Area)
	require.EqualValues(t, 30, combat.Hearts)
	require.Equal(t, len(ids)-400, s.Held("us"))
	require.Equal(t, 3, s.Shields(chosen.Origin))
	require.Equal(t, chosen.ExtraSites, combat.ExtraSites)
	batch, err := s.StateBatchDense(1, g.Tiles())
	require.NoError(t, err)
	msg := planetmessage.Occupation(batch.Occupation, batch.Version)
	require.Equal(t, order.ExtraTiles, world.Outbreak(t, string(msg.Appearance)).GetExtraSpores())
	require.Len(t, msg.Cells, 2000)
	tune := &voidv1.ControlWorldVoidRequest{
		Action: "tune", Revision: combat.Revision, Board: combat.Board,
		Controls: &voidv1.VoidControls{Strength: 200, Automatic: true},
	}
	control = s.Controller()
	_, err = control.ControlWorldVoid(ctx, connect.NewRequest(tune))
	require.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
	tune.Controls.MaxStrength = combat.Controls.MaxStrength
	tune.Controls.Strength = 301
	_, err = control.ControlWorldVoid(ctx, connect.NewRequest(tune))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	tune.Controls.Strength = 300
	top, err := control.ControlWorldVoid(ctx, connect.NewRequest(tune))
	require.NoError(t, err)
	require.EqualValues(t, 300, top.Msg.Event.Effective)
	s = boot()
	restarted := read(&voidv1.GetWorldVoidRequest{})
	require.EqualValues(t, 300, restarted.Controls.Strength)
	require.Equal(t, combat.Area, restarted.Area)
	require.Equal(t, combat.Hearts, restarted.Hearts)
	stop := &voidv1.ControlWorldVoidRequest{Action: "stop", Revision: restarted.Revision, Board: restarted.Board}
	end, err := s.Controller().ControlWorldVoid(ctx, connect.NewRequest(stop))
	require.NoError(t, err)
	require.Empty(t, end.Msg.Event.ExtraSites)
	require.Zero(t, end.Msg.Event.Area)
	s = boot()
	require.Equal(t, len(ids), s.Held("us"))
	for _, id := range ids {
		require.Equal(t, 3, s.Shields(id))
	}
}
