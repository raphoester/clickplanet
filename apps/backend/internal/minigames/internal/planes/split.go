package planes

import (
	"container/heap"
	"math"
	"math/rand/v2"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	ringReach   = 1.2
	weighRounds = 40
	splitTries  = 3
)

// split cuts the ground into n parts whose cell counts are at most one apart, then draws which faction takes which
// part. Of a few turns of the seeds, it keeps the one where most parts border each other, then the most compact.
// A part with no cell has the middle -1.
func (g *Ground) split(n int, random *rand.Rand) ([]uint8, []int) {
	rings := g.rings()
	piece := largestPiece(rings)
	turn := random.Float64()
	var c *cutting
	bestBorders, bestSpread := -1, math.Inf(1)
	for try := range splitTries {
		next := g.cutting(n, rings, piece, math.Mod(turn+float64(try)/splitTries, 1))
		next.weigh()
		next.dropStrays()
		next.fill()
		next.balance()
		if borders, spread := next.score(); borders > bestBorders || (borders == bestBorders && spread < bestSpread) {
			c, bestBorders, bestSpread = next, borders, spread
		}
	}
	middles := c.middles()

	order := random.Perm(n)
	owner := make([]uint8, g.Count())
	for cell, part := range c.part {
		owner[cell] = uint8(order[part] + 1) //nolint:gosec // a split has a few parts.
	}
	capitals := make([]int, n)
	for k, middle := range middles {
		capitals[order[k]] = middle
	}
	return owner, capitals
}

type point struct{ x, y float64 }

type cutting struct {
	g     *Ground
	ring  [][6]int32
	part  []int
	size  []int
	quota []int
	seeds []point
	steps [][]int32
}

func (g *Ground) cutting(n int, rings [][6]int32, piece []int, turn float64) *cutting {
	c := &cutting{
		g: g, ring: rings, part: make([]int, g.Count()), size: make([]int, n), quota: make([]int, n),
		seeds: make([]point, n), steps: make([][]int32, n),
	}
	for k := range n {
		c.quota[k] = g.Count() / n
		if k < g.Count()%n {
			c.quota[k]++
		}
	}
	taken := cpcolls.NewSetWithCapacity[int](n)
	for k, at := range ringAround(g, piece, n, turn) {
		c.seeds[k] = point{math.Inf(1), math.Inf(1)}
		cell, bestD := -1, math.Inf(1)
		for _, i := range piece {
			if d := sq(g.Xs[i]-at.x) + sq(g.Ys[i]-at.y); !taken.Contains(i) && d < bestD {
				cell, bestD = i, d
			}
		}
		c.steps[k] = c.stepsFrom(cell)
		if cell >= 0 {
			taken.Add(cell)
			c.seeds[k] = point{g.Xs[cell], g.Ys[cell]}
		}
	}
	return c
}

// stepsFrom is how many cells each cell is from the start over the ground: -1 for one it cannot reach.
func (c *cutting) stepsFrom(start int) []int32 {
	steps := make([]int32, len(c.part))
	for cell := range steps {
		steps[cell] = -1
	}
	if start < 0 {
		return steps
	}
	steps[start] = 0
	queue := []int{start}
	for at := 0; at < len(queue); at++ {
		for _, next := range c.ring[queue[at]] {
			if next >= 0 && steps[next] < 0 {
				steps[next] = steps[queue[at]] + 1
				queue = append(queue, int(next))
			}
		}
	}
	return steps
}

