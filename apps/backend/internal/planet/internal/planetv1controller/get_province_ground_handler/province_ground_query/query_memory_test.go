package province_ground_query_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_province_ground_handler/province_ground_query"
)

type shipped struct{}

func (shipped) Ground(name clicks.BoardName) (*clicks.Ground, error) {
	ground, err := embedded_board.Shipped(name)
	if err != nil {
		return nil, fmt.Errorf("failed to load board %s: %w", name, err)
	}
	return ground, nil
}

const ohio = 173

func TestOhioIsItsTilesAndARimOnTheNorthernHalf(t *testing.T) {
	answer, err := province_ground_query.NewMemoryQuery(shipped{}).Ground("earth-2", ohio)
	require.NoError(t, err)

	inside, rim := 0, 0
	for _, tile := range answer.GetTiles() {
		point := tile.GetPoint()
		assert.InDelta(t, 1, math.Sqrt(point.GetX()*point.GetX()+point.GetY()*point.GetY()+point.GetZ()*point.GetZ()), 1e-6)
		latitude := math.Asin(point.GetY()) * 180 / math.Pi
		assert.InDelta(t, 40, latitude, 3)
		if tile.GetInside() {
			inside++
		} else {
			rim++
		}
	}
	assert.Greater(t, inside, 100)
	assert.Positive(t, rim)
	assert.Positive(t, answer.GetSpacing())
}

func TestAProvinceTheBoardHasNotIsRefused(t *testing.T) {
	_, err := province_ground_query.NewMemoryQuery(shipped{}).Ground("earth-2", 60000)

	assert.ErrorIs(t, err, province_ground_query.ErrNoProvince)
}

func TestABoardTheAppDoesNotCarryIsRefused(t *testing.T) {
	_, err := province_ground_query.NewMemoryQuery(shipped{}).Ground("mars-9", ohio)

	assert.ErrorIs(t, err, province_ground_query.ErrNoBoard)
}
