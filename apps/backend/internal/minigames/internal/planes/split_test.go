package planes

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// realProvince is a province of earth-2 as planet's GetProvinceGround answers it: latitude and longitude pairs.
type realProvince struct {
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	Spacing float64   `json:"spacing"`
	Inside  []float64 `json:"inside"`
	Rim     []float64 `json:"rim"`
}

func (p realProvince) world() []WorldTile {
	var world []WorldTile
	add := func(pairs []float64, inside bool) {
		for k := 0; k+1 < len(pairs); k += 2 {
			phi, theta := pairs[k]*math.Pi/180, pairs[k+1]*math.Pi/180
			point := Vec3{math.Cos(phi) * math.Sin(theta), math.Sin(phi), math.Cos(phi) * math.Cos(theta)}
			world = append(world, WorldTile{Point: point, Inside: inside})
		}
	}
	add(p.Inside, true)
	add(p.Rim, false)
	return world
}

func realProvinces(t *testing.T) []realProvince {
	t.Helper()
	raw, err := os.ReadFile("testdata/earth-2-provinces.json")
	require.NoError(t, err)
	var file struct {
		Provinces []realProvince `json:"provinces"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	require.NotEmpty(t, file.Provinces)
	return file.Provinces
}

func realProvinceNamed(t *testing.T, name string) realProvince {
	t.Helper()
	for _, p := range realProvinces(t) {
		if p.Name == name {
			return p
		}
	}
	require.Failf(t, "no such province in testdata", "%s", name)
	return realProvince{}
}

type splitShape struct {
	shares       []int
	pieces       []int
	groundPieces int
	onTheEdge    []bool
	touching     [][]bool
}

func shapeOf(g *Ground, owner []uint8, n int) splitShape {
	c := &cutting{g: g, ring: g.rings(), part: make([]int, g.Count())}
	shape := splitShape{shares: make([]int, n), pieces: make([]int, n), onTheEdge: make([]bool, n), touching: make([][]bool, n)}
	for k := range shape.touching {
		shape.touching[k] = make([]bool, n)
	}
	for _, o := range owner {
		shape.shares[o-1]++
	}
	seen := make([]bool, g.Count())
	for cell := range owner {
		if !seen[cell] {
			flood(c.ring, cell, seen, func(int) bool { return true })
			shape.groundPieces++
		}
	}
	seen = make([]bool, g.Count())
	for cell, o := range owner {
		if !seen[cell] {
			flood(c.ring, cell, seen, func(other int) bool { return owner[other] == o })
			shape.pieces[o-1]++
		}
	}
	outside := make([]bool, g.Grid.Cols*g.Grid.Rows)
	outside[0] = true
	queue := []int{0}
	for at := 0; at < len(queue); at++ {
		for _, next := range g.around(queue[at]%g.Grid.Cols, queue[at]/g.Grid.Cols) {
			if next >= 0 && !outside[next] && g.tileOf[next] < 0 {
				outside[next] = true
				queue = append(queue, next)
			}
		}
	}
	for k, cell := range g.Cells {
		for _, at := range g.around(int(cell)%g.Grid.Cols, int(cell)/g.Grid.Cols) {
			if at < 0 || outside[at] {
				shape.onTheEdge[owner[k]-1] = true
				continue
			}
			if other := g.tileOf[at]; other >= 0 && owner[other] != owner[k] {
				shape.touching[owner[k]-1][owner[other]-1] = true
			}
		}
	}
	return shape
}

func (s splitShape) linked() bool {
	reached := []int{0}
	for at := 0; at < len(reached); at++ {
		for other, touch := range s.touching[reached[at]] {
			if touch && !slices.Contains(reached, other) {
				reached = append(reached, other)
			}
		}
	}
	return len(reached) == len(s.touching)
}

func TestEveryCountryStartsWithTheSameLandInOnePieceOnTheEdgeOfRealProvinces(t *testing.T) {
	for _, province := range realProvinces(t) {
		t.Run(province.Name, func(t *testing.T) {
			t.Parallel()
			world := province.world()
			for countries := 2; countries <= 4; countries++ {
				for pilots := 1; pilots <= 5; pilots++ {
					ground, err := NewGround(world, province.Spacing, countries*pilots, DefaultRules().TilesPerPlayer)
					require.NoError(t, err)
					seed := uint64(province.ID*100 + countries*10 + pilots)                       //nolint:gosec // a few hundred.
					owner, capitals := ground.split(countries, rand.New(rand.NewPCG(seed, seed))) //nolint:gosec // a test's dice.
					shape := shapeOf(ground, owner, countries)
					at := "countries " + string(rune('0'+countries)) + ", pilots each " + string(rune('0'+pilots))

					assert.LessOrEqual(t, slices.Max(shape.shares)-slices.Min(shape.shares), 1, at)
					total := 0
					for _, pieces := range shape.pieces {
						total += pieces
					}
					assert.Equal(t, countries+shape.groundPieces-1, total,
						"%s: each country holds one piece, plus an island of ground cut off from the rest", at)
					assert.NotContains(t, shape.onTheEdge, false, "%s: no country is shut in", at)
					for k, capital := range capitals {
						require.GreaterOrEqual(t, capital, 0, at)
						assert.Equal(t, uint8(k+1), owner[capital], "%s: a capital is on its own land", at)
					}
					if shape.groundPieces == 1 {
						assert.True(t, shape.linked(), "%s: every country borders another, and they all join", at)
					}
				}
			}
		})
	}
}

func TestOnACompactProvinceThreeCountriesAllBorderEachOther(t *testing.T) {
	for _, name := range []string{"Brokopondo", "Ohio", "Karelia", "Central Finland"} {
		province := realProvinceNamed(t, name)
		for pilots := 1; pilots <= 5; pilots++ {
			ground, err := NewGround(province.world(), province.Spacing, 3*pilots, DefaultRules().TilesPerPlayer)
			require.NoError(t, err)
			owner, _ := ground.split(3, rand.New(rand.NewPCG(uint64(pilots), 3))) //nolint:gosec // a test's dice.
			shape := shapeOf(ground, owner, 3)

			assert.True(t, shape.touching[0][1] && shape.touching[1][2] && shape.touching[0][2], "%s, %d pilots each", name, pilots)
		}
	}
}

func TestWhichCountryTakesWhichPartFollowsTheSeedNotTheSeat(t *testing.T) {
	province := realProvinceNamed(t, "Brokopondo")
	ground, err := NewGround(province.world(), province.Spacing, 4, DefaultRules().TilesPerPlayer)
	require.NoError(t, err)

	holders := map[uint8]int{}
	for seed := uint64(1); seed <= 40; seed++ {
		owner, _ := ground.split(4, rand.New(rand.NewPCG(seed, seed))) //nolint:gosec // a test's dice.
		holders[owner[0]]++
	}
	again, _ := ground.split(4, rand.New(rand.NewPCG(9, 9))) //nolint:gosec // a test's dice.
	same, _ := ground.split(4, rand.New(rand.NewPCG(9, 9)))  //nolint:gosec // a test's dice.

	assert.Len(t, holders, 4, "each of the four countries holds the first cell under some seed: %v", holders)
	assert.Equal(t, again, same, "one seed, one split")
}

func TestADuelStartsWithHalfTheGroundEach(t *testing.T) {
	for seed := uint64(1); seed <= 10; seed++ {
		b := duel(t, seed)

		assert.LessOrEqual(t, math.Abs(float64(b.Held(1)-b.Held(2))), 1.0)
	}
}

func TestAGroundOfFewerCellsThanCountriesLeavesTheRestWithNoCapital(t *testing.T) {
	world := []WorldTile{{Point: Vec3{0, 0, 1}, Inside: true}}
	ground, err := NewGround(world, 0.001, 1, 1)
	require.NoError(t, err)
	require.Equal(t, 1, ground.Count())

	owner, capitals := ground.split(3, rand.New(rand.NewPCG(1, 1))) //nolint:gosec // a test's dice.

	assert.Len(t, owner, 1)
	held := 0
	for _, capital := range capitals {
		if capital >= 0 {
			held++
		}
	}
	assert.Equal(t, 1, held)
}
