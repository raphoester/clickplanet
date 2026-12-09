package ground

// table is a list of tiles for each tile, packed: a tile's list is tiles[starts[tile-1]:starts[tile]].
type table struct {
	starts []uint32
	tiles  []Tile
}

func tableOf(tiles uint32, of func(Tile) []Tile) table {
	t := table{starts: make([]uint32, tiles+1)}
	for tile := Tile(1); uint32(tile) <= tiles; tile++ {
		t.tiles = append(t.tiles, of(tile)...)
		t.starts[tile] = uint32(len(t.tiles)) //nolint:gosec // a board's links fit.
	}
	return t
}

// The list is the table's own, its capacity cut to its length, so an append copies it: never write to it.
func (t table) of(tile Tile) []Tile {
	start, end := t.starts[tile-1], t.starts[tile]
	return t.tiles[start:end:end]
}

func asTiles(ids []uint32) []Tile {
	tiles := make([]Tile, len(ids))
	for i, id := range ids {
		tiles[i] = Tile(id)
	}
	return tiles
}
