package ground

// Joints reads lands as the cut does: the tiles a root reaches over a land's own, as a take walks (the lattice's
// neighbours and the bridges). For each tile it tells how many others lose their link to the root when the tile is
// lost: its joints are the tiles whose loss cuts. It keeps its tables from one read to the next, so a read allocates
// nothing once it has read a board.
type Joints struct {
	// By tile-1: the tile's place in a land read, one more; 0 for a tile no land read holds.
	places []int32
	tiles  []Tile
	// By place: the place a walk came from, the lowest place its subtree touches, its subtree's tiles, its cut, and
	// the next of its touching tiles to walk.
	from, low, size, cut, next []int32
	stack                      []int32
}

// Clear forgets every land read, and readies the tables for a board of tiles.
func (j *Joints) Clear(tiles uint32) {
	if len(j.places) != int(tiles) {
		j.places = make([]int32, tiles)
	} else {
		for _, tile := range j.tiles {
			j.places[tile-1] = 0
		}
	}
	j.tiles, j.from, j.low, j.size, j.cut, j.next = j.tiles[:0], j.from[:0], j.low[:0], j.size[:0], j.cut[:0], j.next[:0]
}

// Read reads the land of root: the tiles in says yes to that root reaches, root included; none when in says no to
// root. The lands read since Clear are all kept, a tile in one of them at most.
func (j *Joints) Read(g *Ground, root Tile, in func(Tile) bool) {
	if !in(root) || j.places[root-1] != 0 {
		return
	}
	first := j.place(root, -1)
	j.stack = append(j.stack[:0], first)
	for len(j.stack) > 0 {
		at := j.stack[len(j.stack)-1]
		touching := g.Touching(j.tiles[at])
		if int(j.next[at]) < len(touching) {
			other := touching[j.next[at]]
			j.next[at]++
			switch place := j.places[other-1] - 1; {
			case !in(other):
			case place < 0:
				j.stack = append(j.stack, j.place(other, at))
			default:
				j.low[at] = min(j.low[at], place)
			}
			continue
		}
		j.stack = j.stack[:len(j.stack)-1]
		if from := j.from[at]; from >= 0 {
			j.low[from] = min(j.low[from], j.low[at])
			j.size[from] += j.size[at]
			// The subtree touches nothing walked before its parent: the parent's loss cuts it off.
			if j.low[at] >= from {
				j.cut[from] += j.size[at]
			}
		}
	}
	j.cut[first] = j.size[first] - 1
}

// place gives tile the next place, walked from the place from: places go in the order the walk finds the tiles.
func (j *Joints) place(tile Tile, from int32) int32 {
	at := int32(len(j.tiles))
	j.places[tile-1] = at + 1
	j.tiles = append(j.tiles, tile)
	j.from, j.low = append(j.from, from), append(j.low, at)
	j.size, j.cut, j.next = append(j.size, 1), append(j.cut, 0), append(j.next, 0)
	return at
}

// Cut is how many tiles of its land lose their link to the root when tile is lost: every other one for the root, none
// for a tip of the land or for a tile no land read holds.
func (j *Joints) Cut(tile Tile) int {
	place := j.places[tile-1] - 1
	if place < 0 {
		return 0
	}
	return int(j.cut[place])
}
