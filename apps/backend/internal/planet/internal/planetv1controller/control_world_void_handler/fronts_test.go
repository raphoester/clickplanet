//go:build testing

package control_world_void_handler_test

import (
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	mapdata "github.com/raphoester/clickplanet.lol-backend/generated/map"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	storage "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/inmemory_tile_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/control_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_world_void_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/planetmessage"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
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
	clock := time.Unix(1_800_000_000, 0)
	boot := func() *storage.Storage {
		clock = clock.Add(time.Minute)
		s := storage.New(clicks.OneGround{Ground: g}, clicks.NewPlayed(), clicks.NoCapitals(), storage.Config{}, rows,
			cpatomic.FakeTransactioner{}, &storage.RecordedPlacements{}, cptime.NewFixedClock(clock), nil)
		require.NoError(t, s.Load(ctx, clicks.WorldStage))
		return s
	}
	s := boot()
	read := func(req *planetv1.GetWorldVoidRequest) *planetv1.WorldVoidStatus {
		t.Helper()
		result, err := get_world_void_handler.New(s).GetWorldVoid(ctx, connect.NewRequest(req))
		require.NoError(t, err)
		return result.Msg.Event
	}
	preview := read(&planetv1.GetWorldVoidRequest{Preview: true, Fronts: 5})
	require.Len(t, preview.ExtraSites, 3)
	require.EqualValues(t, 2000, preview.ProjectedArea)
	x := preview.ExtraSites
	req := &planetv1.GetWorldVoidRequest{
		Preview: true, Fronts: 5, Origin: preview.Origin, Spore: preview.Spore,
		ExtraSites: []*planetv1.VoidSite{{Tile: x[0].Tile}, {Coordinates: x[1].Coordinates}, {Tile: x[2].Tile}},
	}
	chosen := read(req)
	require.Equal(t, preview.ExtraSites, chosen.ExtraSites)
	require.Equal(t, preview.Revision, chosen.Revision)
	req.ExtraSites[1] = &planetv1.VoidSite{Coordinates: &planetv1.VoidCoordinates{Longitude: x[1].Coordinates.Longitude}}
	_, err = get_world_void_handler.New(s).GetWorldVoid(ctx, connect.NewRequest(req))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	order := &planetv1.ControlWorldVoidRequest{
		Board: chosen.Board, Revision: chosen.Revision, Action: "start", Controls: &planetv1.VoidControls{Strength: 100, Automatic: true},
		Fronts: 5, Origin: chosen.Origin, Spore: chosen.Spore, ExtraTiles: []uint32{x[0].Tile, x[1].Tile},
	}
	control := control_world_void_handler.New(s)
	_, err = control.ControlWorldVoid(ctx, connect.NewRequest(order))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	require.Equal(t, "idle", read(&planetv1.GetWorldVoidRequest{}).Phase)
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
	for beat := 1; beat < organism.OpeningBeats; beat++ {
		s.PulseVoid()
	}
	combat := read(&planetv1.GetWorldVoidRequest{})
	require.EqualValues(t, 2000, combat.Area)
	require.EqualValues(t, 30, combat.Hearts)
	require.Equal(t, chosen.ExtraSites, combat.ExtraSites)
	batch, err := s.StateBatchDense(1, g.Tiles())
	require.NoError(t, err)
	msg := planetmessage.WorldVoid(batch.Void, batch.Version)
	require.Equal(t, order.ExtraTiles, msg.ExtraSpores)
	require.Len(t, msg.Cells, 2000)
	stop := &planetv1.ControlWorldVoidRequest{Action: "stop", Revision: combat.Revision, Board: combat.Board}
	end, err := control_world_void_handler.New(s).ControlWorldVoid(ctx, connect.NewRequest(stop))
	require.NoError(t, err)
	require.Empty(t, end.Msg.Event.ExtraSites)
	require.Zero(t, end.Msg.Event.Area)
}
