package guard_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManualDefenceDuringATapBurst(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		taps, retakes, baseMS int
		duration              time.Duration
		first, second         string
	}{
		{"defence first", 132, 94, 260, 53 * time.Second, "defender suspect", "metronome suspect"},
		{"cadence first", 128, 77, 130, 35 * time.Second, "metronome suspect", "defender suspect"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newStack(t, withTheBoundsOfOctober9, productionRetakes)
			s.signIn("player", "rival")
			//nolint:gosec // seeded test PRNG
			r := rand.New(rand.NewPCG(42, 17))
			tiles := r.Perm(tc.taps)
			// The rival takes part of the front. Approach the lost tiles from either end.
			for _, id := range tiles[:tc.retakes] {
				tile := uint32(150000 + id)
				s.owner[tile] = "FR"
				s.clock.Advance(byHand(r))
				require.False(t, s.clickAs(rivalLine, "rival", tile, "ES"))
			}
			if tc.first == "metronome suspect" {
				slices.Reverse(tiles)
			}

			s.clock.Advance(6 * time.Second)
			start := s.clock.Now()
			for i, id := range tiles {
				if i > 0 {
					gap := tc.baseMS + r.IntN(200)
					if i%20 == 0 {
						gap += 600 + r.IntN(600)
					}
					s.clock.Advance(time.Duration(gap) * time.Millisecond)
				}
				require.False(t, s.clickAs("phone", "player", uint32(150000+id), "FR"))
			}
			assert.Equal(t, []string{tc.first, tc.second}, s.rises)
			assert.Empty(t, s.reports)
			exam := s.examine("phone", "player")
			assert.Contains(t, exam.Readings[2].Evidence, fmt.Sprintf("cadence clicks=%d", tc.taps))
			assert.Contains(t, exam.Readings[3].Evidence, fmt.Sprintf("defence clicks=%d retakes=%d", tc.taps, tc.retakes))
			assert.Equal(t, 1, exam.Suspects)
			assert.False(t, exam.Guilty)
			assert.InDelta(t, tc.duration.Seconds(), s.clock.Now().Sub(start).Seconds(), 1)
		})
	}
}
