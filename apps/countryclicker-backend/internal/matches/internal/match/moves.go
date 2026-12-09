package match

import (
	"slices"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
)

type moveKind int

const (
	clickMove moveKind = iota + 1
	spreadMove
	encloseMove
	virusMove
	bombMove
	shieldMove
	refillMove
)

// move is one a bot may make, with what it would do: the tiles it would take, the shields it would strike, the tiles
// a blast would leave blank, and the ground a virus would find around it. A shield placed does none of it.
type move struct {
	kind    moveKind
	tile    ground.Tile
	takes   []ground.Tile
	strikes []ground.Tile
	cleared []ground.Tile
	// A virus's: the tiles not its nation's within two rings, an enemy's counted twice.
	infects int
}

// clicked is whether the move takes or strikes its tile as a click does.
func (mv *move) clicked() bool {
	return mv.kind != bombMove && mv.kind != shieldMove && mv.kind != refillMove
}

// cost is the clicks the move spends: a click's, with or without a spread or an enclosure, and none for a virus, a bomb
// or a shield.
func (s *sight) cost(mv *move) float64 {
	switch mv.kind {
	case clickMove, spreadMove, encloseMove:
		return s.m.priceOf(s.seat, mv.tile)
	case virusMove, bombMove, shieldMove, refillMove:
	}
	return 0
}

func (mv *move) reset(kind moveKind, tile ground.Tile) {
	mv.kind, mv.tile, mv.infects = kind, tile, 0
	mv.takes, mv.strikes, mv.cleared = mv.takes[:0], mv.strikes[:0], mv.cleared[:0]
}

// moves hands try every move the seat may make on its turn, with the charges it holds, one at a time: a move's lists
// are used again for the next one once try returns.
func (s *sight) moves(held Charges, try func(*move)) {
	var mv move
	for _, tile := range s.reach {
		s.click(&mv, clickMove, tile)
		try(&mv)
		if held.Spreads > 0 {
			s.spread(&mv, tile)
			try(&mv)
		}
		if held.Enclosures > 0 && s.enclose(&mv, tile) {
			try(&mv)
		}
		if held.Viruses > 0 && s.m.shields[tile-1] == 0 {
			s.virus(&mv, tile)
			try(&mv)
		}
	}
	if held.Bombs > 0 {
		s.bombs(&mv, try)
	}
	if held.Shields > 0 {
		s.shields(&mv, try)
	}
}

func (s *sight) click(mv *move, kind moveKind, tile ground.Tile) {
	mv.reset(kind, tile)
	s.hit(mv, tile)
}

func (s *sight) hit(mv *move, tile ground.Tile) {
	if s.m.shields[tile-1] > 0 {
		mv.strikes = append(mv.strikes, tile)
		return
	}
	mv.takes = append(mv.takes, tile)
}

// spread is the click, and every tile SpreadRings around it as the match's spread takes them.
func (s *sight) spread(mv *move, tile ground.Tile) {
	s.click(mv, spreadMove, tile)
	struck := len(mv.strikes) > 0
	for _, other := range s.m.ground.Disc(tile, s.m.rules.Loot.SpreadRings) {
		if s.m.owners[other-1] == s.own || (struck && !s.m.reaches(s.own, other)) {
			continue
		}
		s.hit(mv, other)
	}
}

// enclose is the click that closes pockets, with every tile they hold: false when it closes none.
func (s *sight) enclose(mv *move, tile ground.Tile) bool {
	if s.m.shields[tile-1] > 0 || !s.joins(tile) {
		return false
	}
	before := s.m.owners[tile-1]
	s.m.owners[tile-1] = s.own
	inside := s.m.pocketsClosedBy(tile, s.own, s.m.rules.Loot.EncloseMaxTiles)
	s.m.owners[tile-1] = before
	if len(inside) == 0 {
		return false
	}
	s.click(mv, encloseMove, tile)
	for _, other := range inside {
		s.hit(mv, other)
	}
	return true
}

// joins is whether the nation's land touches tile in two places that do not touch each other: only then can a take
// of it close a pocket the land had not closed already.
func (s *sight) joins(tile ground.Tile) bool {
	var first ground.Tile
	group := make([]ground.Tile, 0, ground.MaxDegree)
	for _, other := range s.m.ground.Neighbours(tile) {
		if s.m.owners[other-1] != s.own {
			continue
		}
		if first == 0 {
			first = other
		}
		group = append(group, other)
	}
	if len(group) < 2 {
		return false
	}
	linked := []ground.Tile{first}
	for grown := true; grown; {
		grown = false
		for _, other := range group {
			if slices.Contains(linked, other) {
				continue
			}
			for _, near := range s.m.ground.Neighbours(other) {
				if slices.Contains(linked, near) {
					linked, grown = append(linked, other), true
					break
				}
			}
		}
	}
	return len(linked) < len(group)
}

func (s *sight) virus(mv *move, tile ground.Tile) {
	s.click(mv, virusMove, tile)
	for _, other := range s.m.ground.Disc(tile, 2) {
		switch {
		case s.m.owners[other-1] == 0:
			mv.infects++
		case s.enemy(other):
			mv.infects += 2
		}
	}
}

// bombs hands try a blast on every enemy tile in range that hurts its enemies more than its own land, its own losses
// counted twice: a bot never drops a bomb that scores 0 or less.
func (s *sight) bombs(mv *move, try func(*move)) {
	seen := make([]bool, len(s.m.owners))
	var ring []ground.Tile
	for i, owner := range s.m.owners {
		if owner == s.own {
			seen[i] = true
			ring = append(ring, ground.Tile(i+1))
		}
	}
	for range s.m.rules.Loot.BombRange {
		var next []ground.Tile
		for _, tile := range ring {
			for _, other := range s.m.ground.Touching(tile) {
				if seen[other-1] {
					continue
				}
				seen[other-1] = true
				next = append(next, other)
				if s.enemy(other) && s.blast(mv, other) > 0 {
					try(mv)
				}
			}
		}
		ring = next
	}
}

// blast is the bomb on tile, and its score: an enemy tile it hits one, a tile of the nation's own minus two.
func (s *sight) blast(mv *move, tile ground.Tile) int {
	mv.reset(bombMove, tile)
	score := s.hurt(mv, tile)
	for _, hit := range s.m.ground.Disc(tile, s.m.rules.Loot.BombRings) {
		score += s.hurt(mv, hit)
	}
	return score
}

func (s *sight) hurt(mv *move, hit ground.Tile) int {
	owner := s.m.owners[hit-1]
	if owner == 0 {
		return 0
	}
	if s.m.shields[hit-1] > 0 {
		mv.strikes = append(mv.strikes, hit)
	} else {
		mv.cleared = append(mv.cleared, hit)
	}
	if owner == s.own {
		return -2
	}
	return 1
}

// shields hands try a shield on the capital, and on every tile of the land an enemy touches: only where the tile has
// room for one more.
func (s *sight) shields(mv *move, try func(*move)) {
	for i, owner := range s.m.owners {
		tile := ground.Tile(i + 1)
		if owner != s.own || int(s.m.shields[i]) >= s.m.rules.Loot.ShieldPerTile {
			continue
		}
		if tile == s.nation.Capital || s.around(tile, s.enemy) > 0 {
			mv.reset(shieldMove, tile)
			try(mv)
		}
	}
}
