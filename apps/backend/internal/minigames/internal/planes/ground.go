package planes

import (
	"errors"
	"math"
	"math/rand/v2"
)

var ErrNoGround = errors.New("the province holds no tile of the match's grid")

const (
	margin = 80
	inCell = 0.58
)

type Vec3 struct{ X, Y, Z float64 }

func (v Vec3) dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

func (v Vec3) scaled(k float64) Vec3 { return Vec3{v.X * k, v.Y * k, v.Z * k} }

func (v Vec3) minus(o Vec3) Vec3 { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }

func (v Vec3) cross(o Vec3) Vec3 {
	return Vec3{v.Y*o.Z - v.Z*o.Y, v.Z*o.X - v.X*o.Z, v.X*o.Y - v.Y*o.X}
}

func (v Vec3) unit() Vec3 {
	n := math.Sqrt(v.dot(v))
	if n == 0 {
		return v
	}
	return v.scaled(1 / n)
}

type WorldTile struct {
	Point  Vec3
	Inside bool
}

type Grid struct {
	Centre Vec3
	Unit   float64
	Cols   int
	Rows   int
	X0     float64
	Y0     float64
}

type Ground struct {
	Grid    Grid
	Density float64
	h       float64
	tileOf  []int32
	Cells   []int32
	Xs      []float64
	Ys      []float64
	MinX    float64
	MaxX    float64
	MinY    float64
	MaxY    float64
}

func NewGround(world []WorldTile, spacing float64, players int, tilesPerPlayer float64) (*Ground, error) {
	var sum Vec3
	inside := 0
	for _, tile := range world {
		if tile.Inside {
			sum = Vec3{sum.X + tile.Point.X, sum.Y + tile.Point.Y, sum.Z + tile.Point.Z}
			inside++
		}
	}
	if inside == 0 || spacing <= 0 {
		return nil, ErrNoGround
	}
	centre := sum.unit()
	pole := Vec3{0, 1, 0}
	north := pole.minus(centre.scaled(pole.dot(centre))).unit()
	east := north.cross(centre).unit()
	density := math.Sqrt(float64(players) * tilesPerPlayer / float64(inside))
	unit := spacing / density

	xs := make([]float64, len(world))
	ys := make([]float64, len(world))
	reachX, reachY := 0.0, 0.0
	for k, tile := range world {
		d := tile.Point.dot(centre)
		xs[k] = tile.Point.dot(east) / d / unit
		ys[k] = tile.Point.dot(north) / d / unit
		if tile.Inside {
			reachX = math.Max(reachX, math.Abs(xs[k]))
			reachY = math.Max(reachY, math.Abs(ys[k]))
		}
	}
	reachX = (reachX+density)*1.15 + margin
	reachY = (reachY+density)*1.15 + margin

	g := &Ground{Density: density, h: math.Sqrt(3) / 2}
	g.Grid = Grid{
		Centre: centre, Unit: unit, X0: -reachX, Y0: -reachY,
		Cols: int(math.Ceil(2*reachX)) + 1, Rows: int(math.Ceil(2*reachY/g.h)) + 1,
	}
	g.tileOf = make([]int32, g.Grid.Cols*g.Grid.Rows)
	for i := range g.tileOf {
		g.tileOf[i] = -1
	}

	near := newBuckets(xs, ys, density)
	g.MinX, g.MaxX, g.MinY, g.MaxY = math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for j := range g.Grid.Rows {
		y := g.Grid.Y0 + float64(j)*g.h
		for i := range g.Grid.Cols {
			x := g.cellX(i, j)
			k, d := near.nearest(x, y)
			if k < 0 || !world[k].Inside || d > inCell*density {
				continue
			}
			g.tileOf[j*g.Grid.Cols+i] = int32(len(g.Cells))   //nolint:gosec // a grid's cells fit an int32.
			g.Cells = append(g.Cells, int32(j*g.Grid.Cols+i)) //nolint:gosec // a grid's cells fit an int32.
			g.Xs = append(g.Xs, x)
			g.Ys = append(g.Ys, y)
			g.MinX, g.MaxX = math.Min(g.MinX, x), math.Max(g.MaxX, x)
			g.MinY, g.MaxY = math.Min(g.MinY, y), math.Max(g.MaxY, y)
		}
	}
	if len(g.Cells) == 0 {
		return nil, ErrNoGround
	}
	return g, nil
}

func (g *Ground) Count() int { return len(g.Cells) }

func (g *Ground) cellX(i, j int) float64 {
	return g.Grid.X0 + float64(i) + 0.5*float64(j&1)
}

func (g *Ground) cellAt(x, y float64) int {
	j0 := int(math.Floor((y - g.Grid.Y0) / g.h))
	best, bestD := -1, math.Inf(1)
	for j := j0; j <= j0+1; j++ {
		if j < 0 || j >= g.Grid.Rows {
			continue
		}
		i := int(math.Round((x - g.Grid.X0) - 0.5*float64(j&1)))
		if i < 0 || i >= g.Grid.Cols {
			continue
		}
		dx, dy := g.cellX(i, j)-x, g.Grid.Y0+float64(j)*g.h-y
		if d := dx*dx + dy*dy; d < bestD {
			bestD = d
			best = j*g.Grid.Cols + i
		}
	}
	return best
}

