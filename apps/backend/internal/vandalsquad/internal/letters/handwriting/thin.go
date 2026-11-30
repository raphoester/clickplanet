package handwriting

// The ink worn down to lines one pixel wide along its middle (Zhang and Suen's thinning): the strokes a player's
// one-tile-wide lines follow.
func thin(ink [][]bool) [][]bool {
	out := make([][]bool, len(ink))
	for y := range ink {
		out[y] = append([]bool{}, ink[y]...)
	}
	for {
		changed := false
		for step := range 2 {
			var drop [][2]int
			for y := 1; y < len(out)-1; y++ {
				for x := 1; x < len(out[y])-1; x++ {
					if out[y][x] && removable(out, x, y, step) {
						drop = append(drop, [2]int{x, y})
					}
				}
			}
			for _, at := range drop {
				out[at[1]][at[0]] = false
			}
			changed = changed || len(drop) > 0
		}
		if !changed {
			return out
		}
	}
}

func removable(ink [][]bool, x, y, step int) bool {
	// Clockwise from the north: P2 to P9.
	around := [8]bool{
		ink[y-1][x], ink[y-1][x+1], ink[y][x+1], ink[y+1][x+1],
		ink[y+1][x], ink[y+1][x-1], ink[y][x-1], ink[y-1][x-1],
	}
	neighbours, transitions := 0, 0
	for i, on := range around {
		if on {
			neighbours++
		}
		if !on && around[(i+1)%8] {
			transitions++
		}
	}
	if neighbours < 2 || neighbours > 6 || transitions != 1 {
		return false
	}
	north, east, south, west := around[0], around[2], around[4], around[6]
	if step == 0 {
		return (!north || !east || !south) && (!east || !south || !west)
	}
	return (!north || !east || !west) && (!north || !south || !west)
}
