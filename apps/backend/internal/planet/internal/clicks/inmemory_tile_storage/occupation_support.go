package inmemory_tile_storage

import (
	"slices"
	"time"

	"github.com/google/uuid"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type side struct {
	Supporting bool
	Until      time.Time
}

func (s *Storage) endSupportLocked() {
	a := &s.occupation
	if s.SupportChanged != nil {
		for account, kept := range a.sides {
			if kept.Supporting {
				// No country lookup under the lock. Leaving this room is enough.
				s.SupportChanged(account, "", a.header.Kind)
			}
		}
	}
	a.sides, a.cleared = nil, nil
	a.header.AdvanceCost, a.header.AdvancesLeft = 0, 0
}

func (s *Storage) SupportOf(account string) clicks.Support {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.supportOfLocked(account)
}

func (s *Storage) supportOfLocked(account string) clicks.Support {
	a := &s.occupation
	kept, ok := a.sides[account]
	if !ok || !a.enabled || a.header.Area == 0 {
		return clicks.Support{}
	}
	return clicks.Support{Opening: a.header.Opening, Flag: a.header.Kind, Supporting: kept.Supporting, ChangeableAt: kept.Until, Cost: a.header.AdvanceCost}
}

// TemporaryFlags is copied on a change of side or a restore, never per click.
func (s *Storage) TemporaryFlags() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := &s.occupation
	if !a.enabled || a.header.Area == 0 {
		return nil
	}
	flags := make(map[string]string)
	for id, kept := range a.sides {
		if kept.Supporting {
			flags[id] = a.header.Kind
		}
	}
	return flags
}

// BeginPlay and the side change share the map lock. A flag click or charge
// already in progress must finish before the account can enlist.
func (s *Storage) SetSupport(account, country string, opening clicks.MapVersion, join bool, until time.Time) error {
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
	if join && cpflags.RulesFor(d.Kind).NoStakes && s.hasStakeLocked(account) {
		return clicks.ErrOccupationTarget
	}
	if a.sides == nil {
		a.sides = make(map[string]side)
	}
	a.sides[account] = side{Supporting: join, Until: until}
	a.dirty = true
	if s.SupportChanged != nil {
		flag, old := d.Kind, country
		if !join {
			flag, old = old, flag
		}
		s.SupportChanged(account, flag, old)
	}
	return nil
}

// A supporter extends cover, never the underlying claim. Check the actual
// land edges (no sea links) and all defences again at the debit point.
func (s *Storage) AdvanceOccupation(id uint32, opening clicks.MapVersion, payer clicks.Payer, cost int, debit func() bool, snare clicks.Snare) (clicks.Advance, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &s.occupation
	d := a.header
	if !a.enabled || a.recovering || d.Opening != opening || cost < 1 || cost != d.AdvanceCost ||
		!a.sides[payer.Account].Supporting || id == 0 || id > s.board.last() || debit == nil {
		return clicks.Advance{}, false
	}

	switch {
	case d.Paused || d.Protected || s.occupationFrozen() || d.Anchors == 0:
		return clicks.Advance{Result: clicks.AdvanceWait}, false
	case d.AdvancesLeft <= 0:
		return clicks.Advance{Result: clicks.AdvanceLimit, Version: s.version, Patch: &d}, false
	case s.board.covered(id):
		return s.correctEdgeLocked(id, clicks.AdvanceCovered), false
	case a.cleared.Contains(id):
		return s.correctEdgeLocked(id, clicks.AdvanceCleared), false
	case s.siteLocked(id)&blocked != 0:
		return clicks.Advance{Result: clicks.AdvanceBlocked}, false
	case !slices.ContainsFunc(s.played.Neighbours(id), s.board.covered):
		return s.correctEdgeLocked(id, clicks.AdvanceDetached), false
	case !debit():
		return clicks.Advance{}, false
	}
	if by, err := uuid.Parse(payer.Account); err == nil {
		s.playedOccupationLocked(cpsession.AccountID(by))
	}

	if s.board.shieldsOn(id) > 0 {
		s.defendOccupationLocked(id, 0)
		return clicks.Advance{Result: clicks.AdvanceShield}, true
	}
	if s.mines.has(id) || s.traps.has(id) {
		result := clicks.Advance{Result: clicks.AdvanceDefence}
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
	return clicks.Advance{Result: clicks.AdvancePlaced, Version: s.version, Patch: &d}, true
}

// A stale client may have missed either side of the border. Include explicit
// absences, too. Never reveal defences or the claim underneath the cover.
func (s *Storage) correctEdgeLocked(id uint32, result clicks.AdvanceResult) clicks.Advance {
	d := s.occupation.header
	add := func(tile uint32) {
		if c, ok := s.board.occupied[tile]; ok {
			d.Cells = append(d.Cells, c)
		} else {
			d.Freed = append(d.Freed, tile)
		}
	}
	add(id)
	for _, next := range s.played.Neighbours(id) {
		add(next)
	}
	return clicks.Advance{Result: result, Version: s.version, Patch: &d}
}
