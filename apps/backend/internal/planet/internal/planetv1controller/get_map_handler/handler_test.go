package get_map_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/get_map_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_map_handler"
)

type stubUseCase struct {
	batch clicks.DenseBatch
	err   error
	seen  []get_map_usecase.In
}

func (s *stubUseCase) Execute(_ context.Context, in get_map_usecase.In) (clicks.DenseBatch, error) {
	s.seen = append(s.seen, in)
	return s.batch, s.err
}

func getMap(
	t *testing.T,
	useCase *stubUseCase,
	req *planetv1.GetMapRequest,
) (*connect.Response[planetv1.GetMapResponse], error) {
	t.Helper()
	return get_map_handler.New(useCase, eras.CarryingEarth1).GetMap(t.Context(), connect.NewRequest(req))
}

func TestGetMapMapsTheRequest(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := getMap(t, useCase, &planetv1.GetMapRequest{StartTileId: 7, EndTileId: 9})

	require.NoError(t, err)
	require.Equal(t, []get_map_usecase.In{{Start: 7, End: 9}}, useCase.seen)
}

func TestGetMapMapsTheBatch(t *testing.T) {
	useCase := &stubUseCase{batch: clicks.DenseBatch{
		Start: 7,
		Codes: []string{"", "fr"},
		Tiles: []byte{0x01, 0x00, 0x00, 0x00},

		Shields: []byte{4, 0},
	}}

	res, err := getMap(t, useCase, &planetv1.GetMapRequest{})

	require.NoError(t, err)
	assert.Equal(t, uint32(7), res.Msg.GetStartTileId())
	assert.Equal(t, []string{"", "fr"}, res.Msg.GetCodes())
	assert.Equal(t, []byte{0x01, 0x00, 0x00, 0x00}, res.Msg.GetTiles())
	require.Len(t, res.Msg.GetShields(), 1)
	assert.Empty(t, res.Msg.GetDenseShields())
	assert.Equal(t, uint32(7), res.Msg.GetShields()[0].GetTileId())
	assert.Equal(t, uint32(4), res.Msg.GetShields()[0].GetShields())
}

func TestGetMapDenseShields(t *testing.T) {
	useCase := &stubUseCase{batch: clicks.DenseBatch{
		Start: 40, Codes: []string{"", "fr"}, Tiles: []byte{1, 0, 0, 0, 1, 0, 1, 0},
		Shields: []byte{1, 0, 0, 255}, Version: clicks.MapVersion{Epoch: 5, Seq: 6},
	}}
	req := &planetv1.GetMapRequest{StartTileId: 40, EndTileId: 43, AcceptDenseShields: true}
	res, err := getMap(t, useCase, req)
	require.NoError(t, err)
	assert.Equal(t, []byte{1, 0, 0, 255}, res.Msg.GetDenseShields())
	assert.Empty(t, res.Msg.GetShields())
	assert.Equal(t, useCase.batch.Tiles, res.Msg.GetTiles())
	assert.Equal(t, useCase.batch.Version.Seq, res.Msg.GetVersion().GetSeq())

	req.AcceptDenseShields = false
	old, err := getMap(t, useCase, req)
	require.NoError(t, err)
	assert.Empty(t, old.Msg.GetDenseShields())
	require.Len(t, old.Msg.GetShields(), 2)
	assert.Equal(t, uint32(43), old.Msg.GetShields()[1].GetTileId())
	assert.Equal(t, uint32(255), old.Msg.GetShields()[1].GetShields())

	useCase.batch.Shields = nil
	req.AcceptDenseShields = true
	empty, err := getMap(t, useCase, req)
	require.NoError(t, err)
	assert.Empty(t, empty.Msg.GetDenseShields())
	assert.Empty(t, empty.Msg.GetShields())
}

func TestGetMapNamesTheBoardItsTilesAreOn(t *testing.T) {
	useCase := &stubUseCase{batch: clicks.DenseBatch{Board: clicks.TestBoard}}

	res, err := getMap(t, useCase, &planetv1.GetMapRequest{})

	require.NoError(t, err)
	assert.Equal(t, "earth-1", res.Msg.GetBoard())
}

func TestGetMapKeepsTheListWhenAlmostNoTilesAreShielded(t *testing.T) {
	const size = 10_000
	batch := clicks.DenseBatch{Start: 50, Tiles: make([]byte, size*2), Shields: make([]byte, size)}
	useCase := &stubUseCase{batch: batch}
	req := &planetv1.GetMapRequest{StartTileId: batch.Start, EndTileId: batch.Start + size - 1, AcceptDenseShields: true}

	batch.Shields[size-1] = 9
	sparse, err := getMap(t, useCase, req)
	require.NoError(t, err)
	assert.Empty(t, sparse.Msg.GetDenseShields())
	require.Len(t, sparse.Msg.GetShields(), 1)
	assert.Equal(t, req.EndTileId, sparse.Msg.GetShields()[0].GetTileId())
	assert.Equal(t, uint32(9), sparse.Msg.GetShields()[0].GetShields())

	for i := range 19 {
		batch.Shields[i] = 1
	}
	dense, err := getMap(t, useCase, req)
	require.NoError(t, err)
	assert.Empty(t, dense.Msg.GetShields())
	assert.Equal(t, batch.Shields, dense.Msg.GetDenseShields())
}

func TestGetMapSaysTheFlagsKnockedOut(t *testing.T) {
	useCase := &stubUseCase{batch: clicks.DenseBatch{KnockedOut: []string{"de", "fr"}}}

	res, err := getMap(t, useCase, &planetv1.GetMapRequest{})

	require.NoError(t, err)
	assert.Equal(t, []string{"de", "fr"}, res.Msg.GetKnockedOut())
}

func TestGetMapSaysWhichVirusInfectsEachTile(t *testing.T) {
	useCase := &stubUseCase{batch: clicks.DenseBatch{Infected: []clicks.InfectedTile{{Tile: 4, Virus: "v-1"}, {Tile: 5, Virus: "v-1"}}}}

	res, err := getMap(t, useCase, &planetv1.GetMapRequest{})

	require.NoError(t, err)
	require.Len(t, res.Msg.GetInfected(), 2)
	assert.Equal(t, uint32(5), res.Msg.GetInfected()[1].GetTileId())
	assert.Equal(t, "v-1", res.Msg.GetInfected()[1].GetVirusId())
}

func TestGetMapMapsTheErrors(t *testing.T) {
	t.Run("a span the map cannot answer is the caller's fault", func(t *testing.T) {
		_, err := getMap(t, &stubUseCase{err: clicks.ErrInvalidTileRange}, &planetv1.GetMapRequest{})

		require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
		require.ErrorIs(t, err, clicks.ErrInvalidTileRange)
	})
}
