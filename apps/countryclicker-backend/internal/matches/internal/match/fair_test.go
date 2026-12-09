package match_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpcolls"
)

func sizedGround(t *testing.T, size rules.Size) *ground.Ground {
	t.Helper()
	name, err := size.Board()
	require.NoError(t, err)
	board, err := cpboards.Named(cpboards.Files(), name)
	require.NoError(t, err)
	g, err := ground.Load(board)
	require.NoError(t, err)
	return g
}

func shapedRules(size rules.Size, seats, perNation int) rules.Rules {
	r := defaultRules()
	r.Size, r.Seats, r.SeatsPerNation = size, seats, perNation
	return r
}

func frontsOf(g *ground.Ground, m *match.Match) []int {
	nations := m.Snapshot().Nations
	capitals := make([]ground.Tile, len(nations))
	for i, nation := range nations {
		capitals[i] = nation.Capital
	}
	return g.Fronts(capitals)
}

func startedFor(t *testing.T, g *ground.Ground, r rules.Rules, seed uint64, flags ...ground.Flag) *match.Match {
	t.Helper()
	m, err := match.New(match.ID(uuid.New()), g, r, host, flags[0], start)
	require.NoError(t, err)
	for i, flag := range flags[1:] {
		guest := match.Player{Guest: "guest-" + string(flag), Name: "Guest " + string(flag)}
		require.NoError(t, m.Join(guest, flag, start), "guest %d", i)
	}
	random := rand.New(rand.NewPCG(seed, seed+1)) //nolint:gosec // nations, not secrets.
	require.True(t, m.Tick(start.Add(time.Minute), random).Started)
	return m
}

func TestAGuestsNationIsNeverMoreSurroundedThanABots(t *testing.T) {
	shapes := []struct{ seats, perNation int }{{16, 4}, {12, 3}, {6, 1}}
	for _, size := range []rules.Size{rules.Medium, rules.Huge} {
		g := sizedGround(t, size)
		for _, shape := range shapes {
			r := shapedRules(size, shape.seats, shape.perNation)
			for _, flag := range g.Flags() {
				for seed := range uint64(3) {
					m := startedFor(t, g, r, seed, flag)

					fronts := frontsOf(g, m)

					require.Len(t, fronts, r.Nations())
					assert.Equal(t, slices.Min(fronts), fronts[0], "%s on %s, %d nations, seed %d: %v fronts %v",
						flag, g.Name(), r.Nations(), seed, flagsOf(m.Snapshot()), fronts)
				}
			}
		}
	}
}

func TestFranceNoLongerStartsBetweenItsEnemies(t *testing.T) {
	g := boardGround(t)
	r := shapedRules(rules.Medium, 16, 4)
	drawn := cpcolls.NewSet[ground.Flag]()
	for seed := range uint64(50) {
		m := startedFor(t, g, r, seed, "fr")

		assert.Equal(t, 1, frontsOf(g, m)[0], "seed %d: %v", seed, flagsOf(m.Snapshot()))
		paris := m.Snapshot().Nations[0].Capital
		for _, nation := range m.Snapshot().Nations[1:] {
			drawn.Add(nation.Flag)
			assert.LessOrEqual(t, g.Apart(paris, nation.Capital), float64(r.NearKm), "seed %d: %s", seed, nation.Flag)
		}
	}
	assert.Greater(t, drawn.Len(), 10, "the draw stays varied")
}

func TestNeitherOfTwoGuestsNationsIsTheMostSurrounded(t *testing.T) {
	g := boardGround(t)
	r := shapedRules(rules.Medium, 16, 4)
	pairs := [][]ground.Flag{{"fr", "de"}, {"de", "fr"}, {"fr", "jp"}, {"nz", "au"}, {"us", "ca"}, {"ad", "es"}}
	for _, pair := range pairs {
		for seed := range uint64(20) {
			m := startedFor(t, g, r, seed, pair...)

			fronts := frontsOf(g, m)

			humans, bots := fronts[:2], fronts[2:]
			assert.LessOrEqual(t, slices.Max(humans)-slices.Min(humans), 1, "seed %d: %v fronts %v", seed, flagsOf(m.Snapshot()), fronts)
			assert.LessOrEqual(t, slices.Max(humans), slices.Max(bots), "seed %d: %v fronts %v", seed, flagsOf(m.Snapshot()), fronts)
		}
	}
}

func TestGuestsOnEveryNationKeepTheirFlags(t *testing.T) {
	g := boardGround(t)
	r := shapedRules(rules.Medium, 4, 1)

	m := startedFor(t, g, r, 1, "fr", "ad", "ie", "de")

	assert.Equal(t, []string{"fr", "ad", "ie", "de"}, flagsOf(m.Snapshot()))
}

type seating struct {
	fronts   []int
	firstOut int
	winner   int
}

func (s seating) mostSurrounded() (int, bool) {
	most := slices.Max(s.fronts)
	nation := slices.Index(s.fronts, most)
	return nation, slices.Index(s.fronts[nation+1:], most) < 0
}

func playSeating(g *ground.Ground, r rules.Rules, flag ground.Flag, seed uint64, mind match.Mind) (seating, error) {
	random := rand.New(rand.NewPCG(seed, seed+1)) //nolint:gosec // bots, not secrets.
	m, err := match.Arena(match.ID(uuid.New()), g, r, flag, start, random)
	if err != nil {
		return seating{}, fmt.Errorf("an arena of %s: %w", flag, err)
	}
	for nation := range m.Snapshot().Nations {
		m.Coach(nation, mind, pace)
	}
	played := seating{fronts: frontsOf(g, m), firstOut: -1}
	for at := start; m.Phase() == match.Playing; at = at.Add(100 * time.Millisecond) {
		out := m.Tick(at, random).Out
		if played.firstOut < 0 && len(out) > 0 {
			played.firstOut = out[0]
		}
	}
	played.winner = m.Result().Winner
	return played, nil
}

func TestTheSeatOfTheFlagIsNotTheFirstOut(t *testing.T) {
	g, r := duelRules(t, 4)
	mind := mindOf(t, rules.Normal)
	flags := g.Flags()
	const matches = 200
	played, errs := make([]seating, matches), make([]error, matches)
	var wg sync.WaitGroup
	for seed := range matches {
		wg.Go(func() {
			played[seed], errs[seed] = playSeating(g, r, flags[seed*7%len(flags)], uint64(seed), mind)
		})
	}
	wg.Wait()

	var surrounded, surroundedOut, seatSurrounded, seatOut, seatWon int
	for seed, one := range played {
		require.NoError(t, errs[seed])
		if nation, alone := one.mostSurrounded(); alone {
			surrounded++
			if one.firstOut == nation {
				surroundedOut++
			}
			if nation == 0 {
				seatSurrounded++
			}
		}
		if one.firstOut == 0 {
			seatOut++
		}
		if one.winner == 0 {
			seatWon++
		}
	}
	t.Logf("of %d matches: one nation the most surrounded in %d, first out in %d of them; the flag's seat the most "+
		"surrounded in %d, first out in %d, the winner in %d", matches, surrounded, surroundedOut, seatSurrounded, seatOut,
		seatWon)
	assert.Zero(t, seatSurrounded)
	assert.LessOrEqual(t, seatOut, matches/4)
}
