package handwriting

import (
	"math"
	"math/rand/v2"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
)

const (
	bitmapShare  = 0.45
	paintedShare = 0.3
)

// One letter of a class, as a player paints it: a font's letter, sized, slanted and shaken a little, on a hex grid
// turned any way, one tile per step of its strokes.
func (g Glyphs) Draw(r *rand.Rand, class int) []letters.Point {
	if len(g.painted) > 0 && len(g.painted[class]) > 0 && r.Float64() < paintedShare {
		return repaint(r, g.painted[class][r.IntN(len(g.painted[class]))].points)
	}
	if bitmaps := g.bitmaps[class]; len(bitmaps) > 0 && r.Float64() < bitmapShare {
		return paintPixels(r, bitmaps[r.IntN(len(bitmaps))].points)
	}
	strokes := g.strokes[class]
	return paintStrokes(r, strokes[r.IntN(len(strokes))].points)
}

func uniform(r *rand.Rand, from, to float64) float64 {
	return from + r.Float64()*(to-from)
}

func paintStrokes(r *rand.Rand, points []letters.Point) []letters.Point {
	height := uniform(r, 4.5, 14)
	scaleY := height / capUnits
	scaleX := scaleY * uniform(r, 0.75, 1.35)
	shear := 0.0
	if r.Float64() < 0.4 {
		shear = uniform(r, -0.35, 0.35)
	}
	turn := uniform(r, -12, 12) * math.Pi / 180
	shaken := points
	if r.Float64() < 0.6 {
		shaken = shake(r, points)
	}
	moved := make([]letters.Point, len(shaken))
	for i, p := range shaken {
		moved[i] = rotate(letters.Point{X: p.X*scaleX + p.Y*scaleY*shear, Y: p.Y * scaleY}, turn)
	}
	return dropSome(r, snap(r, moved, r.Float64() < 0.25), 0.5)
}

// A hand's wobble: each point pushed by slow waves across the letter.
func shake(r *rand.Rand, points []letters.Point) []letters.Point {
	amplitude := uniform(r, 0, 1.2)
	k0, k1 := uniform(r, 0.15, 0.4), uniform(r, 0.15, 0.4)
	var phase [4]float64
	for i := range phase {
		phase[i] = uniform(r, 0, 6.3)
	}
	out := make([]letters.Point, len(points))
	for i, p := range points {
		out[i] = letters.Point{
			X: p.X + amplitude*(math.Sin(k0*p.Y+phase[0])+math.Sin(k1*p.X+phase[1])),
			Y: p.Y + amplitude*(math.Sin(k1*p.X+phase[2])+math.Sin(k0*p.Y+phase[3])),
		}
	}
	return out
}

func paintPixels(r *rand.Rand, pixels []letters.Point) []letters.Point {
	scale := uniform(r, 0.95, 1.25)
	scaleX, scaleY := scale*uniform(r, 0.85, 1.2), scale
	turn := uniform(r, -10, 10) * math.Pi / 180
	joined := join(pixels)
	moved := make([]letters.Point, len(joined))
	for i, p := range joined {
		moved[i] = rotate(letters.Point{X: p.X * scaleX, Y: p.Y * scaleY}, turn)
	}
	return dropSome(r, snap(r, moved, false), 0.4)
}

// The pixels with the steps between each and its eight neighbours, so the hex grid gets a path with no gap.
func join(pixels []letters.Point) []letters.Point {
	type at struct{ x, y int }
	on := cpcolls.NewSetWithCapacity[at](len(pixels))
	for _, p := range pixels {
		on.Add(at{int(p.X), int(p.Y)})
	}
	out := append([]letters.Point{}, pixels...)
	for _, p := range pixels {
		for _, d := range [4]at{{1, 0}, {0, 1}, {1, 1}, {1, -1}} {
			if !on.Contains(at{int(p.X) + d.x, int(p.Y) + d.y}) {
				continue
			}
			for k := 1; k <= 4; k++ {
				t := float64(k) / 5
				out = append(out, letters.Point{X: p.X + t*float64(d.x), Y: p.Y + t*float64(d.y)})
			}
		}
	}
	return out
}

func rotate(p letters.Point, angle float64) letters.Point {
	sin, cos := math.Sincos(angle)
	return letters.Point{X: p.X*cos - p.Y*sin, Y: p.X*sin + p.Y*cos}
}

// Each point's nearest tile of a hex grid turned and moved at random, once; thick adds the second nearest when it is
// close too.
func snap(r *rand.Rand, points []letters.Point, thick bool) []letters.Point {
	turn := uniform(r, 0, math.Pi/3)
	a := rotate(letters.Point{X: 1}, turn)
	b := rotate(letters.Point{X: 0.5, Y: math.Sqrt(3) / 2}, turn)
	off := letters.Point{X: r.Float64(), Y: r.Float64()}
	det := a.X*b.Y - b.X*a.Y
	type tile struct{ i, j int }
	centre := func(t tile) letters.Point {
		return letters.Point{X: float64(t.i)*a.X + float64(t.j)*b.X + off.X, Y: float64(t.i)*a.Y + float64(t.j)*b.Y + off.Y}
	}
	seen := cpcolls.NewSet[tile]()
	var out []letters.Point
	keep := func(t tile) {
		if !seen.Contains(t) {
			seen.Add(t)
			out = append(out, centre(t))
		}
	}
	for _, p := range points {
		dx, dy := p.X-off.X, p.Y-off.Y
		i0 := int(math.Floor((dx*b.Y - dy*b.X) / det))
		j0 := int(math.Floor((a.X*dy - a.Y*dx) / det))
		best, second := tile{}, tile{}
		bestD, secondD := math.Inf(1), math.Inf(1)
		for _, d := range [6]tile{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {-1, 1}, {1, -1}} {
			t := tile{i0 + d.i, j0 + d.j}
			c := centre(t)
			dist := math.Hypot(c.X-p.X, c.Y-p.Y)
			switch {
			case dist < bestD:
				second, secondD = best, bestD
				best, bestD = t, dist
			case dist < secondD:
				second, secondD = t, dist
			}
		}
		keep(best)
		if thick && secondD < 0.75 {
			keep(second)
		}
	}
	return out
}

// Now and then a tile a player missed.
func dropSome(r *rand.Rand, tiles []letters.Point, chance float64) []letters.Point {
	if r.Float64() >= chance || len(tiles) <= 6 {
		return tiles
	}
	kept := tiles[:0]
	for _, t := range tiles {
		if r.Float64() > 0.03 {
			kept = append(kept, t)
		}
	}
	return kept
}

// A letter a player painted, turned, stretched and missing a tile now and then, as another player might paint it.
func repaint(r *rand.Rand, points []letters.Point) []letters.Point {
	turn := uniform(r, -8, 8) * math.Pi / 180
	scaleX, scaleY := uniform(r, 0.9, 1.1), uniform(r, 0.9, 1.1)
	out := make([]letters.Point, len(points))
	for i, p := range points {
		out[i] = rotate(letters.Point{X: p.X * scaleX, Y: p.Y * scaleY}, turn)
	}
	return dropSome(r, out, 0.5)
}
