package get_replay_handler_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/usecases/replay_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_replay_handler"
)

var at = time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC)

type stubUseCase struct {
	in     replay_usecase.In
	out    replay_usecase.Out
	scenes []ledger.Scene
	err    error
}

func (s *stubUseCase) Execute(_ context.Context, in replay_usecase.In, emit func(ledger.Scene) error) (replay_usecase.Out, error) {
	s.in = in
	for _, scene := range s.scenes {
		if err := emit(scene); err != nil {
			return replay_usecase.Out{}, err
		}
	}
	return s.out, s.err
}

func TestTheWindowReachesTheUseCase(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := get_replay_handler.New(useCase).GetReplay(t.Context(), connect.NewRequest(&planetv1.GetReplayRequest{
		Since: timestamppb.New(at), Until: timestamppb.New(at.Add(time.Hour)),
	}))
	require.NoError(t, err)

	assert.Equal(t, replay_usecase.In{Since: at, Until: at.Add(time.Hour)}, useCase.in)
}

func TestAnUnsetUntilIsLeftForTheUseCaseToFill(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := get_replay_handler.New(useCase).GetReplay(t.Context(), connect.NewRequest(&planetv1.GetReplayRequest{
		Since: timestamppb.New(at),
	}))
	require.NoError(t, err)

	assert.True(t, useCase.in.Until.IsZero())
}

