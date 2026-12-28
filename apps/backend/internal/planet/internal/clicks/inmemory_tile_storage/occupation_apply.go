package inmemory_tile_storage

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// Check every dependency before touching a single defence. A lost response
// can be retried with the same batch, including a failed durable order.
// An unrelated claim or a new paid click never invalidates a batch.
func (s *Storage) ApplyOccupation(ctx context.Context, p clicks.OccupationBatch) (clicks.OccupationResult, error) {
	s.staging.RLock()
	defer s.staging.RUnlock()
	s.mu.Lock()
	result := s.commitOccupationLocked(p)
	s.mu.Unlock()
	if result.Accepted && p.OrderRevision != "" {
		if err := s.Flush(ctx); err != nil {
			return clicks.OccupationResult{}, fmt.Errorf("flush occupation order: %w", err)
		}
	}
	return result, nil
}

func (s *Storage) commitOccupationLocked(p clicks.OccupationBatch) clicks.OccupationResult {
	a := &s.occupation
	result := clicks.OccupationResult{Revision: a.revision, Opening: a.header.Opening}
	if !a.enabled || p.Epoch != s.version.Epoch || p.Batch == "" {
		return result
	}
	if p.Batch == a.batch {
		return a.receipt
	}
	manual := p.OrderRevision != ""
	if p.Base != a.batch || p.Impacts < a.lastAnchor || p.Impacts > len(a.impacts) || p.ConsumePaid > a.paid ||
		p.ConsumePaidStrikes > p.ConsumePaid || p.ConsumePaidStrikes > a.paidStrikes ||
		p.ConsumePaid-p.ConsumePaidStrikes > a.paid-a.paidStrikes ||
		p.Recovery != a.recovering || len(p.Checkpoint) == 0 || manual && p.OrderRevision != a.revision ||
		s.occupationFrozen() && !p.Recovery && (!manual || !p.AllowFrozen) {
		return result
	}

	if p.Impacts < len(a.impacts) && !s.rebaseLocked(&p) {
		return result
	}
	d := p.Patch
	before := a.header
	if !s.validPatchLocked(p) {
		return result
	}
	if before.Area == 0 && d.Area > 0 {
		if !manual {
			return result
		}
		d.Opening = s.version
		d.Opening.Seq++
	} else {
		d.Opening = before.Opening
	}
	for _, step := range p.Approaches {
		if step.Intercepted {
			if s.board.shieldsOn(step.Tile) == 0 {
				d.Disarmed = append(d.Disarmed, step.Tile)
			}
			s.defendOccupationLocked(step.Tile, step.Cost)
		}
	}
	if manual || before.Area > 0 && d.Area == 0 {
		a.revision = uuid.NewString()
	}
	a.paid -= p.ConsumePaid
	a.paidStrikes -= p.ConsumePaidStrikes
	// Clicks can arrive after the read and before the matching commit.
	// Retain the suffix that still belongs to the next pulse.
	if d.Area == 0 {
		a.paidTiles = nil
		a.paidStrikes = 0
	} else if uint64(len(a.paidTiles)) > a.paid {
		keep := int(a.paid)
		copy(a.paidTiles, a.paidTiles[len(a.paidTiles)-keep:])
		a.paidTiles = a.paidTiles[:keep]
	}
	a.batch, a.checkpoint, a.recovering = p.Batch, p.Checkpoint, false
	a.impacts = slices.Clone(a.impacts[p.Impacts:])
	a.lastAnchor = 0
	a.dirty = a.dirty || p.Persist || p.Impacts > 0 || len(p.Approaches) > 0
	announce := manual || p.Recovery || before.Area != d.Area || before.Appearance != d.Appearance || before.Paused != d.Paused || before.Protected != d.Protected ||
		before.AdvanceCost != d.AdvanceCost || before.AdvancesLeft != d.AdvancesLeft
	if announce || len(d.Cells) > 0 || len(d.Freed) > 0 || d.RoutesChanged || len(d.Disarmed) > 0 {
		a.dirty = true
		s.applyOccupationLocked(d)
		s.refreshAccessLocked(&d, before.Paused != d.Paused || before.Protected != d.Protected)
		s.publishLocked(clicks.Change{Occupation: &d})
	} else if before.AdvanceGeneration != d.AdvanceGeneration {
		// A quiet beat rolls the generation without broadcasting an empty patch.
		a.header.AdvanceGeneration, a.cleared = d.AdvanceGeneration, nil
	}
	a.receipt = clicks.OccupationResult{Accepted: true, Revision: a.revision, Opening: a.header.Opening}
	return a.receipt
}