// ringAround spreads n points round the piece's middle, on the ellipse of its spread, the first on its long axis give
// or take a little, by turn from 0 to 1: the parts cut round them all meet near the middle.
func ringAround(g *Ground, piece []int, n int, turn float64) []point {
	var mx, my float64
	for _, i := range piece {
		mx += g.Xs[i]
		my += g.Ys[i]
	}
	count := float64(len(piece))
	mx, my = mx/count, my/count
	var xx, yy, xy float64
	for _, i := range piece {
		dx, dy := g.Xs[i]-mx, g.Ys[i]-my
		xx, yy, xy = xx+dx*dx/count, yy+dy*dy/count, xy+dx*dy/count
	}
	axis := math.Atan2(2*xy, xx-yy) / 2
	spread := math.Sqrt(sq((xx-yy)/2) + xy*xy)
	long, short := math.Sqrt(math.Max(0, (xx+yy)/2+spread)), math.Sqrt(math.Max(0, (xx+yy)/2-spread))
	first := (turn - 0.5) * math.Pi / float64(2*n)
	points := make([]point, n)
	for k := range points {
		turn := first + 2*math.Pi*float64(k)/float64(n)
		u, v := ringReach*long*math.Cos(turn), ringReach*short*math.Sin(turn)
		points[k] = point{mx + u*math.Cos(axis) - v*math.Sin(axis), my + u*math.Sin(axis) + v*math.Cos(axis)}
	}
	return points
}

func (g *Ground) rings() [][6]int32 {
	rings := make([][6]int32, g.Count())
	for k, cell := range g.Cells {
		for d, at := range g.around(int(cell)%g.Grid.Cols, int(cell)/g.Grid.Cols) {
			rings[k][d] = -1
			if at >= 0 {
				rings[k][d] = g.tileOf[at]
			}
		}
	}
	return rings
}

// around is the six places of the grid that touch (i, j), in turn round it: -1 off the grid.
func (g *Ground) around(i, j int) [6]int {
	shift := j & 1
	steps := [6][2]int{{1, 0}, {shift, 1}, {shift - 1, 1}, {-1, 0}, {shift - 1, -1}, {shift, -1}}
	var out [6]int
	for d, step := range steps {
		ni, nj := i+step[0], j+step[1]
		out[d] = -1
		if ni >= 0 && nj >= 0 && ni < g.Grid.Cols && nj < g.Grid.Rows {
			out[d] = nj*g.Grid.Cols + ni
		}
	}
	return out
}

func largestPiece(rings [][6]int32) []int {
	seen := make([]bool, len(rings))
	var largest []int
	for start := range rings {
		if seen[start] {
			continue
		}
		piece := flood(rings, start, seen, func(int) bool { return true })
		if len(piece) > len(largest) {
			largest = piece
		}
	}
	return largest
}

func flood(rings [][6]int32, start int, seen []bool, holds func(cell int) bool) []int {
	seen[start] = true
	piece := []int{start}
	for at := 0; at < len(piece); at++ {
		for _, next := range rings[piece[at]] {
			if next >= 0 && !seen[next] && holds(int(next)) {
				seen[next] = true
				piece = append(piece, int(next))
			}
		}
	}
	return piece
}

func (c *cutting) take(cell, k int) {
	if was := c.part[cell]; was >= 0 {
		c.size[was]--
	}
	c.part[cell] = k
	c.size[k]++
}

func (c *cutting) dist(k, cell int) float64 {
	return sq(c.g.Xs[cell]-c.seeds[k].x) + sq(c.g.Ys[cell]-c.seeds[k].y)
}

// weigh gives each cell to the seed fewest steps away less the seed's weight, and moves the weights until each part
// holds about its quota. A part is then one piece: the cells on a cell's way to its seed belong to the same seed.
func (c *cutting) weigh() {
	weights := make([]float64, len(c.size))
	reach := math.Sqrt(float64(len(c.part)) / float64(len(c.size)))
	for round := range weighRounds {
		c.paint(weights)
		step := reach * (1 - float64(round)/weighRounds)
		for k := range weights {
			weights[k] += step * float64(c.quota[k]-c.size[k]) / float64(c.quota[k])
		}
	}
	c.paint(weights)
}

func (c *cutting) paint(weights []float64) {
	for k := range c.size {
		c.size[k] = 0
	}
	for cell := range c.part {
		best, bestD := -1, math.Inf(1)
		for k := range c.size {
			if c.steps[k][cell] >= 0 && float64(c.steps[k][cell])-weights[k] < bestD {
				best, bestD = k, float64(c.steps[k][cell])-weights[k]
			}
		}
		c.part[cell] = best
		if best >= 0 {
			c.size[best]++
		}
	}
}

