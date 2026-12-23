package embedded

import (
	"cmp"
	"math"
	"slices"
	"sort"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
)

// sea walks the lattice from a point at sea, whose points are no tile: no table of them is kept.
type sea struct {
	shape     latticeShape
	ids       [faceCount]faceIDs
	edges     [][2]int
	geography *cpterrain.Geography
	// The point of each tile, by its id less one.
	points []int32
	// The tiles in canonical order: nil when the board numbers them in it.
	byPoint []uint32
	coasts  func() map[uint32][]int32
}

func newSea(shape latticeShape, geography *cpterrain.Geography, points []int32) *sea {
	s := &sea{
		shape: shape, ids: latticeFaceIDs(shape.cols), edges: latticeEdgeList(), geography: geography, points: points,
	}
	if !slices.IsSorted(points) {
		s.byPoint = make([]uint32, len(points))
		for i := range s.byPoint {
			s.byPoint[i] = uint32(i + 1) //nolint:gosec // a board's tiles fit a uint32.
		}
		slices.SortFunc(s.byPoint, func(a, b uint32) int { return cmp.Compare(points[a-1], points[b-1]) })
	}
	s.coasts = sync.OnceValue(s.coastalWaters)
	return s
}

type latticePoint struct {
	face, i, j int
	id         canonicalID
}

func (s *sea) Sea(point cpterrain.Vec3, near uint32, reach float64) cpterrain.Sea {
	aim := point.Unit()
	start, ok := s.nearestTo(aim, near)
	if !ok || s.tileAt(start.id) != 0 {
		return cpterrain.Sea{}
	}

	within := math.Cos(reach)
	water := []cpterrain.Vec3{s.positionOf(start)}
	coast := map[uint32]float64{}
	seen := cpcolls.NewSet(start.id)
	for waiting := []latticePoint{start}; len(waiting) > 0; waiting = waiting[1:] {
		for _, next := range s.around(waiting[0]) {
			if seen.Contains(next.id) {
				continue
			}
			seen.Add(next.id)
			if tile := s.tileAt(next.id); tile != 0 {
				if arc := s.arcOf(aim, tile); arc < reach {
					coast[tile] = arc
				}
				continue
			}
			if at := s.positionOf(next); along(at, aim) >= within {
				water = append(water, at)
				waiting = append(waiting, next)
			}
		}
	}

	landfalls := make([]cpterrain.Landfall, 0, len(coast))
	for tile, arc := range coast {
		landfalls = append(landfalls, cpterrain.Landfall{Tile: tile, Arc: arc})
	}
	slices.SortFunc(landfalls, func(a, b cpterrain.Landfall) int { return cmp.Compare(a.Tile, b.Tile) })
	return cpterrain.Sea{Points: water, Coast: landfalls}
}

func (s *sea) nearestTo(aim cpterrain.Vec3, near uint32) (latticePoint, bool) {
	if near == 0 || int(near) > len(s.points) {
		return latticePoint{}, false
	}
	places := s.placesOf(canonicalID(s.points[near-1]))
	current := places[0]
	closest := along(s.positionOf(current), aim)
	for moved := true; moved; {
		moved = false
		for _, next := range s.around(current) {
			if to := along(s.positionOf(next), aim); to > closest {
				current, closest, moved = next, to, true
			}
		}
	}
	return current, true
}

func (s *sea) around(p latticePoint) []latticePoint {
	cols := s.shape.cols
	places := []latticePoint{p}
	if p.i == 0 || p.j == 0 || p.i+p.j == cols {
		places = s.placesOf(p.id)
	}
	var next []latticePoint
	for _, place := range places {
		for _, move := range latticeMoves {
			ni, nj := place.i+move[0], place.j+move[1]
			if ni < 0 || nj < 0 || ni+nj > cols {
				continue
			}
			id := s.ids[place.face].of(cols, ni, nj)
			if !slices.ContainsFunc(next, func(known latticePoint) bool { return known.id == id }) {
				next = append(next, latticePoint{face: place.face, i: ni, j: nj, id: id})
			}
		}
	}
	return next
}

// placesOf is the point as each face it is on holds it: five for a corner, two for a point on an edge, one inside.
func (s *sea) placesOf(id canonicalID) []latticePoint {
	cols := s.shape.cols
	corners := [3][2]int{{0, 0}, {0, cols}, {cols, 0}}
	cornerOf := func(face, corner int) ([2]int, bool) {
		for k, of := range icosahedronFaces[face] {
			if of == corner {
				return corners[k], true
			}
		}
		return [2]int{}, false
	}

	var places []latticePoint
	switch inside := s.ids[0].inside; {
	case id < cornerCount:
		for face := range faceCount {
			if at, ok := cornerOf(face, int(id)); ok {
				places = append(places, latticePoint{face: face, i: at[0], j: at[1], id: id})
			}
		}
	case id < inside:
		edge, step := s.edges[int(id-cornerCount)/(cols-1)], int(id-cornerCount)%(cols-1)+1
		for face := range faceCount {
			from, fromOK := cornerOf(face, edge[0])
			to, toOK := cornerOf(face, edge[1])
			if fromOK && toOK {
				places = append(places, latticePoint{
					face: face, i: from[0] + (to[0]-from[0])/cols*step, j: from[1] + (to[1]-from[1])/cols*step, id: id,
				})
			}
		}
	default:
		perFace := canonicalID((cols - 2) * (cols - 1) / 2)
		face, k := int((id-inside)/perFace), int((id-inside)%perFace)
		i := 1
		for ; k >= cols-i-1; i++ {
			k -= cols - i - 1
		}
		places = append(places, latticePoint{face: face, i: i, j: k + 1, id: id})
	}
	return places
}

func (s *sea) tileAt(id canonicalID) uint32 {
	k := sort.Search(len(s.points), func(rank int) bool { return s.pointAt(rank) >= id })
	if k == len(s.points) || s.pointAt(k) != id {
		return 0
	}
	if s.byPoint == nil {
		return uint32(k + 1) //nolint:gosec // a board's tiles fit a uint32.
	}
	return s.byPoint[k]
}

func (s *sea) pointAt(rank int) canonicalID {
	if s.byPoint == nil {
		return canonicalID(s.points[rank])
	}
	return canonicalID(s.points[s.byPoint[rank]-1])
}

func (s *sea) positionOf(p latticePoint) cpterrain.Vec3 {
	at := s.shape.position(p.face, p.i, p.j)
	return cpterrain.Vec3{X: float64(at[0]), Y: float64(at[1]), Z: float64(at[2])}
}

func (s *sea) arcOf(aim cpterrain.Vec3, tile uint32) float64 {
	at, _ := s.geography.Position(tile)
	return math.Acos(min(max(along(at, aim), -1), 1))
}

func along(a, b cpterrain.Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}
