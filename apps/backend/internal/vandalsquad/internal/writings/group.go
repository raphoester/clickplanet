package writings

import (
	"math"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
)

const (
	// The letters of the words painted on the map sit 1.6 to 3.1 tiles apart, from tile centre to tile centre.
	letterGap = 4.0
	// A writing smaller than this cannot hold a word of four letters.
	leastTiles = 12
	mostTiles  = 1500
)

// The writings in one paint's drawings: the drawings small enough to be letters, joined when they sit a letter's gap
// apart.
func Of(split []drawings.Drawing) []drawings.Drawing {
	var small []drawings.Drawing
	for _, d := range split {
		if d.Size() <= largestLetter {
			small = append(small, d)
		}
	}
	step, ok := stepOf(small)
	if !ok {
		return nil
	}

	type tile struct {
		point   drawings.Point
		drawing int
	}
	var tiles []tile
	for i, d := range small {
		for _, t := range d.Tiles() {
			tiles = append(tiles, tile{point: t.Point, drawing: i})
		}
	}
	reach := letterGap * step
	type cell struct{ x, y, z int }
	cellOf := func(p drawings.Point) cell {
		return cell{int(math.Floor(p.X / reach)), int(math.Floor(p.Y / reach)), int(math.Floor(p.Z / reach))}
	}
	grid := map[cell][]int{}
	for i, t := range tiles {
		grid[cellOf(t.point)] = append(grid[cellOf(t.point)], i)
	}

	parent := make([]int, len(small))
	for i := range parent {
		parent[i] = i
	}
	root := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for _, t := range tiles {
		c := cellOf(t.point)
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				for dz := -1; dz <= 1; dz++ {
					for _, j := range grid[cell{c.x + dx, c.y + dy, c.z + dz}] {
						other := tiles[j]
						if root(other.drawing) == root(t.drawing) || distance(t.point, other.point) > reach {
							continue
						}
						parent[root(other.drawing)] = root(t.drawing)
					}
				}
			}
		}
	}

	groups := map[int][]drawings.Tile{}
	var order []int
	for i, d := range small {
		r := root(i)
		if _, seen := groups[r]; !seen {
			order = append(order, r)
		}
		groups[r] = append(groups[r], d.Tiles()...)
	}
	var writings []drawings.Drawing
	for _, r := range order {
		if n := len(groups[r]); n >= leastTiles && n <= mostTiles {
			writings = append(writings, drawings.NewDrawing(groups[r]))
		}
	}
	return writings
}

// The median step between two neighbouring tiles of the drawings, on the unit globe.
func stepOf(split []drawings.Drawing) (float64, bool) {
	var steps []float64
	for _, d := range split {
		tiles := d.Tiles()
		for i, links := range d.Links() {
			for _, j := range links {
				if j > i {
					steps = append(steps, distance(tiles[i].Point, tiles[j].Point))
				}
			}
		}
	}
	if len(steps) == 0 {
		return 0, false
	}
	slices.Sort(steps)
	return steps[len(steps)/2], true
}

func distance(a, b drawings.Point) float64 {
	return math.Sqrt((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y) + (a.Z-b.Z)*(a.Z-b.Z))
}
