package handwriting_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters"
	"github.com/raphoester/clickplanet.lol-backend/internal/vandalsquad/internal/letters/handwriting"
)

func TestEveryClassIsDrawnOnAHexGridOneTileApart(t *testing.T) {
	glyphs, err := handwriting.GlyphsOf([][]byte{goregular.TTF})
	require.NoError(t, err)
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a fixed draw, not a secret.
	for class := range len(letters.Classes) {
		for range 20 {
			points := glyphs.Draw(r, class)
			require.NotEmpty(t, points, string(letters.Classes[class]))
			nearest := math.Inf(1)
			for i, a := range points {
				for _, b := range points[i+1:] {
					nearest = min(nearest, math.Hypot(a.X-b.X, a.Y-b.Y))
				}
			}
			if len(points) > 1 {
				assert.InDelta(t, 1, nearest, 1e-9, "two tiles of a letter are a hex grid's step apart at least")
			}
		}
	}
}

func TestAPaintedLetterHeldOutIsNeverTaught(t *testing.T) {
	glyphs, err := handwriting.GlyphsOf([][]byte{goregular.TTF})
	require.NoError(t, err)
	held := letters.Sample{Class: 0, Held: true, Points: []letters.Point{{X: 100, Y: 100}, {X: 101, Y: 100}}}
	taught := glyphs.WithPainted([]letters.Sample{held})
	r := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // a fixed draw, not a secret.
	for range 200 {
		for _, p := range taught.Draw(r, 0) {
			assert.Less(t, math.Abs(p.X), 50.0)
		}
	}
}
