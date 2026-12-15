package loops

import (
	"math"
	"math/rand/v2"
)

func homesOf(f *Field, sizes []int, radius float64, random *rand.Rand) []Home {
	count := len(sizes)
	largest := radius * math.Sqrt(float64(maxOf(sizes)))
	low := int32(max(homeDepth, int(math.Ceil(largest))+2))
	land := 0
	var candidates []int
	for c := range f.Xs {
		if !f.Piece[c] {
			continue
		}
		land++
		if f.Depth[c] >= low && f.Depth[c] <= low+homeBand {
			candidates = append(candidates, c)
		}
	}
	if len(candidates) < count {
		candidates = candidates[:0]
		for c := range f.Xs {
			if f.Piece[c] && f.Depth[c] >= 2 {
				candidates = append(candidates, c)
			}
		}
	}
	if len(candidates) < count {
		candidates = candidates[:0]
		for c := range f.Xs {
			if f.Piece[c] {
				candidates = append(candidates, c)
			}
		}
	}
	spacing := math.Sqrt(float64(land) / float64(count) / (math.Sqrt(3) / 2))
	score := func(d float64) float64 {
		if d <= spacing {
			return d
		}
		return spacing - (d-spacing)*0.25
	}
	apart := func(a, b int) float64 { return math.Hypot(f.Xs[a]-f.Xs[b], f.Ys[a]-f.Ys[b]) }

	var best []int
	bestScore := math.Inf(-1)
	for range homeTries {
		chosen := []int{candidates[int(random.Float64()*float64(len(candidates)))]}
		nearest := make([]float64, len(candidates))
		for k, c := range candidates {
			nearest[k] = apart(chosen[0], c)
		}
		for len(chosen) < count {
			next := 0
			for k := 1; k < len(candidates); k++ {
				if score(nearest[k]) > score(nearest[next]) {
					next = k
				}
			}
			c := candidates[next]
			chosen = append(chosen, c)
			for k, o := range candidates {
				nearest[k] = math.Min(nearest[k], apart(c, o))
			}
		}
		for range 3 {
			for i := range chosen {
				at, atScore := chosen[i], math.Inf(-1)
				for _, c := range candidates {
					worst := math.Inf(1)
					for j, o := range chosen {
						if j != i {
							worst = math.Min(worst, score(apart(o, c)))
						}
					}
					if worst > atScore {
						at, atScore = c, worst
					}
				}
				chosen[i] = at
			}
		}
		worst := math.Inf(1)
		for i := range chosen {
			for j := i + 1; j < len(chosen); j++ {
				worst = math.Min(worst, score(apart(chosen[i], chosen[j])))
			}
		}
		if worst > bestScore {
			bestScore, best = worst, chosen
		}
	}
	homes := make([]Home, count)
	for k, team := range random.Perm(count) {
		tile := best[k]
		homes[team] = Home{X: f.Xs[tile], Y: f.Ys[tile], Radius: radius * math.Sqrt(float64(sizes[team])), Tile: tile}
	}
	return homes
}

func maxOf(values []int) int {
	most := 0
	for _, v := range values {
		most = max(most, v)
	}
	return most
}
