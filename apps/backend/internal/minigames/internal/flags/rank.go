package flags

import (
	"cmp"
	"math/rand/v2"
	"slices"
)

func Rank(scores []Score, seed uint64) []int {
	order := rand.New(rand.NewPCG(seed, seed^0x5bd1e995)).Perm(len(scores)) //nolint:gosec // a tie's coin, not a secret.
	slices.SortStableFunc(order, func(a, b int) int {
		x, y := scores[a], scores[b]
		return cmp.Or(
			cmp.Compare(y.Ticks, x.Ticks),
			cmp.Compare(y.Best, x.Best),
			cmp.Compare(y.Interceptions, x.Interceptions),
		)
	})
	return order
}
