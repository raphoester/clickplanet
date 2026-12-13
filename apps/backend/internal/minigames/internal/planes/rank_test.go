package planes_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

func TestLandRanksFirstThenKillsThenFewerDeaths(t *testing.T) {
	scores := []planes.Score{
		{Tiles: 100, Kills: 1, Deaths: 1},
		{Tiles: 200, Kills: 0, Deaths: 9},
		{Tiles: 100, Kills: 2, Deaths: 5},
		{Tiles: 100, Kills: 2, Deaths: 3},
	}

	assert.Equal(t, []int{1, 3, 2, 0}, planes.Rank(scores, 1))
}

func TestAForfeitRanksLastWhateverItHeld(t *testing.T) {
	scores := []planes.Score{{Tiles: 900, Forfeited: true}, {Tiles: 1}}

	assert.Equal(t, []int{1, 0}, planes.Rank(scores, 1))
}

func TestTheSeedBreaksAFullTieTheSameWayEachTime(t *testing.T) {
	scores := []planes.Score{{Tiles: 5}, {Tiles: 5}, {Tiles: 5}}
	seen := cpcolls.NewSet[[3]int]()
	for seed := range uint64(40) {
		first := planes.Rank(scores, seed)
		assert.Equal(t, first, planes.Rank(scores, seed))
		seen.Add([3]int(first))
	}

	assert.Greater(t, seen.Len(), 1)
}
