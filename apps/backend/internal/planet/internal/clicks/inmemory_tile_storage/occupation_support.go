package inmemory_tile_storage

import (
	"slices"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type side struct {
	Supporting bool
	Until      time.Time
}

func (a *occupation) endSupport() {
	a.sides, a.cleared = nil, nil
	a.header.AdvanceCost, a.header.AdvancesLeft = 0, 0
}

func (s *Storage) SupportOf(account string) clicks.Support {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := &s.occupation
	kept, ok := a.sides[account]
	if !ok || !a.enabled || a.header.Area == 0 {
		return clicks.Support{}
	}
	return clicks.Support{Opening: a.header.Opening, Supporting: kept.Supporting, ChangeableAt: kept.Until, Cost: a.header.AdvanceCost}
}

// BeginPlay and the side change share the map lock. A flag click or charge
// already in progress must finish before the account can enlist.
func (s *Storage) SetSupport(account string, opening clicks.MapVersion, join bool, until time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &s.occupation
	d := a.header
	if account == "" || !a.enabled || a.recovering || d.Area == 0 || opening.Epoch == 0 || opening != d.Opening ||
		s.occupationFrozen() || len(s.playing[account]) > 0 {
		return clicks.ErrOccupationTarget
	}
	previous := a.sides[account]
	if previous.Supporting == join {
		return nil
	}
	if join && (d.Paused || d.Protected || d.Anchors == 0 || d.AdvanceCost < 1) ||
		s.clock.Now().Before(previous.Until) && (join || !d.Paused) {
		return clicks.ErrOccupationTarget
	}
	if a.sides == nil {
		a.sides = make(map[string]side)
	}
	a.sides[account] = side{Supporting: join, Until: until}
	a.dirty = true
	return nil
}

// A supporter extends cover, never the underlying claim. Check the actual
// land edges (no sea links) and all defences again at the debit point.
func (s *Storage) AdvanceOccupation(id uint32, opening clicks.MapVersion, payer clicks.Payer, cost int, debit func() bool, snare clicks.Snare) (clicks.Impact, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &s.occupation
	d := a.header
	if !a.enabled || a.recovering || d.Paused || d.Protected || s.occupationFrozen() ||
		d.Anchors == 0 || d.AdvancesLeft <= 0 || d.Opening != opening || cost < 1 || cost != d.AdvanceCost ||
		!a.sides[payer.Account].Supporting || id == 0 || id > s.board.last() || s.board.covered(id) ||
		a.cleared.Contains(id) || s.siteLocked(id)&blocked != 0 || !slices.ContainsFunc(s.played.Neighbours(id), s.board.covered) ||
		debit == nil || !debit() {
		return clicks.Impact{}, false
	}

	result := clicks.Impact{Tile: id, Outcome: clicks.Shielded}
	if s.board.shieldsOn(id) > 0 {
		s.defendOccupationLocked(id, 0)
		return result, true
	}
	if s.mines.has(id) || s.traps.has(id) {
		if trap, sprung := s.tripLocked(id); sprung && snare != nil {
			snapshot := trap.TakeSnapshot()
			result.Sprung = &snapshot
			snare.Spring(payer, snapshot)
		}
		d.Disarmed = []uint32{id}
		s.publishLocked(clicks.Change{Occupation: &d})
		return result, true
	}

	d.Area++
	d.AdvancesLeft--
	d.Cells = []clicks.OccupiedTile{{ID: id, HP: 1, Born: d.AdvanceGeneration, MaxNeighbours: clicks.MaxDegree - 1, Enclosable: true}}
	a.impacts = append(a.impacts, id|uint32(planetv1.OccupationImpact_OCCUPATION_IMPACT_ADVANCE))
	// Unlike a late hit, a new cell can alter the entire supply graph.
	// Recompute any in-flight proposal that didn't see it.
	a.lastAnchor, a.dirty = len(a.impacts), true
	s.applyOccupationLocked(d)
	s.refreshAccessLocked(&d, false)
	s.publishLocked(clicks.Change{Occupation: &d})
	result.Outcome = clicks.Unchanged
	return result, true
}
