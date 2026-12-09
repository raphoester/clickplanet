package ground

import (
	"math"
)

type circle struct {
	centre Tile
	radius float64
}

func (g *Ground) Within(centre Tile, radius float64) []Tile {
	key := circle{centre: centre, radius: radius}

	g.circlesMu.RLock()
	kept, ok := g.circles[key]
	g.circlesMu.RUnlock()
	if ok {
		return kept
	}

	at, ok := g.geography.Position(uint32(centre))
	if !ok {
		return nil
	}
	found := asTiles(g.geography.Within(at, radius))

	g.circlesMu.Lock()
	defer g.circlesMu.Unlock()
	if g.circles == nil {
		g.circles = map[circle][]Tile{}
	}
	g.circles[key] = found

	return found
}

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

func normalize(v Vec3) (Vec3, bool) {
	length := math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
	if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
		return Vec3{}, false
	}

	return Vec3{X: v.X / length, Y: v.Y / length, Z: v.Z / length}, true
}
