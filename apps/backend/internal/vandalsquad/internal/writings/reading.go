// A writing is the letters one player painted with one flag, near each other: read glyph by glyph, then held against
// the words no writing may say.
//
// Players paint letters one tile wide on a grid of hexagons, five to fifteen tiles tall, and not always well: an O and
// a D, an I and a 1, an A and an R painted five tiles tall are told apart only so far. So nothing here decides a
// letter. Each glyph has odds for every letter, and a word is read with the odds of its letters (and of the letters
// written for them: "n1gger" is "nigger").
package writings

import (
	"math"
	"slices"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/drawings"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
)

// A writing reads as a word from this confidence on: the five slurs the patrol would have read from 2026-11-18 to
// 2026-11-30 read 0.32 to 0.99, and four of the 97,359 other writings 0.30 to 0.39.
const MinConfidence = 0.3

const (
	// Past this, a glyph is a stretch of conquest, not a letter.
	largestLetter = 150
	// The most glyphs read in one writing.
	mostGlyphs = 60
	// A glyph this wide for its line's height may be letters that touch.
	wide      = 0.8
	leastCut  = 6
	leastSide = 3
	cutStep   = 0.5
	cutMargin = 0.3
	cutGain   = 0.1
)

type Reading struct {
	Word       string
	Confidence float64
	// The letter each glyph reads best as, its lines apart: what the squad saw.
	Text string
}

type Reader struct {
	letters letters.Reader
	words   []word
}

func NewReader(letterReader letters.Reader, words []string) Reader {
	return Reader{letters: letterReader, words: wordsOf(words)}
}

// The word the writing says most surely, if it says one at MinConfidence or more.
func (r Reader) ReadingOf(writing drawings.Drawing) (Reading, bool) {
	points, ok := pointsOf(writing)
	if !ok {
		return Reading{}, false
	}
	links := writing.Links()
	var glyphs []ways
	var text []string
	for _, l := range layout(piecesOf(links), points) {
		var row strings.Builder
		for _, g := range l.glyphs {
			if blob(g.tiles, links) {
				glyphs = append(glyphs, ways{{letters.Reading{}}})
				row.WriteRune('#')
				continue
			}
			read := r.readingsOf(g.tiles, points, l.height())
			glyphs = append(glyphs, read)
			for _, reading := range read.likeliest() {
				letter, _ := reading.Best()
				row.WriteRune(letter)
			}
			if len(glyphs) > mostGlyphs {
				return Reading{}, false
			}
		}
		text = append(text, row.String())
	}

	best := Reading{Text: strings.Join(text, " / ")}
	for _, w := range r.words {
		if confidence := w.confidence(glyphs); confidence > best.Confidence {
			best.Word, best.Confidence = w.listed, confidence
		}
	}
	return best, best.Confidence >= MinConfidence
}

// The writing as the globe shows it from above its middle, in tiles: the median step between two neighbours is one.
func pointsOf(writing drawings.Drawing) ([]letters.Point, bool) {
	flats := writing.Flats()
	var steps []float64
	for i, links := range writing.Links() {
		for _, j := range links {
			if j > i {
				steps = append(steps, math.Hypot(flats[i].X-flats[j].X, flats[i].Y-flats[j].Y))
			}
		}
	}
	if len(steps) == 0 {
		return nil, false
	}
	slices.Sort(steps)
	step := steps[len(steps)/2]
	if step <= 0 {
		return nil, false
	}
	points := make([]letters.Point, len(flats))
	for i, flat := range flats {
		points[i] = letters.Point{X: flat.X / step, Y: flat.Y / step}
	}
	return points, true
}

// A glyph with this share of its tiles having five or six neighbours in it is conquest, not a letter: no word reads
// through it. 90% of the 162 letters read on the map in the season to 2026-11-30 had none, 98% at most a fifth; 85%
// of the writings that read as a word they did not say had such a glyph.
const thickest = 0.2

func blob(tiles []int, links [][]int) bool {
	in := cpcolls.NewSet(tiles...)
	thick := 0
	for _, t := range tiles {
		neighbours := 0
		for _, n := range links[t] {
			if in.Contains(n) {
				neighbours++
			}
		}
		if neighbours >= 5 {
			thick++
		}
	}
	return float64(thick) > thickest*float64(len(tiles))
}

// The tiles that touch each other, by their place in the writing.
func piecesOf(links [][]int) [][]int {
	seen := make([]bool, len(links))
	var pieces [][]int
	for start := range links {
		if seen[start] {
			continue
		}
		seen[start] = true
		piece := []int{start}
		for next := 0; next < len(piece); next++ {
			for _, neighbour := range links[piece[next]] {
				if !seen[neighbour] {
					seen[neighbour] = true
					piece = append(piece, neighbour)
				}
			}
		}
		pieces = append(pieces, piece)
	}
	return pieces
}

func at(points []letters.Point, tiles []int) []letters.Point {
	out := make([]letters.Point, len(tiles))
	for i, t := range tiles {
		out[i] = points[t]
	}
	return out
}

// The ways a glyph reads: whole, and when it is wide for its line, cut upright where both sides read best, in two
// and in three: letters painted touching.
type ways [][]letters.Reading

func (r Reader) readingsOf(tiles []int, points []letters.Point, lineHeight float64) ways {
	whole := []letters.Reading{r.letters.Read(at(points, tiles))}
	left, right, ok := r.bestCut(tiles, points, lineHeight)
	if !ok {
		return ways{whole}
	}
	two := []letters.Reading{r.letters.Read(at(points, left)), r.letters.Read(at(points, right))}
	read := ways{whole, two}
	if l, rr, ok := r.bestCut(left, points, lineHeight); ok {
		read = append(read, []letters.Reading{r.letters.Read(at(points, l)), r.letters.Read(at(points, rr)), two[1]})
	}
	if l, rr, ok := r.bestCut(right, points, lineHeight); ok {
		read = append(read, []letters.Reading{two[0], r.letters.Read(at(points, l)), r.letters.Read(at(points, rr))})
	}
	return read
}

// The upright cut of a wide glyph whose two sides read most surely, the less sure side counting.
func (r Reader) bestCut(tiles []int, points []letters.Point, lineHeight float64) (left, right []int, ok bool) {
	g := glyphOf(tiles, points)
	if g.width() < wide*lineHeight || len(tiles) < leastCut {
		return nil, nil, false
	}
	best := 0.0
	for c := g.minX + cutMargin*g.width(); c <= g.maxX-cutMargin*g.width()+1e-9; c += cutStep {
		var l, rr []int
		for _, t := range tiles {
			if points[t].X < c {
				l = append(l, t)
			} else {
				rr = append(rr, t)
			}
		}
		if len(l) < leastSide || len(rr) < leastSide {
			continue
		}
		_, oddsL := r.letters.Read(at(points, l)).Best()
		_, oddsR := r.letters.Read(at(points, rr)).Best()
		if worse := min(oddsL, oddsR); worse > best {
			best, left, right = worse, l, rr
		}
	}
	return left, right, left != nil
}

// The way the glyph reads most surely by itself, a cut only when each of its sides reads surer than the whole: what
// the squad shows it read.
func (g ways) likeliest() []letters.Reading {
	best, sure := g[0], 0.0
	_, sure = g[0][0].Best()
	for _, way := range g[1:] {
		worst := 1.0
		for _, reading := range way {
			_, odds := reading.Best()
			worst = min(worst, odds)
		}
		if worst > sure+cutGain {
			best, sure = way, worst
		}
	}
	return best
}
