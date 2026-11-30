package charges_test

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/embedded_board"
)

type ground struct {
	coast []clicks.Landfall
	asked int
}

func (g *ground) Position(uint32) (clicks.Vec3, bool) { return clicks.Vec3{Y: 1}, true }

func (g *ground) Within(clicks.Vec3, float64) []uint32 { return []uint32{9, 10, 11} }

func (g *ground) Coast(clicks.Vec3, uint32, float64) []clicks.Landfall {
	g.asked++
	return g.coast
}

func bombOf(rings float64, spacing float64) charges.Bombing {
	rules := charges.TestRules()
	rules.Bomb.Rings = rings
	return charges.NewBombing(func() charges.Rules { return rules }, clicks.Spacing(spacing))
}

func wavesOf(spacing float64) (charges.Bombing, *charges.Rules) {
	rules := charges.TestRules()
	rules.Bomb.Tsunami.Off = false
	return charges.NewBombing(func() charges.Rules { return rules }, clicks.Spacing(spacing)), &rules
}

var bomb = bombOf(10, 0.003)

func TestABombIsSizedOffTheMap(t *testing.T) {
	assert.InDelta(t, 0.03, bomb.Radius(), 1e-9)
	assert.Zero(t, bomb.Blast("fr", clicks.Vec3{X: 1}, 10, 0.0031, &ground{}).Tile, "past one spacing, the aim is in the sea")
}

func TestABombFollowsTheRingsInForce(t *testing.T) {
	rules := charges.TestRules()
	bombing := charges.NewBombing(func() charges.Rules { return rules }, clicks.Spacing(0.003))

	rules.Bomb.Rings = 2

	assert.InDelta(t, 0.006, bombing.Radius(), 1e-9)
}

func TestABombAtSeaRaisesAWaveOnTheCoastInItsReach(t *testing.T) {
	waves, _ := wavesOf(0.003)
	coast := &ground{coast: []clicks.Landfall{{Tile: 7, Arc: 0.01}}}

	blast := waves.Blast("fr", clicks.Vec3{X: 2}, 7, 0.009, coast)

	assert.Zero(t, blast.Tile)
	assert.Empty(t, blast.Cleared)
	assert.Equal(t, &clicks.Wave{Reach: 0.048, Rings: 16, Depth: 4, Cap: 116, Coast: coast.coast}, blast.Wave,
		"16 spacings, and 2 bombs' work")
	assert.InDelta(t, 0.048, waves.Reach(), 1e-12)
}

func TestABombAtSeaSplashesWithNoWaveInTheRulesOrNoCoastInItsReach(t *testing.T) {
	waves, rules := wavesOf(0.003)

	far := &ground{coast: []clicks.Landfall{{Tile: 7, Arc: 0.01}}}
	assert.Nil(t, waves.Blast("fr", clicks.Vec3{X: 1}, 7, 0.048, far).Wave, "the nearest tile at the reach")
	assert.Zero(t, far.asked)
	assert.Nil(t, waves.Blast("fr", clicks.Vec3{X: 1}, 7, 0.009, &ground{}).Wave, "no coast in the sea it fills")

	rules.Bomb.Tsunami.Off = true
	assert.Nil(t, waves.Blast("fr", clicks.Vec3{X: 1}, 7, 0.009, far).Wave)
}

func TestAWaveDoesItsBombsWorthOfABombAtItsRings(t *testing.T) {
	assert.InDelta(t, 58, charges.BombRules{Rings: 4}.Tiles(), 0.1)

	waves, rules := wavesOf(0.003)
	rules.Bomb.Tsunami.Bombs = 1.5
	coast := &ground{coast: []clicks.Landfall{{Tile: 7, Arc: 0.01}}}

	assert.Equal(t, 87, waves.Blast("fr", clicks.Vec3{X: 1}, 7, 0.009, coast).Wave.Cap)
}

func TestProductionsBombClearsAboutOneBankInland(t *testing.T) {
	ground, err := embedded_board.Shipped("earth-1")
	require.NoError(t, err)
	geography := ground.Geography()

	rules := bombOf(charges.TestRules().Bomb.Rings, geography.Spacing())

	var cleared []int
	for id := uint32(1); id <= geography.Stats().Tiles; id += 499 {
		if !inland(geography, id) {
			continue
		}
		centre, _ := geography.Position(id)
		cleared = append(cleared, len(geography.Within(centre, rules.Radius())))
	}
	slices.Sort(cleared)

	require.Greater(t, len(cleared), 200)
	assert.InDelta(t, 60, cleared[len(cleared)/2], 5, "the median bomb")
}

