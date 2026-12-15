package loops

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAHeadAimedIntoACornerFollowsTheWallOut(t *testing.T) {
	for _, corner := range []float64{math.Pi / 4, 3 * math.Pi / 4, -3 * math.Pi / 4, -math.Pi / 4} {
		b := battle(t, []int{0, 1}, 7)
		benched(b.pilots[1])
		p := b.pilots[0]
		for c := range b.owner {
			b.owner[c] = 1
		}
		flyAlone(b, 0, corner, 8)
		x, y := p.X, p.Y
		flyAlone(b, 0, corner, 3)
		t.Logf("corner %.2f: from %.1f,%.1f to %.1f,%.1f", corner, x, y, p.X, p.Y)
		assert.True(t, p.Alive)
		assert.Greater(t, math.Hypot(p.X-x, p.Y-y), b.rules.Speed, "corner %.2f", corner)
	}
}
