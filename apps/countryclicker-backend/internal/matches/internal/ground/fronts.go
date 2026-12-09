package ground

import "math"

func (g *Ground) Fronts(capitals []Tile) []int {
	cos := make([][]float64, len(capitals))
	for i, a := range capitals {
		cos[i] = make([]float64, len(capitals))
		for j, b := range capitals {
			cos[i][j] = math.Cos(g.Apart(a, b) / EarthKm)
		}
	}
	fronts := make([]int, len(capitals))
	for i := range capitals {
		for j := i + 1; j < len(capitals); j++ {
			if meet(cos, i, j) {
				fronts[i]++
				fronts[j]++
			}
		}
	}
	return fronts
}

func meet(cos [][]float64, i, j int) bool {
	for k := range cos {
		if k != i && k != j && cos[i][k]+cos[j][k] > 1+cos[i][j] {
			return false
		}
	}
	return true
}
