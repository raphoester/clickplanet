package ground

// Walk is a walk over a board's tiles as a take walks: a tile's neighbours and the other end of each bridge it ends. It
// keeps its marks and its queue from one walk to the next, so a walk allocates nothing once it has walked a board.
type Walk struct {
	marks []uint32
	mark  uint32
	queue []Tile
}

// From walks from root over the tiles in says yes to, root included, and answers how many it reached: none when in
// says no to root. Reached tells which until the next walk.
func (w *Walk) From(g *Ground, root Tile, in func(Tile) bool) int {
	w.next(g.Tiles())
	if !in(root) {
		return 0
	}
	w.marks[root-1] = w.mark
	w.queue = append(w.queue[:0], root)
	for index := 0; index < len(w.queue); index++ {
		tile := w.queue[index]
		for _, id := range g.geography.Neighbours(uint32(tile)) {
			w.visit(Tile(id), in)
		}
		for _, end := range g.bridges[tile-1] {
			w.visit(end, in)
		}
	}
	return len(w.queue)
}

// Reached is whether the last walk reached tile.
func (w *Walk) Reached(tile Tile) bool {
	return w.marks[tile-1] == w.mark
}

func (w *Walk) visit(tile Tile, in func(Tile) bool) {
	if w.marks[tile-1] == w.mark || !in(tile) {
		return
	}
	w.marks[tile-1] = w.mark
	w.queue = append(w.queue, tile)
}

// next starts a walk on a board of tiles: a new mark, every old one cleared when the board changed or the marks ran out.
func (w *Walk) next(tiles uint32) {
	w.mark++
	if len(w.marks) != int(tiles) || w.mark == 0 {
		w.marks = make([]uint32, tiles)
		w.mark = 1
	}
	w.queue = w.queue[:0]
}
