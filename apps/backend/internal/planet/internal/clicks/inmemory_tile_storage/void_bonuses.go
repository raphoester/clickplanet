package inmemory_tile_storage

import (
	"github.com/google/uuid"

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
// A paused event and its opening wave have no valid Void targets.
func (v Surface) PocketTargets(inside []uint32) ([]uint32, []clicks.VoidTarget) {
	s := v.storage
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.board.occupied) == 0 {
		return inside, nil
	}
	land := inside[:0]
	var targets []clicks.VoidTarget
	for _, id := range inside {
		if !s.board.covered(id) {
			land = append(land, id)
			continue
		}
		if target, ok := s.invasion.front.EnclosedTarget(id); ok {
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
		before[id], _ = s.invasion.front.Target(id)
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
		if current, ok := s.invasion.front.Target(id); ok && current == want {
			hits = append(hits, id)
		}
	}
	s.bonusHitsLocked(hits)
	return land
}

// Occupation remains at the start of the effect until the one resulting
// patch. Clearing the last lobe in a blast cannot hit the heart behind it.
// Multiple mines and multiple units of a wave can hit one exposed cell.
func (s *Storage) bonusHitsLocked(hits []uint32) {
	f := s.invasion.front
	if len(hits) == 0 || f == nil {
		return
	}
	var changed []uint32
	for _, id := range hits {
		if s.board.occupied[id].Open && f.Impact(id).Hit {
			changed = append(changed, id)
		}
	}
	s.publishHitsLocked(changed)
}

// Confirm the wall again under the map lock. Neither a flag underneath
// the Void nor a gap opened while spending the charge can seal a pocket.
func (s *Storage) encloseVoidLocked(pocket clicks.Enclosure) {
	if len(pocket.Tissue) == 0 || s.invasion.front == nil || len(pocket.Wall) == 0 {
		return
	}
	for _, tile := range pocket.Wall {
		if s.board.covered(tile) || s.board.ownerOf(tile) != pocket.Country {
			return
		}
	}
	var changed []uint32
	for _, want := range pocket.Tissue {
		if s.invasion.front.Enclose(want).Hit {
			changed = append(changed, want.Tile)
		}
	}
	s.publishHitsLocked(changed)
}

func (s *Storage) publishHitsLocked(changed []uint32) {
	if len(changed) == 0 {
		return
	}
	if !s.invasion.front.Active() {
		s.invasion.revision = uuid.NewString()
	}
	s.publishVoidLocked(changed[0], true, changed[1:]...)
}

// Each attempt consumes at most one shield. A mine and a trap behind
// the last shield wait for the next advance, like an ordinary take.
func (s *Storage) defendVoidLocked(id uint32, reserve int) (bool, int) {
	if s.board.shieldsOn(id) > 0 {
		owner := s.board.ownerOf(id)
		left := s.board.strike(id)
		s.publishLocked(clicks.Change{Update: &clicks.TileUpdate{Tile: id, Value: owner, Previous: owner, Shields: left}})
		return true, 0
	}
	if !s.mines.has(id) && !s.traps.has(id) {
		return false, 0
	}
	s.invasion.disarmed = append(s.invasion.disarmed, id)
	trap, sprung := s.tripLocked(id)
	if sprung && s.VoidTrap != nil {
		return true, s.VoidTrap(trap.TakeSnapshot(), reserve)
	}
	return true, 0
}
