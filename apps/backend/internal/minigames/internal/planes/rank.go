package planes

import (
	"cmp"
	"math/rand/v2"
	"slices"
)

type Score struct {
	Tiles     int
	Kills     int
	Deaths    int
	Forfeited bool
}

func (b *Battle) Scores() []Score {
	scores := make([]Score, len(b.held)-1)
	for k := range scores {
		scores[k].Tiles = b.held[k+1]
	}
	for _, p := range b.planes {
		scores[p.Faction-1].Kills += p.Kills
		scores[p.Faction-1].Deaths += p.Deaths
	}
	return scores
}

func Rank(scores []Score, seed uint64) []int {
	draw := rand.New(rand.NewPCG(seed, seed^0x5bd1e995)).Perm(len(scores)) //nolint:gosec // a tie's coin, not a secret.
	order := make([]int, len(scores))
	for k := range order {
		order[k] = k
	}
	slices.SortFunc(order, func(a, b int) int {
		x, y := scores[a], scores[b]
		forfeit := func(s Score) int {
			if s.Forfeited {
				return 1
			}
			return 0
		}
		return cmp.Or(
			cmp.Compare(forfeit(x), forfeit(y)),
			cmp.Compare(y.Tiles, x.Tiles),
			cmp.Compare(y.Kills, x.Kills),
			cmp.Compare(x.Deaths, y.Deaths),
			cmp.Compare(draw[a], draw[b]),
		)
	})
	return order
}
