package letters

import "math"

const (
	side  = 20
	inner = 16
)

// A point of a letter in tiles, two neighbouring tiles one apart: x east, y north.
type Point struct{ X, Y float64 }

// A letter as the network sees it: its tiles as soft dots, the letter scaled to fill the middle, its shape kept.
type picture [side * side]float32

func pictureOf(points []Point) picture {
	var p picture
	if len(points) == 0 {
		return p
	}
	minX, minY, maxX, maxY := points[0].X, points[0].Y, points[0].X, points[0].Y
	for _, point := range points {
		minX, maxX = min(minX, point.X), max(maxX, point.X)
		minY, maxY = min(minY, point.Y), max(maxY, point.Y)
	}
	scale := inner / (max(maxX-minX, maxY-minY) + 1)
	centreX, centreY := (minX+maxX)/2, (minY+maxY)/2
	sigma := max(0.42*scale, 0.6)
	reach := 4 * sigma
	for _, point := range points {
		x := (point.X-centreX)*scale + side/2
		y := side - ((point.Y-centreY)*scale + side/2)
		for row := max(0, int(y-reach)); row <= min(side-1, int(y+reach)); row++ {
			for col := max(0, int(x-reach)); col <= min(side-1, int(x+reach)); col++ {
				dx, dy := float64(col)+0.5-x, float64(row)+0.5-y
				value := float32(math.Exp(-(dx*dx + dy*dy) / (2 * sigma * sigma)))
				p[row*side+col] = max(p[row*side+col], value)
			}
		}
	}
	return p
}
