//go:build testing

package clicks

import "fmt"

// GroundOf is a board of the borders' tiles, all at one point and none touching another, with no bridge and no
// capital, and each landmass one province: what a test of the tile map needs of a ground.
func GroundOf(borders *Borders) *Ground {
	return GroundWith(borders, NewCapitals(map[string]uint32{}))
}

// GroundWith is GroundOf, with the capitals.
func GroundWith(borders *Borders, capitals *Capitals) *Ground {
	return NamedGround("test-board", borders, capitals)
}

// NamedGround is GroundWith, under the board's name.
func NamedGround(name BoardName, borders *Borders, capitals *Capitals) *Ground {
	return GroundOfProvinces(name, borders, capitals, ProvincesOfLandmasses(borders))
}

// GroundOfProvinces is NamedGround, with the provinces.
func GroundOfProvinces(name BoardName, borders *Borders, capitals *Capitals, provinces *Provinces) *Ground {
	return groundOf(name, borders, capitals, provinces, nil)
}

// LinkedGround is GroundWith, its tiles touching as the edges say, each both ways.
func LinkedGround(borders *Borders, capitals *Capitals, edges []Edge) *Ground {
	return groundOf("test-board", borders, capitals, ProvincesOfLandmasses(borders), bothWays(edges))
}

// PlacedGround is LinkedGround, each tile at its point on the globe.
func PlacedGround(borders *Borders, capitals *Capitals, points []Pin, edges []Edge) *Ground {
	positions := make([]float32, 0, 3*len(points))
	for _, point := range points {
		at := point.Point()
		positions = append(positions, float32(at.X), float32(at.Y), float32(at.Z))
	}
	return groundAt("test-board", borders, capitals, ProvincesOfLandmasses(borders), positions, bothWays(edges))
}

func bothWays(edges []Edge) []Edge {
	both := make([]Edge, 0, 2*len(edges))
	for _, edge := range edges {
		both = append(both, edge, Edge{From: edge.To, To: edge.From})
	}
	return both
}

func groundOf(name BoardName, borders *Borders, capitals *Capitals, provinces *Provinces, edges []Edge) *Ground {
	positions := make([]float32, borders.Tiles()*3)
	for i := 0; i < len(positions); i += 3 {
		positions[i] = 1
	}
	return groundAt(name, borders, capitals, provinces, positions, edges)
}

func groundAt(name BoardName, borders *Borders, capitals *Capitals, provinces *Provinces, positions []float32, edges []Edge) *Ground {
	geography, err := NewGeography(positions, edges)
	if err != nil {
		panic(err)
	}
	bridges, err := NewBridges(borders.Tiles(), nil)
	if err != nil {
		panic(err)
	}
	ground, err := NewGround(name, geography, borders, bridges, capitals, provinces, NoSea{})
	if err != nil {
		panic(err)
	}
	return ground
}

// NoSea is a board's shore with no coast in reach of any point.
type NoSea struct{}

func (NoSea) Sea(Vec3, uint32, float64) Sea { return Sea{} }
func (NoSea) Waters(uint32) []int32         { return nil }

// OneGround is the same ground on every board.
type OneGround struct {
	Ground *Ground
}

func (o OneGround) GroundOf(BoardID) (*Ground, error) {
	return o.Ground, nil
}

// GroundsOf is a ground for each board, by its row: another board is refused.
type GroundsOf map[BoardID]*Ground

func (g GroundsOf) GroundOf(board BoardID) (*Ground, error) {
	ground, found := g[board]
	if !found {
		return nil, fmt.Errorf("board %d is not carried", board)
	}
	return ground, nil
}

// PlayedOn is a ground in play.
func PlayedOn(ground *Ground) *Played {
	played := NewPlayed()
	played.Play(ground)
	return played
}

// PlayedOf is a board of that many tiles in play: what a test that checks tile ids against the board needs.
func PlayedOf(tiles uint32) *Played {
	return PlayedOn(GroundOf(BordersOf(tiles)))
}
