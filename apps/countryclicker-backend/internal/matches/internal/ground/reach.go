package ground

import (
	"math"
)

// Spacing is the mean arc between two touching tiles, measured on the board.
func (g *Geography) Spacing() float64 {
	total, edges := 0.0, 0

	for id := uint32(1); id <= g.stats.Tiles; id++ {
		from, _ := g.Position(id)
		for _, other := range g.Neighbours(id) {
			to, _ := g.Position(other)
			total += angle(from, to)
			edges++
		}
	}

	if edges == 0 {
		return 0
	}

	return total / float64(edges)
}

// Within is every tile within radius of arc of centre: a true circle, found by a straight scan.
func (g *Geography) Within(centre Vec3, radius float64) []uint32 {
	unit, ok := normalize(centre)
	if !ok {
		return nil
	}

	threshold := math.Cos(radius)

	var found []uint32
	for id := uint32(1); id <= g.stats.Tiles; id++ {
		i := int(id-1) * 3
		along := float64(g.positions[i])*unit.X + float64(g.positions[i+1])*unit.Y + float64(g.positions[i+2])*unit.Z
		if along >= threshold {
			found = append(found, id)
		}
	}

	return found
}

// Position is the tile's point on the unit sphere: none for a tile off the board.
func (g *Geography) Position(id uint32) (Vec3, bool) {
	if id == 0 || id > g.stats.Tiles {
		return Vec3{}, false
	}

	i := int(id-1) * 3
	return Vec3{
		X: float64(g.positions[i]),
		Y: float64(g.positions[i+1]),
		Z: float64(g.positions[i+2]),
	}, true
}

func angle(a, b Vec3) float64 {
	return math.Acos(min(max(a.X*b.X+a.Y*b.Y+a.Z*b.Z, -1), 1))
}

func normalize(v Vec3) (Vec3, bool) {
	length := math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
	if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
		return Vec3{}, false
	}

	return Vec3{X: v.X / length, Y: v.Y / length, Z: v.Z / length}, true
}
