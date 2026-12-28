package inmemory_tile_storage

import (
	"slices"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// Planet owns the visible cover and the hit journal. Between two accepted
// batches the controller may be entirely offline. No player action calls it.
type occupation struct {
	enabled, dirty, recovering bool
	revision, batch            string
	checkpoint                 []byte
	header                     clicks.OccupationChange
	routes                     []clicks.OccupationLink
	impacts                    []uint32
	paid, paidStrikes          uint64
	paidTiles                  []uint32
	strikes                    clicks.OccupationStrikes
	sides                      map[string]side
	cleared                    *cpcolls.Set[uint32]
	cursor                     uint64
	lastAnchor                 int
	receipt                    clicks.OccupationResult
}

func (s *Storage) initOccupationLocked(ground *clicks.Ground) {
	s.endSupportLocked()
	s.occupation = occupation{enabled: ground != nil && s.stage.Map == clicks.World && s.stage.Board > 0}
	s.resetOccupationEpochLocked()
}

func (s *Storage) resetOccupationEpochLocked() {
	a := &s.occupation
	a.revision, a.batch = uuid.NewString(), uuid.NewString()
	a.cursor = 0
	a.receipt = clicks.OccupationResult{}
	a.lastAnchor = len(a.impacts)
	s.board.changed = nil
	if a.header.Opening.Epoch != 0 {
		a.header.Opening = s.version
	}
}

func (s *Storage) Covered(id uint32) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.board.covered(id)
}

// The counter drives the clock. The optional locations are only a short,
// anonymous sample for the controller, never a second journal of clicks.
func (a *occupation) recordPaid(tile uint32) {
	a.paid++
	if a.header.Area == 0 {
		return
	}
	const sampleSize = 16
	if len(a.paidTiles) == sampleSize {
		copy(a.paidTiles, a.paidTiles[1:])
		a.paidTiles[sampleSize-1] = tile
		return
	}
	a.paidTiles = append(a.paidTiles, tile)
}

func (s *Storage) PaidWorldClick(tile uint32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.occupation.enabled {
		s.occupation.recordPaid(tile)
	}
}

// A cover can require complete isolation or merely an exposed edge.
// Only the cover provider knows which rule to assign to each tile.
func (s *Storage) openLocked(c clicks.OccupiedTile) bool {
	return s.allowsHitLocked(c, false)
}

func (s *Storage) allowsHitLocked(c clicks.OccupiedTile, enclosed bool) bool {
	a := &s.occupation
	if a.recovering || a.header.Paused || a.header.Protected {
		return false
	}
	if enclosed {
		return c.Enclosable
	}
	remaining := c.MaxNeighbours
	for _, id := range s.played.Neighbours(c.ID) {
		if s.board.covered(id) {
			remaining--
			if remaining < 0 {
				return false
			}
		}
	}
	return true
}

func (s *Storage) targetLocked(id uint32, enclosed bool) (clicks.OccupationTarget, bool) {
	c, ok := s.board.occupied[id]
	a := &s.occupation
	if !ok || !s.allowsHitLocked(c, enclosed) {
		return clicks.OccupationTarget{}, false
	}
	return clicks.OccupationTarget{Opening: a.header.Opening, Tile: id, Born: c.Born}, true
}

func (s *Storage) StrikeOccupation(want clicks.OccupationTarget, by cpsession.AccountID, debit func() bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.targetLocked(want.Tile, false); !ok || current != want || debit == nil || !debit() {
		return false
	}
	if s.RecordOccupationStrikes != nil {
		s.occupation.strikes.Add(by)
	}
	s.playedOccupationLocked(by)
	s.occupation.recordPaid(want.Tile)
	s.occupation.paidStrikes++
	s.applyHitsLocked([]uint32{want.Tile})
	return true
}

func (s *Storage) playedOccupationLocked(by cpsession.AccountID) {
	if s.RecordOccupationDays != nil {
		s.occupationDays.Add(by, s.clock.Now())
	}
}

// Freeze eligibility for the whole effect before dealing any damage. A
// blast that opens a neighbour cannot also strike it in the same action.
func (s *Storage) bonusHitsLocked(hits []uint32) {
	targets := hits[:0]
	for _, id := range hits {
		if _, ok := s.targetLocked(id, false); ok {
			targets = append(targets, id)
		}
	}
	s.applyHitsLocked(targets)
}

// A confirmed point of damage is also one journal entry. Replaying the
// ordered journal against the last private checkpoint never debits again.
func (s *Storage) applyHitsLocked(ids []uint32) {
	if len(ids) == 0 {
		return
	}
	a := &s.occupation
	cells := s.board.occupied
	touched := cpcolls.NewSetWithCapacity[uint32](len(ids))
	var freed []uint32
	for _, id := range ids {
		c, ok := cells[id]
		if !ok {
			continue
		}
		a.impacts = append(a.impacts, id)
		if c.Anchor {
			a.lastAnchor = len(a.impacts)
		}
		c.HP--
		touched.Add(id)
		if c.HP > 0 {
			cells[id] = c
			continue
		}
		delete(cells, id)
		if a.header.AdvanceCost > 0 {
			if a.cleared == nil {
				a.cleared = cpcolls.NewSet[uint32]()
			}
			a.cleared.Add(id)
		}
		s.countOccupationLocked(id, false)
		freed = append(freed, id)
		if c.Anchor {
			a.header.Anchors--
		}
		for _, n := range s.played.Neighbours(id) {
			touched.Add(n)
		}
	}
	if touched.Empty() {
		return
	}
	a.dirty = true
	a.header.Area = len(cells)
	if len(cells) == 0 {
		a.revision = uuid.NewString()
		s.endSupportLocked()
	}
	d := a.header
	d.Freed = freed
	touched.ForEach(func(id uint32) {
		if c, ok := cells[id]; ok {
			c.Open = s.openLocked(c)
			cells[id] = c
			d.Cells = append(d.Cells, c)
		}
	})
	if len(freed) > 0 && len(a.routes) > 0 {
		lost := func(l clicks.OccupationLink) bool {
			return slices.Contains(freed, l.From) || slices.Contains(freed, l.To)
		}
		if slices.ContainsFunc(a.routes, lost) {
			a.routes = slices.DeleteFunc(slices.Clone(a.routes), lost)
			d.RoutesChanged, d.Links = true, a.routes
		}
	}
	s.publishLocked(clicks.Change{Occupation: &d})
}