func TestAWaveOnEarth2FloodsAboutOneAndAHalfBombsAndShieldsDamIt(t *testing.T) {
	earth2, err := embedded_board.Shipped("earth-2")
	require.NoError(t, err)
	played := clicks.PlayedOn(earth2)
	spacing := played.Spacing()
	waves, _ := wavesOf(spacing)
	tiles := cellsOf(played)
	random := rand.New(rand.NewPCG(2, 7)) //nolint:gosec // a measure, not a secret.

	var bare, flooded, struck []int
	capped := 0
	for len(bare) < 600 {
		point := pointOn(random)
		near, arc := tiles.nearest(played, point)
		if near == 0 || arc < 2*spacing || arc > 6*spacing {
			continue
		}
		wave := waves.Blast("fr", point, near, arc, played).Wave
		require.NotNil(t, wave)

		dry := wave.Flood(played, func(uint32) int { return 0 })
		bare = append(bare, len(dry))
		if len(dry) >= wave.Cap {
			capped++
		}
		dammed := wave.Flood(played, quarterShielded)
		charges := 0
		for _, hit := range dammed {
			charges += hit.Struck
		}
		flooded, struck = append(flooded, len(dammed)-countStruck(dammed)), append(struck, charges)
	}

	t.Logf("no shields: %d flooded (median), %d of 600 capped; 25%% shielded: %d flooded + %d charges struck",
		median(bare), capped, median(flooded), median(struck))
	assert.InDelta(t, 87, median(bare), 6, "the page's 87")
	assert.InDelta(t, 0.24, float64(capped)/600, 0.06, "the page's 24%")
	assert.InDelta(t, 62, median(flooded), 6, "the page's 62")
	assert.InDelta(t, 21, median(struck), 4, "the page's 21")
}

// quarterShielded is a shield on a quarter of the tiles, drawn as the page draws them.
func quarterShielded(tile uint32) int {
	x := tile ^ 0x9e3779b9
	x = (x ^ x>>16) * 0x85ebca6b
	x = (x ^ x>>13) * 0xc2b2ae35
	if float64(x^x>>16)/(1<<32) < 0.25 {
		return 1
	}
	return 0
}

func pointOn(random *rand.Rand) clicks.Vec3 {
	y, around := 2*random.Float64()-1, 2*math.Pi*random.Float64()
	r := math.Sqrt(1 - y*y)
	return clicks.Vec3{X: r * math.Cos(around), Y: y, Z: r * math.Sin(around)}
}

// cells are the tiles by half a degree of latitude and longitude, so the nearest tile is no scan of the board.
type cells map[[2]int][]uint32

func cellsOf(played *clicks.Played) cells {
	tiles := cells{}
	for tile := uint32(1); tile <= played.Tiles(); tile++ {
		at, _ := played.Position(tile)
		tiles[cellOf(at)] = append(tiles[cellOf(at)], tile)
	}
	return tiles
}

func cellOf(point clicks.Vec3) [2]int {
	latitude := math.Asin(max(-1, min(1, point.Y))) * 180 / math.Pi
	longitude := math.Atan2(point.Z, point.X)*180/math.Pi + 180
	return [2]int{int(math.Floor(latitude * 2)), int(math.Floor(longitude*2)) % 720}
}

func (c cells) nearest(played *clicks.Played, point clicks.Vec3) (uint32, float64) {
	at := cellOf(point)
	wide := int(math.Ceil(1 / max(math.Cos(float64(at[0])/2*math.Pi/180), 0.02)))
	best, closest := uint32(0), -2.0
	for up := -2; up <= 2; up++ {
		for across := -2 * wide; across <= 2*wide; across++ {
			for _, tile := range c[[2]int{at[0] + up, ((at[1]+across)%720 + 720) % 720}] {
				position, _ := played.Position(tile)
				if along := position.X*point.X + position.Y*point.Y + position.Z*point.Z; along > closest {
					best, closest = tile, along
				}
			}
		}
	}
	return best, math.Acos(min(closest, 1))
}

func countStruck(hits []clicks.WaveHit) int {
	count := 0
	for _, hit := range hits {
		if hit.Struck > 0 {
			count++
		}
	}
	return count
}

func median(values []int) int {
	sorted := slices.Sorted(slices.Values(values))
	return sorted[len(sorted)/2]
}

func inland(geography *clicks.Geography, id uint32) bool {
	centre, _ := geography.Position(id)
	for _, tile := range geography.Within(centre, 8*geography.Spacing()) {
		if len(geography.Neighbours(tile)) != clicks.MaxDegree {
			return false
		}
	}

	return true
}
