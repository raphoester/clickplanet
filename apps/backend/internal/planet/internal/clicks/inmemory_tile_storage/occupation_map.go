package inmemory_tile_storage

import "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"

// Keep the real owner, holder and lock book intact. Only the visible
// territory totals move. Both score reads and streamed tallies use them.
func (s *Storage) countOccupationLocked(id uint32, hidden bool) {
	if !hidden {
		// A virus attached to cover dies with it. It must never spread
		// from the exposed flag, even after an operator ends the event.
		s.viruses.cure(id)
	}
	code := s.board.tiles[id].owner
	if code == unownedCode {
		return
	}
	from, to := code, unownedCode
	if hidden {
		s.board.held[code]--
	} else {
		s.board.held[code]++
		from, to = to, from
	}
	s.landmasses.moved(id, from, to)
	s.provinces.moved(id, from, to)
	s.recount.moved(s.landmasses.of(id), s.provinces.of(id), from, to)
	// Releasing the last occupied tile can make a province whole. It
	// settles like an operator write and never awards a fortification.
	if !hidden {
		s.settleProvinceLocked(s.provinces.of(id))
	}
}

func (s *Storage) applyOccupationLocked(d clicks.OccupationChange) {
	a := &s.occupation
	if d.Area == 0 {
		s.endSupportLocked()
		d.AdvanceCost, d.AdvancesLeft = 0, 0
	}
	if a.header.AdvanceGeneration != d.AdvanceGeneration {
		a.cleared = nil
	}
	a.header = clicks.OccupationChange{
		Opening: d.Opening, Kind: d.Kind, Appearance: d.Appearance, Area: d.Area, Anchors: d.Anchors, Paused: d.Paused, Protected: d.Protected,
		AdvanceCost: d.AdvanceCost, AdvancesLeft: d.AdvancesLeft, AdvanceGeneration: d.AdvanceGeneration,
	}
	b := s.board
	if d.Area == 0 {
		for id := range b.occupied {
			s.countOccupationLocked(id, false)
		}
		b.occupied = nil
		s.occupation.routes = nil
		return
	}
	if b.occupied == nil {
		b.occupied = make(map[uint32]clicks.OccupiedTile, d.Area)
	}
	for _, id := range d.Freed {
		delete(b.occupied, id)
		s.countOccupationLocked(id, false)
	}
	for _, c := range d.Cells {
		if !b.covered(c.ID) {
			s.countOccupationLocked(c.ID, true)
		}
		b.occupied[c.ID] = c
	}
	if d.RoutesChanged {
		s.occupation.routes = d.Links
	}
}

// Ownership reads are batched. Bound the total work to one board scan,
// and transmit the global list of sea links just once in the first range.
func (s *Storage) occupationSnapshotLocked(start, end uint32) *clicks.OccupationChange {
	if len(s.board.occupied) == 0 {
		return nil
	}
	d := s.occupation.header
	if int(end-start) < d.Area {
		for id := start; id <= end; id++ {
			if c, ok := s.board.occupied[id]; ok {
				d.Cells = append(d.Cells, c)
			}
		}
	} else {
		for id, c := range s.board.occupied {
			if id >= start && id <= end {
				d.Cells = append(d.Cells, c)
			}
		}
	}
	if start <= 1 {
		d.RoutesChanged, d.Links = true, s.occupation.routes
	}
	return &d
}
