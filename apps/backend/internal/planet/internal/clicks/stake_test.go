package clicks_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type points map[uint32]clicks.Vec3

func (p points) Position(id uint32) (clicks.Vec3, bool) {
	at, ok := p[id]
	return at, ok
}

func onTheEquator(tiles ...uint32) points {
	placed := points{}
	for _, tile := range tiles {
		placed[tile] = clicks.Pin{Longitude: float64(tile) * 10}.Point()
	}
	return placed
}

func TestTheNearestTileComesFirstAndATieGoesToTheLowerID(t *testing.T) {
	placed := onTheEquator(1, 2, 3, 4)
	placed[9] = placed[2]

	nearest, err := clicks.NearestFirst(placed, 1, []uint32{4, 9, 3, 2})

	require.NoError(t, err)
	assert.Equal(t, []uint32{2, 9, 3, 4}, nearest)
}

func TestNoTileIsNearAnEpicentreOffTheBoard(t *testing.T) {
	_, err := clicks.NearestFirst(onTheEquator(1, 2), 9, []uint32{1, 2})

	require.ErrorIs(t, err, clicks.ErrTileOutOfRange)
}
