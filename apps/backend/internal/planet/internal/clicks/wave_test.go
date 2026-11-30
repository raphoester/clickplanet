package clicks_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type coastLand map[uint32][]uint32

func (l coastLand) Neighbours(id uint32) []uint32 { return l[id] }

func (l coastLand) join(a, b uint32) coastLand {
	l[a], l[b] = append(l[a], b), append(l[b], a)
	return l
}

func (l coastLand) line(from, to uint32) coastLand {
	for tile := from; tile < to; tile++ {
		l.join(tile, tile+1)
	}
	return l
}

type shields map[uint32]int

func (s shields) on(tile uint32) int { return s[tile] }

func wave(coast ...clicks.Landfall) clicks.Wave {
	return clicks.Wave{Reach: 1, Rings: 16, Depth: 4, Cap: 1000, Coast: coast}
}

func flooded(hits []clicks.WaveHit) []uint32 {
	var tiles []uint32
	for _, hit := range hits {
		if hit.Struck == 0 {
			tiles = append(tiles, hit.Tile)
		}
	}
	return tiles
}

func struck(hits []clicks.WaveHit) map[uint32]int {
	strikes := map[uint32]int{}
	for _, hit := range hits {
		if hit.Struck > 0 {
			strikes[hit.Tile] = hit.Struck
		}
	}
	return strikes
}

func TestTheWaterGoesAsFarInlandAsItsPowerOneLessEachQuarterOfTheReach(t *testing.T) {
	land := coastLand{}.line(10, 19).line(20, 29).line(30, 39).line(40, 49).line(50, 59)

	hits := wave(
		clicks.Landfall{Tile: 10, Arc: 0.1}, clicks.Landfall{Tile: 20, Arc: 0.3}, clicks.Landfall{Tile: 30, Arc: 0.6},
		clicks.Landfall{Tile: 40, Arc: 0.9}, clicks.Landfall{Tile: 50, Arc: 1},
	).Flood(land, shields{}.on)

	assert.ElementsMatch(t, []uint32{10, 11, 12, 13, 20, 21, 22, 30, 31, 40}, flooded(hits), "4, 3, 2 and 1, none at the reach")
}

func TestTheWaterReachesEachTileItsArcOverTheSeaThenAStepInland(t *testing.T) {
	arc := 0.6

	hits := wave(clicks.Landfall{Tile: 10, Arc: arc}).Flood(coastLand{}.line(10, 19), shields{}.on)

	sea := time.Duration(arc * 16 / 9 * float64(time.Second))
	assert.Equal(t, []clicks.WaveHit{{Tile: 10, After: sea}, {Tile: 11, After: sea + 220*time.Millisecond}}, hits)
}

func TestADamOfAsManyShieldsAsThePowerStopsTheWater(t *testing.T) {
	land := coastLand{}.line(10, 19).line(20, 29)

	hits := wave(clicks.Landfall{Tile: 10, Arc: 0.1}, clicks.Landfall{Tile: 20, Arc: 0.1}).Flood(land, shields{10: 4, 20: 6}.on)

	assert.Empty(t, flooded(hits))
	assert.Equal(t, map[uint32]int{10: 4, 20: 4}, struck(hits), "each shield the water met takes one of its 4")
}

func TestADamOfFewerShieldsLetsWeakerWaterOnBehindIt(t *testing.T) {
	hits := wave(clicks.Landfall{Tile: 10, Arc: 0.1}).Flood(coastLand{}.line(10, 19), shields{10: 2}.on)

	assert.Equal(t, map[uint32]int{10: 2}, struck(hits))
	assert.Equal(t, []uint32{11}, flooded(hits), "4, less the dam's tile and its 2 shields")
}

func TestTheWaterThatGoesAroundADamKeepsItsPower(t *testing.T) {
	land := coastLand{}.join(1, 3).join(2, 3).line(3, 9)

	hits := wave(clicks.Landfall{Tile: 1, Arc: 0.1}, clicks.Landfall{Tile: 2, Arc: 0.1}).Flood(land, shields{1: 3}.on)

	assert.Equal(t, map[uint32]int{1: 3}, struck(hits))
	assert.ElementsMatch(t, []uint32{2, 3, 4, 5}, flooded(hits))
}

func TestEachTileIsMetOnceByTheStrongestWaterThatReachesIt(t *testing.T) {
	land := coastLand{}.line(1, 9)

	hits := wave(clicks.Landfall{Tile: 1, Arc: 0.1}, clicks.Landfall{Tile: 2, Arc: 0.9}).Flood(land, shields{}.on)

	assert.Equal(t, []uint32{1, 2, 3, 4}, flooded(hits), "tile 2 met by tile 1's 3, not by its own 1")
	assert.Equal(t, hits[0].After+220*time.Millisecond, hits[1].After)
}

func TestTheCapKeepsTheTilesTheWaterReachedFirstCountingEachShieldStruck(t *testing.T) {
	land := coastLand{}.line(10, 19).line(20, 29)
	flood := wave(clicks.Landfall{Tile: 10, Arc: 0.05}, clicks.Landfall{Tile: 20, Arc: 0.1})
	flood.Cap = 3

	hits := flood.Flood(land, shields{10: 2}.on)

	assert.Equal(t, []uint32{10, 20}, []uint32{hits[0].Tile, hits[1].Tile})
	assert.Len(t, hits, 2, "2 shields struck and 1 tile flooded: the rest stays dry")
}
