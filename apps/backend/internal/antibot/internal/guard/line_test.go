package guard_test

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/detect"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/guard"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
)

func TestPaintingAlongRowsAndWalkingAcrossRows(t *testing.T) {
	earth, err := embedded.Shipped("earth-2")
	require.NoError(t, err)
	g := earth.Geography()
	s := newStack(t)
	defer func() { s.stop() }()
	s.signIn("painter", "coast", "walker")

	//nolint:gosec // seeded test PRNG
	r := rand.New(rand.NewPCG(12, 28))
	click := func(who string, tile uint32) bool {
		t.Helper()
		s.clock.Advance(byHand(r))
		at, ok := g.Position(tile)
		require.True(t, ok)
		return s.clickOn(who, who, tile, guard.Point(at), "gm")
	}

	// The last 200 steps included a jump to the coast and a skip over a tile already held.
	for _, tile := range []uint32{459096, 459093, 459210, 459133, 459091, 459171, 459090, 459132, 459283} {
		require.False(t, click("painter", tile))
	}
	s.clock.Advance(84 * time.Second)
	for tile := uint32(840444); tile >= 840252; tile-- {
		if tile == 840382 {
			continue
		}
		if tile == 840337 || tile == 840300 {
			s.clock.Advance(19 * time.Second)
		}
		require.False(t, click("painter", tile))
	}
	require.Empty(t, s.reports)
	reading := s.examine("painter", "painter").Readings[1]
	assert.Equal(t, "sequencer", reading.Watchdog)
	assert.Equal(t, "suspect", reading.Level)
	assert.Contains(t, reading.Evidence, "share=0.95")

	// This row crosses one cell of water. Its land ids are consecutive even across the gap.
	require.NotContains(t, g.Neighbours(135215), uint32(135214))
	for tile := uint32(135115); tile <= 135315; tile++ {
		require.False(t, click("coast", tile), "tile %d", tile)
	}
	assert.Equal(t, "suspect", s.examine("coast", "coast").Readings[1].Level)

	// The same pace, but the ids wrap to the far end of another row.
	require.NotContains(t, g.Neighbours(840445), uint32(840444))
	for tile := uint32(840350); tile < 840550; tile++ {
		require.False(t, click("walker", tile))
		if tile == 840460 {
			s.restart(20 * time.Second)
		}
	}
	require.True(t, click("walker", 840550))
	assert.Equal(t, detect.Certain, s.verdicts("walker")["sequencer"])
	require.Empty(t, s.errors)
}
