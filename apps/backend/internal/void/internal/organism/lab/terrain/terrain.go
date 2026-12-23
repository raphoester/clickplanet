// Package terrain extracts a playable patch from the same adjacency and
// country files Planet loads. Projection changes the view, never an edge.
package terrain

import (
	"fmt"
	"math"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain/embedded"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/shoreline"
)

func Europe() (*lab.Area, error) {
	ground, err := embedded.Shipped("earth-2")
	if err != nil {
		return nil, fmt.Errorf("load earth-2: %w", err)
	}
	return Region(ground)
}

// Region uses only the immutable geometry and geographic flags. A rehearsal
// in the API process reuses the loaded board without reading a player's claim.
func Region(ground *cpterrain.Ground) (*lab.Area, error) {
	geo := ground.Geography()
	center, _ := geo.Nearest(cpterrain.Pin{Latitude: 49.74, Longitude: 5.72}.Point())
	// Leave room for three full rings between the outbreak and Luxembourg's capital.
	originID, _ := geo.Nearest(cpterrain.Pin{Latitude: 49.90, Longitude: 5.20}.Point())
	kansas, _ := geo.Nearest(cpterrain.Pin{Latitude: 39, Longitude: -98}.Point())
	area := &lab.Area{Board: string(ground.Name()), Centre: center, Epicentre: originID, Spore: kansas}
	in := cpcolls.NewSet[uint32]()
	// Two separate insets on the practice canvas. Only actual geographic
	// adjacency below can carry supply, never the gap between the insets.
	addPatch(ground, area, in, center, 0, 48, 34)
	addPatch(ground, area, in, kansas, -84, 30, 34)
	for i := range area.Tiles {
		t := &area.Tiles[i]
		for _, n := range geo.Neighbours(t.ID) {
			if in.Contains(n) {
				t.Links = append(t.Links, n)
			}
		}
	}
	area.Chart = shoreline.Chart(ground, in.Contains)
	if err := area.Prepare(); err != nil {
		return nil, fmt.Errorf("prepare region: %w", err)
	}
	return area, nil
}

func addPatch(ground *cpterrain.Ground, area *lab.Area, in *cpcolls.Set[uint32], center uint32, offset, width, height float64) {
	geo := ground.Geography()
	origin, _ := geo.Position(center)
	d := math.Hypot(origin.X, origin.Z)
	east := cpterrain.Vec3{X: origin.Z / d, Z: -origin.X / d}
	south := cpterrain.Vec3{X: origin.Y * origin.X / d, Y: -d, Z: origin.Y * origin.Z / d}
	dot := func(a, b cpterrain.Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
	quantize := func(x float64) float64 { return math.Round(x*1000) / 1000 }
	for id := uint32(1); id <= ground.Tiles(); id++ {
		at, _ := geo.Position(id)
		if dot(at, origin) < .98 {
			continue
		}
		x, y := dot(at, east)/ground.Spacing(), dot(at, south)/ground.Spacing()
		if math.Abs(x) > width || math.Abs(y) > height {
			continue
		}
		in.Add(id)
		area.Tiles = append(area.Tiles, lab.Tile{ID: id, X: quantize(x + offset), Y: quantize(y), Flag: ground.Borders().CountryOf(id), Capital: ground.Capitals().Is(id)})
	}
}
