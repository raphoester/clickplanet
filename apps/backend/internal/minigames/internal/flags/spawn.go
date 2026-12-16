package flags

import (
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
)

// Shuffle the pilots within each country, then deal them around the sites.
// Continuing where the last country stopped balances both country sizes
// and overall pilot counts to within one seat at each opening.
func (b *Battle) spawn() {
	sites := openings(b.field, len(b.flags))
	groups := make([][]int, len(b.state.Scores))
	for _, i := range b.order {
		team := b.teams[i]
		groups[team] = append(groups[team], i)
	}
	rotation := b.random.Float64() * 2 * math.Pi
	countries := b.random.Perm(len(groups))
	if len(sites) == 1 {
		b.state.Hook = sites[0].hook
		b.arcs(sites[0], rotation, countries, groups)
		return
	}
	seats := make([][][]int, len(sites))
	for i := range seats {
		seats[i] = make([][]int, len(groups))
	}
	order := b.random.Perm(len(sites))
	next := 0
	for _, team := range countries {
		for _, pilot := range groups[team] {
			at := order[next]
			seats[at][team] = append(seats[at][team], pilot)
			next = (next + 1) % len(sites)
		}
	}
	for i, site := range sites {
		b.flags[i].Hook = site.hook
		b.arcs(site, b.random.Float64()*2*math.Pi, countries, seats[i])
	}
}

// Every country present gets an equal arc. Everyone starts equidistant
// from their own ring, aimed at the hook.
func (b *Battle) arcs(site opening, rotation float64, countries []int, groups [][]int) {
	n := 0
	for _, group := range groups {
		if len(group) > 0 {
			n++
		}
	}
	hook, radius := site.hook, site.radius
	arc := 2 * math.Pi / float64(n)
	k := 0
	for _, team := range countries {
		group := groups[team]
		if len(group) == 0 {
			continue
		}
		gap := math.Min(2/radius, arc/float64(len(group)+1))
		for seat, i := range group {
			bearing := rotation + arc*float64(k) + (float64(seat)-float64(len(group)-1)/2)*gap
			x, y := hook.X+radius*math.Cos(bearing), hook.Y+radius*math.Sin(bearing)
			heading := math.Atan2(hook.Y-y, hook.X-x)
			b.state.Pilots[i] = Pilot{X: x, Y: y, Heading: heading, Want: heading}
		}
		k++
	}
}

type opening struct {
	hook   Point
	radius float64
}

// Loop's depth deliberately ignores lakes. For the race to the hook every
// shore matters: flood inwards from all missing neighbours on the main piece.
func openings(f *loops.Field, count int) []opening {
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
	x, y := f.Centroid()
	target := 0.3 * math.Sqrt(float64(len(queue))/float64(count))
	sites := make([]opening, count)
	for i := range sites {
		best := math.Inf(-1)
		for _, c := range queue {
			r := math.Min(target, 0.25+float64(depth[c])*math.Sqrt(3)/2)
			point := Point{f.Xs[c], f.Ys[c]}
			// A single race prefers the central clearing as before. Multiple
			// races start in the deepest clearing, then trade some depth for
			// separation from the nearest hook already placed.
			value := r - 2*math.Max(0, 7-r) - 0.5*f.Distance(c, x, y)
			if count > 1 {
				value = 2.5 * float64(depth[c])
				for _, other := range sites[:i] {
					value = math.Min(value, math.Sqrt(distance2(point, other.hook)))
				}
			}
			if value > best {
				sites[i], best = opening{hook: point, radius: r}, value
			}
		}
	}
	for i := range sites {
		for j := range sites[:i] {
			limit := 0.42 * math.Sqrt(distance2(sites[i].hook, sites[j].hook))
			sites[i].radius = min(sites[i].radius, limit)
			sites[j].radius = min(sites[j].radius, limit)
		}
	}
	return sites
}
