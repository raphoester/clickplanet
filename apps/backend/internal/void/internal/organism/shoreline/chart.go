// Package shoreline turns fixed bridge locations from the board into stretches
// of coast. This is built on the full board, never on a viewport boundary.
package shoreline

import (
	"math"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
)

// Chart uses the same geography for the world and the rehearsal. A bridge
// is a direction. Its original two tiles have no special role during play.
func Chart(board *cpterrain.Ground, inside func(uint32) bool) []organism.Passage {
	bridges, geo := board.Bridges(), board.Geography()
	var chart []organism.Passage
	if bridges.Count() == 0 {
		return nil
	}
	for a := uint32(1); a <= board.Tiles(); a++ {
		for _, b := range bridges.Across(a) {
			if a >= b || (inside != nil && (!inside(a) || !inside(b))) {
				continue
			}
			// A strip must stay on the water its original two shores share.
			// Adjacent coast tiles can face entirely different lakes.
			shore := board.Shore()
			var bodies []int32
			for _, water := range shore.Waters(a) {
				if slices.Contains(shore.Waters(b), water) {
					bodies = append(bodies, water)
				}
			}
			if len(bodies) == 0 {
				continue
			}
			strip := walk(geo, a, b, func(x, y uint32) bool {
				for _, water := range bodies {
					if slices.Contains(shore.Waters(x), water) && slices.Contains(shore.Waters(y), water) {
						return true
					}
				}
				return false
			})
			if inside != nil {
				strip = slices.DeleteFunc(strip, func(p [2]uint32) bool { return !inside(p[0]) || !inside(p[1]) })
			}
			if len(strip) > 0 {
				chart = append(chart, strip)
			}
		}
	}
	return chart
}

// Widen both ends along true coastal neighbours. Similar displacements
// keep the strands in order across a strait, including at the date line.
// The smaller island limits the width. Never reuse an anchor to fill it.
func walk(g *cpterrain.Geography, a, b uint32, across func(uint32, uint32) bool) organism.Passage {
	origin := [2]uint32{a, b}
	bank := organism.Passage{origin}
	used := cpcolls.NewSet(a, b)
	ends := [2][2]uint32{origin, origin}
	// Stop an arm at the tip of a cape, before it curls back behind the
	// previous anchors and sends strands over an already visited shore.
	open := func(from, id uint32) bool {
		if used.Contains(id) || len(g.Neighbours(id)) == cpterrain.MaxDegree {
			return false
		}
		for _, n := range g.Neighbours(id) {
			if n != from && used.Contains(n) {
				return false
			}
		}
		return true
	}
	for len(bank) < organism.MaxFilaments {
		var next [2]uint32
		side, best := 0, math.Inf(1)
		for i, edge := range ends {
			for _, x := range g.Neighbours(edge[0]) {
				if !open(edge[0], x) {
					continue
				}
				for _, y := range g.Neighbours(edge[1]) {
					if y == x || !open(edge[1], y) || slices.Contains(g.Neighbours(x), y) || !across(x, y) {
						continue
					}
					p := [2]uint32{x, y}
					cost := drift(g, p, edge) + .05*drift(g, p, origin)
					if cost < best {
						best, next, side = cost, p, i
					}
				}
			}
		}
		if next[0] == 0 {
			break
		}
		used.Add(next[0], next[1])
		ends[side] = next
		bank = append(bank, next)
	}
	return bank
}

func drift(g *cpterrain.Geography, p, q [2]uint32) float64 {
	a, _ := g.Position(p[0])
	b, _ := g.Position(p[1])
	c, _ := g.Position(q[0])
	d, _ := g.Position(q[1])
	x, y, z := (a.X-c.X)-(b.X-d.X), (a.Y-c.Y)-(b.Y-d.Y), (a.Z-c.Z)-(b.Z-d.Z)
	return x*x + y*y + z*z
}
