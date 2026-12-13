package stakes_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/stakes"
)

var (
	ana = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e21"))
	bob = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e22"))
	cat = stakes.AccountID(uuid.MustParse("01926c6e-7a4b-7c3d-8e9f-0a1b2c3d4e23"))
)

type points map[uint32]clicks.Vec3

func (p points) Position(id uint32) (clicks.Vec3, bool) {
	at, ok := p[id]
	return at, ok
}

func onTheEquator(last uint32) points {
	placed := points{}
	for tile := uint32(1); tile <= last; tile++ {
		placed[tile] = clicks.Pin{Longitude: float64(tile) * 10}.Point()
	}
	return placed
}

func TestTheLargestShareTakesTheTilesNearestItsEpicentreFirst(t *testing.T) {
	settlement, err := stakes.NewSettlement([]stakes.Receiver{
		{Account: bob, Share: 1, Epicentre: 1},
		{Account: ana, Share: 2, Epicentre: 10},
	})
	require.NoError(t, err)

	awards, err := settlement.Divide(onTheEquator(12), []uint32{2, 3, 5, 6, 8, 9})

	require.NoError(t, err)
	assert.Equal(t, []clicks.Award{
		{Account: ana, Tiles: []uint32{9, 8, 6, 5}},
		{Account: bob, Tiles: []uint32{2, 3}},
	}, awards)
}

func TestTheTilesLeftOverGoToTheLargestRemainders(t *testing.T) {
	settlement, err := stakes.NewSettlement([]stakes.Receiver{
		{Account: ana, Share: 1, Epicentre: 1},
		{Account: bob, Share: 1, Epicentre: 6},
		{Account: cat, Share: 1, Epicentre: 12},
	})
	require.NoError(t, err)

	awards, err := settlement.Divide(onTheEquator(12), []uint32{1, 2, 6, 11, 12})

	require.NoError(t, err)
	given := 0
	for _, award := range awards {
		given += len(award.Tiles)
	}
	assert.Equal(t, 5, given)
	assert.Equal(t, []clicks.Award{
		{Account: ana, Tiles: []uint32{1, 2}},
		{Account: bob, Tiles: []uint32{6, 11}},
		{Account: cat, Tiles: []uint32{12}},
	}, awards, "equal shares order by account; the first two take the two tiles left over")
}

func TestAReceiverWithNoShareTakesNothing(t *testing.T) {
	settlement, err := stakes.NewSettlement([]stakes.Receiver{
		{Account: ana, Share: 3, Epicentre: 1},
		{Account: bob, Share: 0, Epicentre: 2},
	})
	require.NoError(t, err)

	awards, err := settlement.Divide(onTheEquator(4), []uint32{2, 3})

	require.NoError(t, err)
	assert.Equal(t, []clicks.Award{{Account: ana, Tiles: []uint32{2, 3}}}, awards)
}

func TestASettlementNamesItsReceiversOnce(t *testing.T) {
	for name, receivers := range map[string][]stakes.Receiver{
		"none":         {},
		"twice":        {{Account: ana, Share: 1, Epicentre: 1}, {Account: ana, Share: 1, Epicentre: 2}},
		"no account":   {{Share: 1, Epicentre: 1}},
		"no epicentre": {{Account: ana, Share: 1}},
		"no share":     {{Account: ana, Epicentre: 1}},
	} {
		_, err := stakes.NewSettlement(receivers)
		require.ErrorIs(t, err, stakes.ErrInvalid, name)
	}
}
