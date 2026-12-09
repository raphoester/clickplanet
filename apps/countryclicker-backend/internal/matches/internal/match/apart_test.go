package match_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func nearestCapital(g *ground.Ground, m *match.Match, nation int) int {
	nations := m.Snapshot().Nations
	steps := g.StepsFrom(nations[nation].Capital)
	nearest := int(ground.Unwalked)
	for i, other := range nations {
		if i != nation {
			nearest = min(nearest, int(steps[other.Capital-1]))
		}
	}
	return nearest
}

func closestPair(g *ground.Ground, m *match.Match) int {
	closest := int(ground.Unwalked)
	for nation := range m.Snapshot().Nations {
		closest = min(closest, nearestCapital(g, m, nation))
	}
	return closest
}

func shareUnder[N int | float64](sorted []N, limit N) float64 {
	at, _ := slices.BinarySearch(sorted, limit)
	return 100 * float64(at) / float64(len(sorted))
}

type drawn struct {
	guestSteps, pairSteps []int
	guestKm, farthestKm   []float64
}

func drawFor(t *testing.T, g *ground.Ground, r rules.Rules, seeds uint64) drawn {
	t.Helper()
	var all drawn
	for _, flag := range g.Flags() {
		for seed := range seeds {
			m := startedFor(t, g, r, seed, flag)

			nations := m.Snapshot().Nations
			require.Len(t, nations, r.Nations(), "%s on %s, seed %d", flag, g.Name(), seed)
			farthest := 0.0
			for _, bot := range nations[1:] {
				farthest = max(farthest, g.Apart(nations[0].Capital, bot.Capital))
			}
			all.guestSteps = append(all.guestSteps, nearestCapital(g, m, 0))
			all.pairSteps = append(all.pairSteps, closestPair(g, m))
			all.guestKm = append(all.guestKm, nearestKm(g, nations[0].Capital, nations[1:]))
			all.farthestKm = append(all.farthestKm, farthest)
		}
	}
	slices.Sort(all.guestSteps)
	slices.Sort(all.pairSteps)
	slices.Sort(all.guestKm)
	slices.Sort(all.farthestKm)
	return all
}

func TestTheDrawKeepsCapitalsApart(t *testing.T) {
	const apart, seeds = 6, 3
	for _, size := range []rules.Size{rules.Tiny, rules.Medium} {
		g := sizedGround(t, size)
		for _, nations := range []int{2, 3, 4} {
			for _, kept := range []int{rules.MinCapitalsApart, apart} {
				r := shapedRules(size, 3*nations, 3)
				r.CapitalsApart = kept

				all := drawFor(t, g, r, seeds)

				near := float64(r.NearKm) + 1
				t.Logf("%s, %d nations, capitals %d apart, %d rooms: the guest's nearest enemy capital under %d steps "+
					"in %.1f%%, 3 or less in %.1f%%, 2 or less in %.1f%%, median %d steps; a pair under %d in %.1f%%; "+
					"the guest's nearest enemy out of near in %.1f%%, a bot's nation out of near in %.1f%%, the "+
					"farthest's median %.0f km",
					g.Name(), nations, kept, len(all.guestSteps), apart, shareUnder(all.guestSteps, apart),
					shareUnder(all.guestSteps, 4), shareUnder(all.guestSteps, 3), all.guestSteps[len(all.guestSteps)/2],
					apart, shareUnder(all.pairSteps, apart), 100-shareUnder(all.guestKm, near),
					100-shareUnder(all.farthestKm, near), all.farthestKm[len(all.farthestKm)/2])
				if kept == apart {
					assert.GreaterOrEqual(t, all.pairSteps[0], apart, "%s, %d nations", g.Name(), nations)
				}
			}
		}
	}
}

func TestTheDrawComesNearerWhenNoFlagIsFarEnough(t *testing.T) {
	g := boardGround(t)
	r := shapedRules(rules.Medium, 12, 3)
	r.CapitalsApart = int(ground.Unwalked) + 1

	m := startedFor(t, g, r, 1, "fr")

	require.Len(t, m.Snapshot().Nations, 4)
	assert.GreaterOrEqual(t, closestPair(g, m), rules.MinCapitalsApart)
}

func TestAGuestJoinsNearerThanTheDrawKeepsCapitals(t *testing.T) {
	g := boardGround(t)
	r := shapedRules(rules.Medium, 12, 3)
	paris, _ := g.Capital("fr")
	brussels, _ := g.Capital("be")
	require.Less(t, int(g.StepsFrom(paris)[brussels-1]), r.CapitalsApart)

	m := startedFor(t, g, r, 1, "fr", "be")

	nations := m.Snapshot().Nations
	require.Len(t, nations, 4)
	assert.Equal(t, []string{"fr", "be"}, flagsOf(m.Snapshot())[:2])
	for bot := 2; bot < len(nations); bot++ {
		assert.GreaterOrEqual(t, nearestCapital(g, m, bot), r.CapitalsApart, "%s", nations[bot].Flag)
	}
}
