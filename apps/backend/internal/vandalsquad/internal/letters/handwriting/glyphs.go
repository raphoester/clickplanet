package handwriting

import (
	"errors"
	"fmt"
	"image"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
)

const (
	// A stroke glyph is drawn this tall, then thinned to its middle line.
	strokeSize = 96
	// The cap height a stroke glyph's points are measured in.
	capUnits = 21.0
)

// The pixel letters, by the height of their capitals.
var bitmapCaps = []int{5, 6, 7, 8, 9}

var ErrNoGlyph = errors.New("no font draws the letter")

// A letter as a font draws it: points along its strokes, in capUnits to its capital's height, or the pixels of a
// font drawn a few pixels tall, one unit apart.
type glyph struct {
	points []letters.Point
	pixels bool
}

// Every font's glyphs of every class of letters.Classes.
type Glyphs struct {
	strokes [][]glyph
	bitmaps [][]glyph
	painted [][]glyph
}

// The letters players painted on the map, those not held out, taught beside the fonts'.
func (g Glyphs) WithPainted(samples []letters.Sample) Glyphs {
	g.painted = make([][]glyph, len(letters.Classes))
	for _, s := range samples {
		if !s.Held {
			g.painted[s.Class] = append(g.painted[s.Class], glyph{points: s.Points})
		}
	}
	return g
}

func GlyphsOf(fonts [][]byte) (Glyphs, error) {
	g := Glyphs{strokes: make([][]glyph, len(letters.Classes)), bitmaps: make([][]glyph, len(letters.Classes))}
	for i, raw := range fonts {
		parsed, err := opentype.Parse(raw)
		if err != nil {
			return Glyphs{}, fmt.Errorf("failed to read font %d: %w", i, err)
		}
		if err := g.add(parsed); err != nil {
			return Glyphs{}, fmt.Errorf("failed to draw font %d: %w", i, err)
		}
	}
	for class, strokes := range g.strokes {
		if len(strokes) == 0 {
			return Glyphs{}, fmt.Errorf("%w: %q", ErrNoGlyph, letters.Classes[class])
		}
	}
	return g, nil
}

func (g Glyphs) add(parsed *opentype.Font) error {
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: strokeSize, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return fmt.Errorf("failed to size the font: %w", err)
	}
	capHeight := capOf(face, strokeSize)
	for class, letter := range letters.Classes {
		ink, originX, baseline := inkOf(face, string(letter), strokeSize)
		points := pointsOf(thin(ink), originX, baseline)
		if len(points) > 3 && capHeight > 0 {
			for i := range points {
				points[i] = letters.Point{X: points[i].X / capHeight * capUnits, Y: points[i].Y / capHeight * capUnits}
			}
			g.strokes[class] = append(g.strokes[class], glyph{points: points})
		}
	}
	for _, height := range bitmapCaps {
		face, size, err := faceOfCap(parsed, height)
		if err != nil {
			return err
		}
		for class, letter := range letters.Classes {
			ink, originX, baseline := inkOf(face, string(letter), size)
			if points := pointsOf(ink, originX, baseline); len(points) > 1 {
				g.bitmaps[class] = append(g.bitmaps[class], glyph{points: points, pixels: true})
			}
		}
	}
	return nil
}

// The smallest size whose capital H is at least that many pixels tall.
func faceOfCap(parsed *opentype.Font, height int) (font.Face, int, error) {
	for size := height; size < height*4; size++ {
		face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return nil, 0, fmt.Errorf("failed to size the font: %w", err)
		}
		if capOf(face, size) >= float64(height) {
			return face, size, nil
		}
	}
	return nil, 0, fmt.Errorf("%w: no size %d pixels tall", ErrNoGlyph, height)
}

func capOf(face font.Face, size int) float64 {
	ink, _, baseline := inkOf(face, "H", size)
	for y := range ink {
		for _, on := range ink[y] {
			if on {
				return float64(baseline - y)
			}
		}
	}
	return 0
}

// The letter's pixels inked at least half, drawn with its baseline at baseline and its pen at originX.
func inkOf(face font.Face, text string, size int) (ink [][]bool, originX, baseline int) {
	width := size * 4
	originX, baseline = size, size*2
	canvas := image.NewAlpha(image.Rect(0, 0, width, width))
	draw.Draw(canvas, canvas.Bounds(), image.Transparent, image.Point{}, draw.Src)
	drawer := font.Drawer{Dst: canvas, Src: image.Opaque, Face: face, Dot: fixed.P(originX, baseline)}
	drawer.DrawString(text)
	ink = make([][]bool, width)
	for y := range width {
		ink[y] = make([]bool, width)
		for x := range width {
			ink[y][x] = canvas.AlphaAt(x, y).A >= 128
		}
	}
	return ink, originX, baseline
}

func pointsOf(ink [][]bool, originX, baseline int) []letters.Point {
	var points []letters.Point
	for y, row := range ink {
		for x, on := range row {
			if on {
				points = append(points, letters.Point{X: float64(x - originX), Y: float64(baseline - y)})
			}
		}
	}
	return points
}
