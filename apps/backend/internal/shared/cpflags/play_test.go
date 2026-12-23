package cpflags_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
)

func TestAnEventFlagCanBeShownButNotPledgedAsACountry(t *testing.T) {
	require.False(t, cpflags.Codes{}.CheckCountry("void"))
	require.True(t, cpflags.DisplayCodes{}.CheckCountry("void"))
	require.False(t, cpflags.DisplayCodes{}.CheckCountry("made-up"))
	require.True(t, cpflags.DisplayCodes{}.CheckCountry("fr"))
	require.Equal(t, cpflags.PlayRules{Temporary: true, NoBonuses: true, NoMissions: true, NoStakes: true}, cpflags.RulesFor("void"))
	require.Zero(t, cpflags.RulesFor("fr"))
	require.Zero(t, cpflags.RulesFor("r-k3p9x2ma0b"))
	for _, invalid := range []float64{0, -1, math.Inf(1), math.NaN()} {
		require.InDelta(t, 1, cpflags.PlayRules{RefillMultiplier: invalid}.Refill(), 1e-8)
	}
}
