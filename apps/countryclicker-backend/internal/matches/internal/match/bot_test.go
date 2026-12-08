package match_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpboards"
)

func TestABotTakesBackATileTakenNextToItsCapital(t *testing.T) {
	for _, difficulty := range []rules.Difficulty{rules.Easy, rules.Normal, rules.Hard} {
		t.Run(string(difficulty), func(t *testing.T) {
			g := boardGround(t)
			r := defaultRules()
			r.Seats, r.SeatsPerNation, r.Bots = 2, 1, difficulty
			m := warOf(t, g, r)
			random := seeded()
			capital := m.Snapshot().Nations[1].Capital
			taken := g.Touching(capital)[0]
			m.Hold(0, taken)

			interval, err := difficulty.Play()
			require.NoError(t, err)
			at := start.Add(time.Minute)
			for ; at.Before(start.Add(time.Minute + 2*interval.Interval)); at = at.Add(100 * time.Millisecond) {
				m.Tick(at, random)
			}

			assert.Equal(t, m.Snapshot().Nations[1].Owner(), m.Snapshot().Owners[taken-1])
		})
	}
}

// BenchmarkABotsTurn times a turn on a map three minutes into a match of the old random bots, whose land is wide.
func BenchmarkABotsTurn(b *testing.B) {
	minds := []struct {
		name string
		mind func() (match.Mind, error)
	}{
		{"random", func() (match.Mind, error) { return match.Legacy(), nil }},
		{"normal", func() (match.Mind, error) { return match.PlanOf(rules.Normal) }},
		{"hard", func() (match.Mind, error) { return match.PlanOf(rules.Hard) }},
	}
	for _, size := range []rules.Size{rules.Tiny, rules.Huge} {
		name, err := size.Board()
		require.NoError(b, err)
		b.Run(name, func(b *testing.B) {
			m, seat := wide(b, name, size)
			for _, held := range []struct {
				name    string
				charges match.Charges
			}{{"no-charge", match.Charges{}}, {"every-charge", full()}} {
				m.Give(seat, held.charges)
				for _, mind := range minds {
					played, err := mind.mind()
					require.NoError(b, err)
					b.Run(mind.name+"/"+held.name, func(b *testing.B) {
						random := seeded()
						for b.Loop() {
							m.Turn(played, seat, random)
						}
					})
				}
			}
		})
	}
}

func wide(b *testing.B, name string, size rules.Size) (*match.Match, int) {
	b.Helper()
	board, err := cpboards.Named(cpboards.Files(), name)
	require.NoError(b, err)
	g, err := ground.Load(board)
	require.NoError(b, err)
	r := defaultRules()
	r.CapitalShields, r.Size = g.CapitalShields(), size
	random := seeded()
	m, err := match.Arena(match.ID(uuid.New()), g, r, "fr", start, random)
	require.NoError(b, err)
	for nation := range m.Snapshot().Nations {
		m.Coach(nation, match.Legacy(), time.Second)
	}
	for at := start; at.Before(start.Add(3 * time.Minute)); at = at.Add(100 * time.Millisecond) {
		m.Tick(at, random)
	}
	snapshot := m.Snapshot()
	b.Logf("%s: %d tiles held", name, held(snapshot.Owners))
	for i, view := range snapshot.Seats {
		if !snapshot.Nations[view.Nation].Out {
			return m, i
		}
	}
	b.Fatal("every nation is out")
	return m, 0
}

func held(owners []match.Owner) int {
	n := 0
	for _, owner := range owners {
		if owner != 0 {
			n++
		}
	}
	return n
}