// dropStrays frees every piece of a part but its largest.
func (c *cutting) dropStrays() {
	seen := make([]bool, len(c.part))
	largest := make([][]int, len(c.size))
	var strays []int
	for start, k := range c.part {
		if seen[start] || k < 0 {
			continue
		}
		piece := flood(c.ring, start, seen, func(cell int) bool { return c.part[cell] == k })
		if len(piece) > len(largest[k]) {
			strays = append(strays, largest[k]...)
			largest[k] = piece
			continue
		}
		strays = append(strays, piece...)
	}
	for _, cell := range strays {
		c.size[c.part[cell]]--
		c.part[cell] = -1
	}
}

// fill gives a free cell to the part next to it, and a piece of ground no part holds to the part nearest.
func (c *cutting) fill() {
	var queue []int
	for cell, k := range c.part {
		if k >= 0 {
			queue = append(queue, cell)
		}
	}
	for at := 0; at < len(queue); at++ {
		for _, next := range c.ring[queue[at]] {
			if next >= 0 && c.part[next] < 0 {
				c.take(int(next), c.part[queue[at]])
				queue = append(queue, int(next))
			}
		}
	}
	seen := make([]bool, len(c.part))
	for start, k := range c.part {
		if k >= 0 || seen[start] {
			continue
		}
		piece := flood(c.ring, start, seen, func(cell int) bool { return c.part[cell] < 0 })
		nearest := c.nearestHeld(piece[0])
		for _, cell := range piece {
			c.take(cell, nearest)
		}
	}
}

func (c *cutting) nearestHeld(from int) int {
	best, bestD := 0, math.Inf(1)
	for cell, k := range c.part {
		if k < 0 {
			continue
		}
		if d := sq(c.g.Xs[cell]-c.g.Xs[from]) + sq(c.g.Ys[cell]-c.g.Ys[from]); d < bestD {
			best, bestD = k, d
		}
	}
	return best
}

// balance moves cells from the largest part to the smallest, through the parts between them, until no two parts are
// more than one cell apart.
func (c *cutting) balance() {
	for {
		big, small := 0, 0
		for k := range c.size {
			if c.size[k] > c.size[big] {
				big = k
			}
			if c.size[k] < c.size[small] {
				small = k
			}
		}
		if c.size[big]-c.size[small] <= 1 {
			return
		}
		path := c.path(big, small)
		if path == nil {
			c.give(big, small, false)
			continue
		}
		count := (c.size[big] - c.size[small]) / 2
		for s := 0; s+1 < len(path); s++ {
			if c.giveMany(path[s], path[s+1], count) == 0 {
				c.give(path[s], path[s+1], true)
			}
		}
	}
}

// giveMany moves up to count cells of part from that touch part to, the nearest to's seed first, each one whose loss
// leaves from in one piece.
func (c *cutting) giveMany(from, to, count int) int {
	var near reaches
	for cell, k := range c.part {
		if k == from && c.touches(cell, to) {
			near = append(near, reach{cell: cell, d: c.dist(to, cell)})
		}
	}
	heap.Init(&near)
	moved := 0
	for moved < count && c.size[from] > 1 && near.Len() > 0 {
		next := heap.Pop(&near).(reach) //nolint:forcetypeassert // the heap holds reaches alone.
		if c.part[next.cell] != from || !c.leavesWhole(next.cell) {
			continue
		}
		c.take(next.cell, to)
		moved++
		for _, after := range c.ring[next.cell] {
			if after >= 0 && c.part[after] == from {
				heap.Push(&near, reach{cell: int(after), d: c.dist(to, int(after))})
			}
		}
	}
	return moved
}

func (c *cutting) path(from, to int) []int {
	n := len(c.size)
	touch := make([]bool, n*n)
	for cell, k := range c.part {
		for _, next := range c.ring[cell] {
			if next >= 0 && c.part[next] != k {
				touch[k*n+c.part[next]] = true
			}
		}
	}
	before := make([]int, n)
	for k := range before {
		before[k] = -1
	}
	before[from] = from
	queue := []int{from}
	for at := 0; at < len(queue); at++ {
		for next := range n {
			if touch[queue[at]*n+next] && before[next] < 0 {
				before[next] = queue[at]
				queue = append(queue, next)
			}
		}
	}
	if before[to] < 0 {
		return nil
	}
	path := []int{to}
	for path[0] != from {
		path = append([]int{before[path[0]]}, path...)
	}
	return path
}