func TestAnInvalidWindowIsTheCallersMistake(t *testing.T) {
	useCase := &stubUseCase{err: fmt.Errorf("wrapped: %w", replay_usecase.ErrInvalidWindow)}

	_, err := get_replay_handler.New(useCase).GetReplay(t.Context(), connect.NewRequest(&planetv1.GetReplayRequest{}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestAWindowEndedBeforeAResetOrASwitchOfBoardCannotBeRewoundTo(t *testing.T) {
	for _, refused := range []error{replay_usecase.ErrBeforeReset, replay_usecase.ErrBeforeSwitch} {
		useCase := &stubUseCase{err: fmt.Errorf("wrapped: %w", refused)}

		_, err := get_replay_handler.New(useCase).GetReplay(t.Context(), connect.NewRequest(&planetv1.GetReplayRequest{}))

		assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err), "%v", refused)
	}
}

func TestEachSceneGoesOutAsTheLiveStreamSentIt(t *testing.T) {
	blast := clicks.Blast{
		Tile: 5, CountryID: "fr", Radius: 0.03, Cleared: []uint32{5, 6}, Struck: []uint32{7}, Left: []int{1}, StruckOwners: []string{"de"},
		Point: clicks.Vec3{X: 1},
	}
	useCase := &stubUseCase{
		out: replay_usecase.Out{
			Since: at, Until: at.Add(time.Hour),
			Opening: clicks.DenseBatch{
				Start: 1, Codes: []string{"", "de"}, Tiles: []byte{1, 0},
				Shields: []clicks.TileShields{{Tile: 1, Shields: 2}},
			},
		}, scenes: []ledger.Scene{
			{At: at, Change: &ledger.Change{
				TileUpdate: clicks.TileUpdate{Tile: 1, Value: "fr", Previous: "de", Clicked: true, Shields: 1}, Was: 2,
			}},
			{At: at.Add(time.Second), Blast: &blast},
			{At: at.Add(2 * time.Second), Spread: &ledger.Bonus{Tile: 1, Country: "fr", Tiles: []uint32{2, 3}}},
			{At: at.Add(3 * time.Second), Enclosure: &ledger.Enclosure{Tile: 9, Country: "fr", Impacts: []clicks.Impact{
				{Tile: 4, Owner: "de", Outcome: clicks.Taken},
				{Tile: 8, Owner: "it", Outcome: clicks.Shielded, Shields: 2},
			}}},
		},
	}

	res, err := get_replay_handler.New(useCase).GetReplay(t.Context(), connect.NewRequest(&planetv1.GetReplayRequest{
		Since: timestamppb.New(at),
	}))
	require.NoError(t, err)

	assert.Equal(t, at, res.Msg.GetSince().AsTime())
	assert.Equal(t, at.Add(time.Hour), res.Msg.GetUntil().AsTime())

	opening := res.Msg.GetOpening()
	assert.Equal(t, uint32(1), opening.GetStartTileId())
	assert.Equal(t, []string{"", "de"}, opening.GetCodes())
	assert.Equal(t, []byte{1, 0}, opening.GetTiles())
	require.Len(t, opening.GetShields(), 1)
	assert.Equal(t, uint32(2), opening.GetShields()[0].GetShields())

	events := res.Msg.GetEvents()
	require.Len(t, events, 4)
	assert.Equal(t, at, events[0].GetAt().AsTime())

	update := events[0].GetEvent().GetTileUpdate()
	assert.Equal(t, uint32(1), update.GetTileId())
	assert.Equal(t, "fr", update.GetCountryId())
	assert.Equal(t, "de", update.GetPreviousCountryId())
	assert.True(t, update.GetClicked())
	assert.Equal(t, uint32(1), update.GetShields())

	bomb := events[1].GetEvent().GetBombDropped()
	assert.Equal(t, uint32(5), bomb.GetTileId())
	assert.Equal(t, []uint32{5, 6}, bomb.GetClearedTileIds())
	require.Len(t, bomb.GetStruck(), 1)
	assert.Equal(t, uint32(7), bomb.GetStruck()[0].GetTileId())
	assert.Equal(t, uint32(1), bomb.GetStruck()[0].GetShields())
	assert.Nil(t, bomb.GetVersion(), "a replay is not the live map: no version")
	assert.InDelta(t, 1.0, bomb.GetPoint().GetX(), 1e-9)

	spread := events[2].GetEvent().GetTilesSpread()
	assert.Equal(t, uint32(1), spread.GetTileId())
	assert.Equal(t, []uint32{2, 3}, spread.GetSpreadTileIds())

	enclosure := events[3].GetEvent().GetTilesEnclosed()
	assert.Equal(t, uint32(9), enclosure.GetClosingTileId())
	assert.Equal(t, "fr", enclosure.GetCountryId())
	assert.Equal(t, []uint32{4, 8}, enclosure.GetFilledTileIds())
	require.Len(t, enclosure.GetStruck(), 1)
	assert.Equal(t, uint32(8), enclosure.GetStruck()[0].GetTileId())
	assert.Equal(t, uint32(2), enclosure.GetStruck()[0].GetShields())
	assert.Empty(t, enclosure.GetWallTileIds(), "the ledger keeps no wall")
	assert.Nil(t, enclosure.GetVersion(), "a replay is not the live map: no version")
}

func TestTheStretchesAnArenaPlayedAreAnswered(t *testing.T) {
	closedAt := at.Add(40 * time.Minute)
	useCase := &stubUseCase{out: replay_usecase.Out{Since: at, Until: at.Add(time.Hour), Asides: []arenas.Stretch{
		{ID: "battle", OpenedAt: at.Add(10 * time.Minute), ClosedAt: closedAt, Closed: true},
		{ID: "next", OpenedAt: at.Add(50 * time.Minute)},
	}}}

	res, err := get_replay_handler.New(useCase).GetReplay(t.Context(), connect.NewRequest(&planetv1.GetReplayRequest{
		Since: timestamppb.New(at),
	}))
	require.NoError(t, err)

	asides := res.Msg.GetAsides()
	require.Len(t, asides, 2)
	assert.Equal(t, at.Add(10*time.Minute), asides[0].GetOpenedAt().AsTime())
	assert.Equal(t, closedAt, asides[0].GetClosedAt().AsTime())
	assert.Nil(t, asides[1].GetClosedAt(), "an arena that still plays has no close")
}

func TestStreamKeepsOnlyABatchAndFinishesWithTheOpening(t *testing.T) {
	useCase := &stubUseCase{out: replay_usecase.Out{
		Since: at, Until: at.Add(time.Hour), Opening: clicks.DenseBatch{Start: 1, Codes: []string{"", "de"}, Tiles: []byte{1, 0}},
		Asides: []arenas.Stretch{{OpenedAt: at.Add(time.Minute)}},
	}}
	for i := range 8193 {
		useCase.scenes = append(useCase.scenes, ledger.Scene{At: at, Change: &ledger.Change{TileUpdate: clicks.TileUpdate{Tile: uint32(i + 1), Value: "fr", Previous: "de"}}})
	}
	handler := get_replay_handler.New(useCase)
	const path = "/planet.v1.AdminService/StreamReplay"
	server := httptest.NewServer(connect.NewServerStreamHandler(path, handler.StreamReplay))
	t.Cleanup(server.Close)
	client := connect.NewClient[planetv1.GetReplayRequest, planetv1.GetReplayResponse](server.Client(), server.URL+path)
	request := &planetv1.GetReplayRequest{Since: timestamppb.New(at), Until: timestamppb.New(at.Add(time.Hour))}
	stream, err := client.CallServerStream(t.Context(), connect.NewRequest(request))
	require.NoError(t, err)
	t.Cleanup(func() { _ = stream.Close() })
	var joined planetv1.GetReplayResponse
	var sizes []int
	for stream.Receive() {
		part := stream.Msg()
		sizes = append(sizes, len(part.GetEvents()))
		if len(sizes) < 3 {
			assert.Nil(t, part.GetOpening())
		}
		proto.Merge(&joined, part)
	}
	require.NoError(t, stream.Err())
	assert.Equal(t, []int{4096, 4096, 1}, sizes)
	single, err := handler.GetReplay(t.Context(), connect.NewRequest(request))
	require.NoError(t, err)
	assert.True(t, proto.Equal(single.Msg, &joined))
}
