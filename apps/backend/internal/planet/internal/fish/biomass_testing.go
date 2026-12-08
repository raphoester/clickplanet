//go:build testing

package fish

func Even(carbon float32) Biomass {
	grid := make([]float32, rows*cols)
	for i := range grid {
		grid[i] = carbon
	}
	return Biomass{carbon: grid}
}
