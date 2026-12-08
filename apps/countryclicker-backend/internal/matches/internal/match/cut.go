package match

import "github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"

// The cut: a nation holds only the land linked to its capital through its own tiles, as a take walks (the lattice's
// neighbours and the bridges). The capital is the root even when it is not the nation's: a nation whose capital a bomb
// left blank holds no linked land. A change that took tiles from a nation blanks the land of it the loss cut off, at
// the change's own version.

// loss is a tile a change took from a nation: set notes each one, and the next cut reads them.
type loss struct {
	tile   ground.Tile
	nation int
}

// cutOff blanks, with no shield, every tile of the nations the change's losses cut from their capitals, and of the
// nations named, and answers them. A nation is walked only when one of its lost tiles could cut: its capital, or a tile
// that touched two of its tiles or more before the change. A nation whose capital another holds is the knock-out's.
func (m *Match) cutOff(nations ...int) []ground.Tile {
	lost := m.lost
	m.lost = nil
	walk := make([]bool, len(m.nations))
	for _, nation := range nations {
		walk[nation] = true
	}
	var losses map[ground.Tile]int
	for _, l := range lost {
		if walk[l.nation] || m.tiles[l.nation] == 0 {
			continue
		}
		if losses == nil {
			losses = lossesOf(lost)
		}
		walk[l.nation] = m.couldCut(l, losses)
	}
	var cut []ground.Tile
	for nation, read := range walk {
		if read && !m.fallen(m.nations[nation]) {
			cut = append(cut, m.cutFrom(nation)...)
		}
	}
	m.lost = nil
	return cut
}

// lossesOf is each tile lost, with the nation that lost it.
func lossesOf(lost []loss) map[ground.Tile]int {
	losses := make(map[ground.Tile]int, len(lost))
	for _, l := range lost {
		losses[l.tile] = l.nation
	}
	return losses
}

// couldCut is whether the loss may have cut the nation's land: the lost tile is its capital, or touched two or more of
// the tiles it held before the change. A tile that touched one of them at most was a tip: the land holds without it.
func (m *Match) couldCut(l loss, losses map[ground.Tile]int) bool {
	if l.tile == m.nations[l.nation].Capital {
		return true
	}
	owner := m.nations[l.nation].Owner()
	held := 0
	for _, other := range m.ground.Touching(l.tile) {
		if nation, ok := losses[other]; m.owners[other-1] == owner || (ok && nation == l.nation) {
			held++
		}
	}
	return held >= 2
}

// cutFrom blanks every tile of the nation that its capital does not reach through the nation's own tiles.
func (m *Match) cutFrom(nation int) []ground.Tile {
	owner := m.nations[nation].Owner()
	reached := m.walk.From(m.ground, m.nations[nation].Capital, func(tile ground.Tile) bool {
		return m.owners[tile-1] == owner
	})
	if reached == m.tiles[nation] {
		return nil
	}
	var cut []ground.Tile
	for i, held := range m.owners {
		tile := ground.Tile(i + 1)
		if held == owner && !m.walk.Reached(tile) {
			cut = append(cut, tile)
		}
	}
	for _, tile := range cut {
		m.set(tile, 0, 0)
	}
	return cut
}