func (s *Storage) validPatchLocked(p clicks.OccupationBatch) bool {
	d := p.Patch
	a := &s.occupation
	if d.Area < 0 || d.Area > int(s.board.last()) || d.Anchors < 0 || d.Anchors > d.Area ||
		d.Area > 0 && d.Kind == "" || a.header.Area > 0 && !p.Recovery && d.Kind != a.header.Kind ||
		p.Recovery && (len(p.Approaches) != 0 || d.Area != a.header.Area || len(d.Cells) != d.Area) {
		return false
	}

	// Check only the sites the controller actually spent resources on.
	attempts := make(map[uint32]bool, len(p.Approaches))
	for _, step := range p.Approaches {
		id := step.Tile
		if _, duplicate := attempts[id]; duplicate || id == 0 || id > s.board.last() || s.board.covered(id) {
			return false
		}
		site := s.siteLocked(id)
		if site != step.Expected || site&blocked != 0 {
			return false
		}
		shield := s.board.shieldsOn(id) > 0
		armed := site&(mined|trapped) != 0
		if step.Overlay && (step.Intercepted || armed || !a.header.Protected && (a.header.Area != 0 || p.OrderRevision == "")) {
			return false
		}
		if step.Intercepted != (armed || shield && !step.Overlay) {
			return false
		}
		cost := 0
		if !shield && site&trapped != 0 {
			cost = min(s.occupationCost(), step.Reserve)
		}
		if step.Cost != cost {
			return false
		}
		attempts[id] = step.Intercepted
	}

	if d.Area == 0 {
		return len(d.Cells) == 0 && len(d.Freed) == 0 && len(d.Links) == 0 && !slices.ContainsFunc(p.Approaches, func(a clicks.Approach) bool { return !a.Intercepted })
	}
	area, anchors := a.header.Area, a.header.Anchors
	seen := cpcolls.NewSetWithCapacity[uint32](len(d.Freed) + len(d.Cells))
	for _, id := range d.Freed {
		old, ok := s.board.occupied[id]
		if !ok || seen.Contains(id) {
			return false
		}
		seen.Add(id)
		area--
		if old.Anchor {
			anchors--
		}
	}
	for _, cell := range d.Cells {
		id := cell.ID
		if id == 0 || id > s.board.last() || seen.Contains(id) || cell.HP <= 0 || cell.Born < 0 || cell.MaxNeighbours < 0 || cell.MaxNeighbours > clicks.MaxDegree {
			return false
		}
		seen.Add(id)
		if old, ok := s.board.occupied[id]; ok {
			if old.Anchor {
				anchors--
			}
		} else {
			if intercepted, found := attempts[id]; !found || intercepted {
				return false
			}
			delete(attempts, id)
			area++
		}
		if cell.Anchor {
			anchors++
		}
	}
	for _, intercepted := range attempts {
		if !intercepted {
			return false
		}
	}
	for _, link := range d.Links {
		if link.From == 0 || link.To == 0 || link.From > s.board.last() || link.To > s.board.last() || link.From == link.To {
			return false
		}
	}
	return area == d.Area && anchors == d.Anchors
}

// Never trust an incoming open bit. Recompute it after every change, also
// for untouched neighbours of the footprint and when protection changes.
func (s *Storage) refreshAccessLocked(d *clicks.OccupationChange, all bool) {
	if d.Area == 0 {
		return
	}
	cells := s.board.occupied
	update := func(id uint32) {
		c, ok := cells[id]
		if !ok {
			return
		}
		if open := s.openLocked(c); open != c.Open {
			c.Open = open
			cells[id] = c
			d.Cells = append(d.Cells, c)
		}
	}
	for i, c := range d.Cells {
		c.Open = s.openLocked(c)
		d.Cells[i] = c
		cells[c.ID] = c
	}
	if all {
		for id := range cells {
			update(id)
		}
		return
	}
	for _, c := range d.Cells {
		for _, n := range s.played.Neighbours(c.ID) {
			update(n)
		}
	}
	for _, id := range d.Freed {
		for _, n := range s.played.Neighbours(id) {
			update(n)
		}
	}
}

// A beat can cross unrelated hits in flight. They remain visible, paid
// and journalled against the NEW checkpoint. Its next reader will replay
// exactly this suffix. Never reorder an anchor hit, a conflicting write,
// a change of access policy or a release on which a new approach depends.
func (s *Storage) rebaseLocked(p *clicks.OccupationBatch) bool {
	d := &p.Patch
	a := &s.occupation
	if p.OrderRevision != "" || p.Recovery || d.Paused || d.Protected || a.header.Area == 0 || d.Area == 0 {
		return false
	}

	tail := a.impacts[p.Impacts:]
	touched := cpcolls.NewSetWithCapacity[uint32](len(tail))
	for _, id := range tail {
		if !touched.Contains(id) && !s.board.covered(id) {
			d.Area--
		}
		touched.Add(id)
	}
	if d.Area <= 0 {
		return false
	}
	for _, cell := range d.Cells {
		if touched.Contains(cell.ID) {
			return false
		}
	}
	for _, id := range d.Freed {
		if touched.Contains(id) {
			return false
		}
	}
	for _, link := range d.Links {
		if touched.Contains(link.From) || touched.Contains(link.To) {
			return false
		}
	}
	for _, step := range p.Approaches {
		if step.Tile == 0 || step.Tile > s.board.last() || touched.Contains(step.Tile) {
			return false
		}
		for _, id := range s.played.Neighbours(step.Tile) {
			if touched.Contains(id) && !s.board.covered(id) {
				return false
			}
		}
	}
	return true
}
