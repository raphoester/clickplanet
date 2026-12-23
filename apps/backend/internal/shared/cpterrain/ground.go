// Package cpterrain holds the immutable geometry of a shipped board.
// It carries neither a map in play nor the changing claims on that map.
package cpterrain

import "fmt"

type BoardName string

// Ground stores positions, neighbours, borders, bridges, capitals and
// provinces. Tile IDs are meaningful only on their own board.
type Ground struct {
	name      BoardName
	geography *Geography
	borders   *Borders
	bridges   *Bridges
	capitals  *Capitals
	provinces *Provinces
	shore     Shore
	spacing   float64
}

// Shore is the sea of a board, which holds no tile: near is the tile nearest the point.
type Shore interface {
	Sea(point Vec3, near uint32, reach float64) Sea
	// Waters lists the connected bodies of water touching a tile, including both sides of an isthmus.
	// Identifiers are local to this board. Read the slice without modifying it.
	Waters(tile uint32) []int32
}

// NewGround refuses files of another size than the geography's: they are another board's. The spacing is measured once.
func NewGround(
	name BoardName, geography *Geography, borders *Borders, bridges *Bridges, capitals *Capitals, provinces *Provinces,
	shore Shore,
) (*Ground, error) {
	tiles := geography.Stats().Tiles
	if borders.Tiles() != tiles {
		return nil, fmt.Errorf("board %s: the borders hold %d tiles, the geography %d", name, borders.Tiles(), tiles)
	}
	if bridges.Tiles() != tiles {
		return nil, fmt.Errorf("board %s: the bridges hold %d tiles, the geography %d", name, bridges.Tiles(), tiles)
	}
	if provinces.Count() > 0 && provinces.tiles() != tiles {
		return nil, fmt.Errorf("board %s: the provinces hold %d tiles, the geography %d", name, provinces.tiles(), tiles)
	}
	return &Ground{
		name: name, geography: geography, borders: borders, bridges: bridges, capitals: capitals, provinces: provinces,
		shore: shore, spacing: geography.Spacing(),
	}, nil
}

func (g *Ground) Name() BoardName       { return g.name }
func (g *Ground) Geography() *Geography { return g.geography }
func (g *Ground) Borders() *Borders     { return g.borders }
func (g *Ground) Bridges() *Bridges     { return g.bridges }
func (g *Ground) Capitals() *Capitals   { return g.capitals }
func (g *Ground) Provinces() *Provinces { return g.provinces }
func (g *Ground) Shore() Shore          { return g.shore }
func (g *Ground) Tiles() uint32         { return g.geography.Stats().Tiles }
func (g *Ground) Spacing() float64      { return g.spacing }
