package cpterrain

import "math"

type Landfall struct {
	Tile uint32
	Arc  float64
}

type Sea struct {
	Points []Vec3
	Coast  []Landfall
}

func (s Sea) Within(centre Vec3, radius float64) Sea {
	within := math.Cos(radius)
	inside := Sea{}
	for _, point := range s.Points {
		if unit := point.Unit(); unit.X*centre.X+unit.Y*centre.Y+unit.Z*centre.Z > within {
			inside.Points = append(inside.Points, point)
		}
	}
	return inside
}
