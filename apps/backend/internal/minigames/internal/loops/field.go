package loops

import (
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type Field struct {
	Ground     *planes.Ground
	Xs         []float64
	Ys         []float64
	First      []int32
	Neighbours []int32
	Edge       []bool
	Depth      []int32
	Piece      []bool
}

func NewField(ground *planes.Ground) *Field {
	count := ground.Count()
	grid := ground.Grid
	tileOf := make([]int32, grid.Cols*grid.Rows)
	for i := range tileOf {
		tileOf[i] = -1
	}
	for k, cell := range ground.Cells {
		tileOf[cell] = int32(k) //nolint:gosec // a grid's tiles fit an int32.
	}
	f := &Field{Ground: ground, Xs: ground.Xs, Ys: ground.Ys, First: make([]int32, count+1)}
	for k, cell := range ground.Cells {
		for _, n := range cellNeighbours(int(cell), grid.Cols, grid.Rows) {
			if tileOf[n] >= 0 {
				f.Neighbours = append(f.Neighbours, tileOf[n])
			}
		}
		f.First[k+1] = int32(len(f.Neighbours)) //nolint:gosec // a grid's tiles fit an int32.
	}
	f.Edge = outerEdge(ground, tileOf)
	f.Depth = f.depths()
	f.Piece = f.largestPiece()
	return f
}

func (f *Field) Count() int { return len(f.Xs) }

func (f *Field) TileAt(x, y float64) int { return f.Ground.TileAt(x, y) }

func (f *Field) Distance(tile int, x, y float64) float64 {
	return math.Hypot(f.Xs[tile]-x, f.Ys[tile]-y)
}

func cellNeighbours(cell, cols, rows int) []int {
	i, j := cell%cols, cell/cols
	shift := j & 1
	steps := [6][2]int{{-1, 0}, {1, 0}, {shift - 1, -1}, {shift, -1}, {shift - 1, 1}, {shift, 1}}
	out := make([]int, 0, 6)
	for _, s := range steps {
		ni, nj := i+s[0], j+s[1]
		if ni < 0 || nj < 0 || ni >= cols || nj >= rows {
			continue
		}
		out = append(out, nj*cols+ni)
	}
	return out
}

func outerEdge(ground *planes.Ground, tileOf []int32) []bool {
	cols, rows := ground.Grid.Cols, ground.Grid.Rows
	outside := make([]bool, cols*rows)
	var queue []int
	for cell := range outside {
		i, j := cell%cols, cell/cols
		if (i == 0 || j == 0 || i == cols-1 || j == rows-1) && tileOf[cell] < 0 {
			outside[cell] = true
			queue = append(queue, cell)
		}
	}
	for head := 0; head < len(queue); head++ {
		for _, n := range cellNeighbours(queue[head], cols, rows) {
			if outside[n] || tileOf[n] >= 0 {
				continue
			}
			outside[n] = true
			queue = append(queue, n)
		}
	}
	edge := make([]bool, ground.Count())
	for k, cell := range ground.Cells {
		for _, n := range cellNeighbours(int(cell), cols, rows) {
			if outside[n] {
				edge[k] = true
			}
		}
	}
	return edge
}

func (f *Field) depths() []int32 {
	depth := make([]int32, f.Count())
	var queue []int
	for c := range depth {
		depth[c] = -1
		if f.Edge[c] {
			depth[c] = 0
			queue = append(queue, c)
		}
	}
	for head := 0; head < len(queue); head++ {
		c := queue[head]
		for k := f.First[c]; k < f.First[c+1]; k++ {
			n := f.Neighbours[k]
			if depth[n] >= 0 {
				continue
			}
			depth[n] = depth[c] + 1
			queue = append(queue, int(n))
		}
	}
	return depth
}

func (f *Field) largestPiece() []bool {
	label := make([]int, f.Count())
	sizes := []int{0}
	for start := range label {
		if label[start] != 0 {
			continue
		}
		sizes = append(sizes, 0)
		id := len(sizes) - 1
		label[start] = id
		queue := []int{start}
		for head := 0; head < len(queue); head++ {
			c := queue[head]
			sizes[id]++
			for k := f.First[c]; k < f.First[c+1]; k++ {
				n := int(f.Neighbours[k])
				if label[n] == 0 {
					label[n] = id
					queue = append(queue, n)
				}
			}
		}
	}
	best := 1
	for id := range sizes {
		if sizes[id] > sizes[best] {
			best = id
		}
	}
	piece := make([]bool, f.Count())
	for c, id := range label {
		piece[c] = id == best
	}
	return piece
}

func (f *Field) Centroid() (float64, float64) {
	x, y, n := 0.0, 0.0, 0.0
	for c := range f.Xs {
		if f.Piece[c] {
			x, y, n = x+f.Xs[c], y+f.Ys[c], n+1
		}
	}
	return x / n, y / n
}
