package inmemory_tile_storage

import (
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

// Surface is the wall seen by an enclosure. The ordinary Owner read
// continues to name the real holder for scoring, persistence and history.
type Surface struct{ storage *Storage }

func (s *Storage) Visible() Surface { return Surface{storage: s} }

func (v Surface) Owner(tile uint32) (string, bool) {
	s := v.storage
	s.mu.RLock()
	defer s.mu.RUnlock()
	if tile > s.board.last() || s.board.covered(tile) {
		return "", false
	}
	return s.board.ownerOf(tile), true
}

// PocketTargets splits a closed pocket while it is still a proposal.
// An occupation can forbid enclosure damage even on open sites.
func (v Surface) PocketTargets(inside []uint32) ([]uint32, []clicks.OccupationTarget) {
	s := v.storage
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.board.occupied) == 0 {
		return inside, nil
	}
	land := inside[:0]
	var targets []clicks.OccupationTarget
	for _, id := range inside {
		if !s.board.covered(id) {
			land = append(land, id)
			continue
		}
		if target, ok := s.targetLocked(id, true); ok {
			targets = append(targets, target)
		}
	}
	return land, targets
}

func (s *Storage) AimSpread(centre uint32, rings int) clicks.SpreadAim {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.board.occupied) == 0 || centre == 0 || centre > s.board.last() {
		return nil
	}
	var before clicks.SpreadAim
	for _, id := range clicks.Disc(s.played, centre, rings) {
		if !s.board.covered(id) {
			continue
		}
		if before == nil {
			before = make(clicks.SpreadAim)
		}
		before[id], _ = s.targetLocked(id, false)
	}
	return before
}

// SpreadLand keeps the disc intact for the animation. Even a cell freed
// by this spread must be absent from the claims that follow it.
func (s *Storage) SpreadLand(tiles []uint32, before clicks.SpreadAim) []uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.board.occupied) == 0 && len(before) == 0 {
		return tiles
	}
	var hits []uint32
	land := make([]uint32, 0, len(tiles))
	for _, id := range tiles {
		want, wasCovered := before[id]
		if !s.board.covered(id) {
			if !wasCovered {
				land = append(land, id)
			}
			continue
		}
		if current, ok := s.targetLocked(id, false); ok && current == want {
			hits = append(hits, id)
		}
	}
	s.bonusHitsLocked(hits)
	return land
}

// Confirm the wall again under the map lock. Neither a flag underneath
// the occupation nor a gap opened while spending the charge can seal a pocket.
func (s *Storage) encloseOccupationLocked(pocket clicks.Enclosure) {
	if len(pocket.Covered) == 0 || len(pocket.Wall) == 0 {
		return
	}
	for _, tile := range pocket.Wall {
		if s.board.covered(tile) || s.board.ownerOf(tile) != pocket.Country {
			return
		}
	}

	var hits []uint32
	for _, want := range pocket.Covered {
		if current, ok := s.targetLocked(want.Tile, true); ok && current == want {
			hits = append(hits, want.Tile)
		}
	}
	s.applyHitsLocked(hits)
}

// Each attempt consumes at most one shield. A mine and a trap behind
// the last shield wait for the next advance, like an ordinary take.
func (s *Storage) defendOccupationLocked(id uint32, cost int) {
	if s.board.shieldsOn(id) > 0 {
		owner := s.board.ownerOf(id)
		left := s.board.strike(id)
		s.publishLocked(clicks.Change{Update: &clicks.TileUpdate{Tile: id, Value: owner, Previous: owner, Shields: left}})
		return
	}
	if !s.mines.has(id) && !s.traps.has(id) {
		return
	}
	trap, sprung := s.tripLocked(id)
	if sprung && s.OccupationTrap != nil {
		s.OccupationTrap(trap.TakeSnapshot(), cost)
	}
}