func (g *Ground) TileAt(x, y float64) int {
	cell := g.cellAt(x, y)
	if cell < 0 {
		return -1
	}
	return int(g.tileOf[cell])
}

func (g *Ground) tilesWithin(x, y, r float64, out []int) []int {
	out = out[:0]
	r2 := r * r
	jFrom := max(0, int(math.Floor((y-r-g.Grid.Y0)/g.h)))
	jTo := min(g.Grid.Rows-1, int(math.Ceil((y+r-g.Grid.Y0)/g.h)))
	for j := jFrom; j <= jTo; j++ {
		cy := g.Grid.Y0 + float64(j)*g.h
		shift := 0.5 * float64(j&1)
		iFrom := max(0, int(math.Floor(x-r-g.Grid.X0-shift)))
		iTo := min(g.Grid.Cols-1, int(math.Ceil(x+r-g.Grid.X0-shift)))
		for i := iFrom; i <= iTo; i++ {
			tile := g.tileOf[j*g.Grid.Cols+i]
			if tile < 0 {
				continue
			}
			dx := g.Grid.X0 + float64(i) + shift - x
			if dx*dx+(cy-y)*(cy-y) <= r2 {
				out = append(out, int(tile))
			}
		}
	}
	return out
}

func (g *Ground) split(n int, random *rand.Rand) ([]uint8, []int) {
	all := make([]int, g.Count())
	for i := range all {
		all[i] = i
	}
	part, middles := g.splitTiles(all, n, random)
	owner := make([]uint8, g.Count())
	for k, tile := range all {
		owner[tile] = part[k] + 1
	}
	return owner, middles
}

// splitTiles cuts the tiles into n parts. A part left empty has the middle -1.
func (g *Ground) splitTiles(tiles []int, n int, random *rand.Rand) ([]uint8, []int) {
	type seed struct{ x, y float64 }
	if len(tiles) == 0 {
		middles := make([]int, n)
		for k := range middles {
			middles[k] = -1
		}
		return []uint8{}, middles
	}
	first := tiles[int(random.Float64()*float64(len(tiles)))]
	seeds := []seed{{g.Xs[first], g.Ys[first]}}
	for len(seeds) < n {
		far, farD := first, -1.0
		for _, i := range tiles {
			d := math.Inf(1)
			for _, s := range seeds {
				d = math.Min(d, sq(g.Xs[i]-s.x)+sq(g.Ys[i]-s.y))
			}
			if d > farD {
				farD = d
				far = i
			}
		}
		seeds = append(seeds, seed{g.Xs[far], g.Ys[far]})
	}
	part := make([]uint8, len(tiles))
	for range 12 {
		sx, sy, sc := make([]float64, n), make([]float64, n), make([]float64, n)
		for k, i := range tiles {
			best, bestD := 0, math.Inf(1)
			for s := range n {
				if d := sq(g.Xs[i]-seeds[s].x) + sq(g.Ys[i]-seeds[s].y); d < bestD {
					bestD = d
					best = s
				}
			}
			part[k] = uint8(best) //nolint:gosec // a split has a few parts.
			sx[best] += g.Xs[i]
			sy[best] += g.Ys[i]
			sc[best]++
		}
		for k := range seeds {
			if sc[k] > 0 {
				seeds[k] = seed{sx[k] / sc[k], sy[k] / sc[k]}
			}
		}
	}
	middles := make([]int, n)
	for k, s := range seeds {
		best, bestD := -1, math.Inf(1)
		for j, i := range tiles {
			if int(part[j]) != k {
				continue
			}
			if d := sq(g.Xs[i]-s.x) + sq(g.Ys[i]-s.y); d < bestD {
				bestD = d
				best = i
			}
		}
		middles[k] = best
	}
	return part, middles
}

type buckets struct {
	xs, ys []float64
	size   float64
	cells  map[[2]int][]int
}

func newBuckets(xs, ys []float64, size float64) buckets {
	b := buckets{xs: xs, ys: ys, size: size, cells: map[[2]int][]int{}}
	for k := range xs {
		key := b.key(xs[k], ys[k])
		b.cells[key] = append(b.cells[key], k)
	}
	return b
}

func (b buckets) key(x, y float64) [2]int {
	return [2]int{int(math.Floor(x / b.size)), int(math.Floor(y / b.size))}
}

func (b buckets) nearest(x, y float64) (int, float64) {
	at := b.key(x, y)
	best, bestD := -1, math.Inf(1)
	for di := -1; di <= 1; di++ {
		for dj := -1; dj <= 1; dj++ {
			for _, k := range b.cells[[2]int{at[0] + di, at[1] + dj}] {
				if d := sq(b.xs[k]-x) + sq(b.ys[k]-y); d < bestD {
					bestD = d
					best = k
				}
			}
		}
	}
	return best, math.Sqrt(bestD)
}

func sq(v float64) float64 { return v * v }