// give moves to part to the cell of part from nearest to's seed: one that touches to when touching, and one whose
// loss leaves from in one piece when there is such a cell.
func (c *cutting) give(from, to int, touching bool) {
	best, bestD, bestWhole := -1, math.Inf(1), false
	for cell, k := range c.part {
		if k != from || (touching && !c.touches(cell, to)) {
			continue
		}
		whole := c.leavesWhole(cell)
		d := c.dist(to, cell)
		if math.IsInf(c.seeds[to].x, 1) {
			d = 0
		}
		if best < 0 || (whole && !bestWhole) || (whole == bestWhole && d < bestD) {
			best, bestD, bestWhole = cell, d, whole
		}
	}
	c.take(best, to)
}

func (c *cutting) touches(cell, k int) bool {
	for _, next := range c.ring[cell] {
		if next >= 0 && c.part[next] == k {
			return true
		}
	}
	return false
}

// leavesWhole is true when the cell's own part, round it, is one run: its part stays in one piece without it.
func (c *cutting) leavesWhole(cell int) bool {
	k := c.part[cell]
	runs := 0
	for d := range 6 {
		here, before := c.ring[cell][d], c.ring[cell][(d+5)%6]
		if here >= 0 && c.part[here] == k && (before < 0 || c.part[before] != k) {
			runs++
		}
	}
	return runs <= 1
}

// score is how many pairs of parts touch, and how far the cells are from their part's middle, squared and summed.
func (c *cutting) score() (int, float64) {
	n := len(c.size)
	touch := make([]bool, n*n)
	for cell, k := range c.part {
		for _, next := range c.ring[cell] {
			if next >= 0 && c.part[next] != k {
				touch[k*n+c.part[next]] = true
			}
		}
	}
	borders := 0
	for _, t := range touch {
		if t {
			borders++
		}
	}
	sx, sy := make([]float64, n), make([]float64, n)
	for cell, k := range c.part {
		sx[k] += c.g.Xs[cell]
		sy[k] += c.g.Ys[cell]
	}
	spread := 0.0
	for cell, k := range c.part {
		spread += sq(c.g.Xs[cell]-sx[k]/float64(c.size[k])) + sq(c.g.Ys[cell]-sy[k]/float64(c.size[k]))
	}
	return borders / 2, spread
}

func (c *cutting) middles() []int {
	n := len(c.size)
	sx, sy := make([]float64, n), make([]float64, n)
	for cell, k := range c.part {
		sx[k] += c.g.Xs[cell]
		sy[k] += c.g.Ys[cell]
	}
	middles := make([]int, n)
	bestD := make([]float64, n)
	for k := range middles {
		middles[k] = -1
		bestD[k] = math.Inf(1)
	}
	for cell, k := range c.part {
		x, y := sx[k]/float64(c.size[k]), sy[k]/float64(c.size[k])
		if d := sq(c.g.Xs[cell]-x) + sq(c.g.Ys[cell]-y); d < bestD[k] {
			middles[k], bestD[k] = cell, d
		}
	}
	return middles
}

type reach struct {
	cell int
	d    float64
}

// reaches pops the nearest cell first.
type reaches []reach

func (r reaches) Len() int { return len(r) }

func (r reaches) Less(i, j int) bool {
	if r[i].d != r[j].d {
		return r[i].d < r[j].d
	}
	return r[i].cell < r[j].cell
}

func (r reaches) Swap(i, j int) { r[i], r[j] = r[j], r[i] }

func (r *reaches) Push(x any) { *r = append(*r, x.(reach)) } //nolint:forcetypeassert // the heap holds reaches alone.

func (r *reaches) Pop() any {
	old := *r
	last := old[len(old)-1]
	*r = old[:len(old)-1]
	return last
}
