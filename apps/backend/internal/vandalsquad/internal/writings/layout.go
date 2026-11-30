package writings

import (
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
)

// One letter's tiles, by their place in the writing, and the box around them in tiles.
type glyph struct {
	tiles                  []int
	minX, maxX, minY, maxY float64
}

func (g glyph) width() float64  { return g.maxX - g.minX + 1 }
func (g glyph) height() float64 { return g.maxY - g.minY + 1 }

func glyphOf(tiles []int, points []letters.Point) glyph {
	g := glyph{tiles: tiles, minX: points[tiles[0]].X, maxX: points[tiles[0]].X, minY: points[tiles[0]].Y, maxY: points[tiles[0]].Y}
	for _, t := range tiles {
		g.minX, g.maxX = min(g.minX, points[t].X), max(g.maxX, points[t].X)
		g.minY, g.maxY = min(g.minY, points[t].Y), max(g.maxY, points[t].Y)
	}
	return g
}

func (g glyph) joined(other glyph) glyph {
	return glyph{
		tiles: append(slices.Clone(g.tiles), other.tiles...),
		minX:  min(g.minX, other.minX), maxX: max(g.maxX, other.maxX),
		minY: min(g.minY, other.minY), maxY: max(g.maxY, other.maxY),
	}
}

type line struct {
	minY, maxY float64
	glyphs     []glyph
}

func (l line) height() float64 { return l.maxY - l.minY + 1 }

const (
	// A piece shorter than this is a dot or an accent: it joins the line it is near.
	tallest = 3.0
	// How far above or below a line a dot may sit, in tiles.
	dotGap = 2.5
	// Two pieces as high as each other for half the shorter's height are on one line, and two as wide as each other
	// for half the narrower's width are one letter.
	overlap = 0.5
)

// The writing's pieces as lines of letters, the top line first, each line left to right. A piece that touches nothing
// is a letter; an i's dot or a letter broken in two joins the piece above or below it.
func layout(pieces [][]int, points []letters.Point) []line {
	boxes := make([]glyph, len(pieces))
	for i, piece := range pieces {
		boxes[i] = glyphOf(piece, points)
	}
	slices.SortStableFunc(boxes, func(a, b glyph) int {
		switch {
		case a.height() > b.height():
			return -1
		case a.height() < b.height():
			return 1
		default:
			return 0
		}
	})

	var lines []line
	for _, box := range boxes {
		at := slices.IndexFunc(lines, func(l line) bool {
			shared := min(box.maxY, l.maxY) - max(box.minY, l.minY) + 1
			return shared >= overlap*min(box.height(), l.height())
		})
		if at < 0 && box.height() < tallest && len(lines) > 0 {
			nearest, gap := 0, -1.0
			for i, l := range lines {
				if g := max(l.minY-box.maxY, box.minY-l.maxY, 0); gap < 0 || g < gap {
					nearest, gap = i, g
				}
			}
			if gap <= dotGap {
				at = nearest
			}
		}
		if at < 0 {
			lines = append(lines, line{minY: box.minY, maxY: box.maxY})
			at = len(lines) - 1
		}
		lines[at].glyphs = append(lines[at].glyphs, box)
		if box.height() >= tallest {
			lines[at].minY, lines[at].maxY = min(lines[at].minY, box.minY), max(lines[at].maxY, box.maxY)
		}
	}
	slices.SortStableFunc(lines, func(a, b line) int {
		switch {
		case a.minY+a.maxY > b.minY+b.maxY:
			return -1
		case a.minY+a.maxY < b.minY+b.maxY:
			return 1
		default:
			return 0
		}
	})

	for i := range lines {
		slices.SortStableFunc(lines[i].glyphs, func(a, b glyph) int {
			switch {
			case a.minX < b.minX:
				return -1
			case a.minX > b.minX:
				return 1
			default:
				return 0
			}
		})
		var merged []glyph
		for _, g := range lines[i].glyphs {
			if n := len(merged); n > 0 {
				last := merged[n-1]
				shared := min(g.maxX, last.maxX) - max(g.minX, last.minX) + 1
				if shared >= overlap*min(g.width(), last.width()) {
					merged[n-1] = last.joined(g)
					continue
				}
			}
			merged = append(merged, g)
		}
		lines[i].glyphs = merged
	}
	return lines
}
