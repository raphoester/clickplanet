package flags

import (
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
)

// Each country gets an arc of the same circle. Shuffle both the countries
// round it and the pilots inside each arc, then aim everyone at the hook.
func (b *Battle) spawn() {
	hook, radius := opening(b.field)
	b.state.Hook = hook
	groups := make([][]int, len(b.state.Scores))
	for _, i := range b.order {
		team := b.teams[i]
		groups[team] = append(groups[team], i)
	}
	rotation := b.random.Float64() * 2 * math.Pi
	arc := 2 * math.Pi / float64(len(groups))
	for k, team := range b.random.Perm(len(groups)) {
		group := groups[team]
		gap := math.Min(2/radius, arc/float64(len(group)+1))
		for seat, i := range group {
			bearing := rotation + arc*float64(k) + (float64(seat)-float64(len(group)-1)/2)*gap
			x, y := hook.X+radius*math.Cos(bearing), hook.Y+radius*math.Sin(bearing)
			heading := math.Atan2(hook.Y-y, hook.X-x)
			b.state.Pilots[i] = Pilot{X: x, Y: y, Heading: heading, Want: heading}
		}
	}
}

// Loop's depth deliberately ignores lakes. For the race to the hook every
// shore matters: flood inwards from all missing neighbours on the main piece.
func opening(f *loops.Field) (Point, float64) {
	depth := make([]int, f.Count())
	queue := make([]int, 0, f.Count())
	for c, inside := range f.Piece {
		if inside && f.First[c+1]-f.First[c] < 6 {
			queue = append(queue, c)
		} else {
			depth[c] = -1
		}
	}
	for i := 0; i < len(queue); i++ {
		c := queue[i]
		for _, n := range f.Neighbours[f.First[c]:f.First[c+1]] {
			if depth[n] < 0 {
				depth[n] = depth[c] + 1
				queue = append(queue, int(n))
			}
		}
	}
	// A ring of hexes adds at least sqrt(3)/2 tiles of clearance.
	// Prefer a central clearing, but put extra weight on the first seven
	// tiles so a narrow isthmus at the centroid doesn't decide the race.
	x, y := f.Centroid()
	target := 0.3 * math.Sqrt(float64(len(queue)))
	best, radius, value := 0, 0.0, math.Inf(-1)
	for _, c := range queue {
		r := math.Min(target, 0.25+float64(depth[c])*math.Sqrt(3)/2)
		if v := r - 2*math.Max(0, 7-r) - 0.5*f.Distance(c, x, y); v > value {
			best, radius, value = c, r, v
		}
	}
	return Point{f.Xs[best], f.Ys[best]}, radius
}
